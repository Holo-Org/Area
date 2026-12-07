// Command harness runs the same scenarios against every data-access candidate,
// on a throwaway PostgreSQL it starts itself, and writes RESULTS.md.
//
//	go run ./cmd/harness              all candidates
//	go run ./cmd/harness run sqlc     one candidate, or graphql for gqlgen over sqlc
//	go run ./cmd/harness ent-diff X   write ent's next migration, named X
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"area/dataaccess/bunstore"
	"area/dataaccess/entstore"
	"area/dataaccess/sqlcstore"
	"area/dataaccess/store"
)

var candidates = []store.Candidate{sqlcstore.Candidate, entstore.Candidate, bunstore.Candidate}

func main() {
	ctx := context.Background()
	args := os.Args[1:]
	if len(args) == 0 {
		args = []string{"run"}
	}
	var err error
	switch args[0] {
	case "run":
		err = runAll(ctx, args[1:])
	case "child-ingest":
		err = childIngest(ctx, find(args[1]), args[2])
	case "ent-diff":
		err = entDiff(ctx, args[1])
	default:
		err = fmt.Errorf("unknown command %q", args[0])
	}
	if err != nil {
		log.Fatal(err)
	}
}

func find(name string) store.Candidate {
	for _, c := range candidates {
		if c.Name == name {
			return c
		}
	}
	log.Fatalf("no candidate %q", name)
	return store.Candidate{}
}

func entDiff(ctx context.Context, name string) error {
	cl, err := newCluster()
	if err != nil {
		return err
	}
	defer cl.destroy()
	dsn, err := cl.newDB(ctx)
	if err != nil {
		return err
	}
	cfg, err := pgx.ParseConfig(dsn)
	if err != nil {
		return err
	}
	return entstore.Diff(ctx, cfg, "entstore/migrations", name)
}

func runAll(ctx context.Context, only []string) error {
	cl, err := newCluster()
	if err != nil {
		return err
	}
	defer cl.destroy()
	pgVersion, err := cl.version(ctx)
	if err != nil {
		return err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Results\n\nWritten by `go run ./cmd/harness` on %s.\n\n", time.Now().Format("2006-01-02 15:04"))
	fmt.Fprintf(&b, "- PostgreSQL %s, default settings, loopback only; %s %s/%s, %d CPUs.\n", pgVersion, runtime.Version(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	fmt.Fprintf(&b, "- %s.\n\n", moduleVersions())

	for _, cand := range candidates {
		if len(only) > 0 && !slices.Contains(only, cand.Name) {
			continue
		}
		log.Printf("%s", cand.Name)
		e := &env{cl: cl, cand: cand, tr: &tracer{}}
		fmt.Fprintf(&b, "## %s\n\n| Scenario | Result |\n| --- | --- |\n", cand.Name)

		trip, err := migrationRoundTrip(ctx, e)
		if err != nil {
			return fmt.Errorf("%s migrations: %w", cand.Name, err)
		}
		fmt.Fprintf(&b, "| Migrations | %s |\n", trip)

		log.Printf("%s: race", cand.Name)
		r, err := race(ctx, e)
		if err != nil {
			return fmt.Errorf("%s race: %w", cand.Name, err)
		}
		fmt.Fprintf(&b, "| Race: %d events, each ingested by %d connections at once, %d runs | exactly one workflow per event in %d of %d runs; %d duplicates, %d missed; %s per run |\n",
			raceEvents, raceWriters, raceRuns, r.exact, r.runs, r.dups, r.missed, durations(r.durations))

		log.Printf("%s: injection", cand.Name)
		inj, err := injection(ctx, e)
		if err != nil {
			return fmt.Errorf("%s injection: %w", cand.Name, err)
		}
		fmt.Fprintf(&b, "| Injection probe: %d hostile event ids, hostile hook id and channel | %s; %d tables dropped; of %d statements sent, %d carried the values as bind parameters and %d inlined them in the SQL text |\n",
			len(hostile.events), inj.stored, -inj.tables, inj.statements, inj.bound, inj.inlined)

		log.Printf("%s: reads", cand.Name)
		rd, err := reads(ctx, e)
		if err != nil {
			return fmt.Errorf("%s reads: %w", cand.Name, err)
		}
		fmt.Fprintf(&b, "| Read: an owner's 25 workflows with 3 nodes each, pages of 10, another owner's 25 alongside | %s; %d pages; statements per page: %v |\n",
			okText(rd.ok, fmt.Sprintf("%d workflows, in order, nodes in position order, none of the other owner's", rd.workflows)), rd.pages, rd.queries)

		log.Printf("%s: crash (a)", cand.Name)
		ca, err := crashEngine(ctx, e)
		if err != nil {
			return fmt.Errorf("%s crash (a): %w", cand.Name, err)
		}
		fmt.Fprintf(&b, "| Crash (a): engine killed by SIGKILL while ingesting %d events, %d runs | %s |\n", crashEvents, crashRuns, crashText(ca))

		log.Printf("%s: crash (b)", cand.Name)
		cb, err := crashDatabase(ctx, e)
		if err != nil {
			return fmt.Errorf("%s crash (b): %w", cand.Name, err)
		}
		fmt.Fprintf(&b, "| Crash (b): PostgreSQL stopped with `pg_ctl -m immediate` while ingesting %d events, %d runs | %s |\n\n", crashEvents, crashRuns, crashText(cb))

		fmt.Fprintf(&b, "What reached the driver for the first hostile event's insert:\n\n```sql\n%s\n```\n\nBind parameters: %s\n\n", truncate(inj.example.SQL, 600), argsText(inj.example.Args))
		fmt.Fprintf(&b, "The statements of one page read:\n\n```sql\n%s\n```\n\n", strings.Join(rd.statements, ";\n\n"))
	}

	if len(only) == 0 || slices.Contains(only, "graphql") {
		log.Printf("graphql")
		g, err := graphqlReads(ctx, cl)
		if err != nil {
			return fmt.Errorf("graphql: %w", err)
		}
		fmt.Fprintf(&b, "## gqlgen over sqlc\n\nThe same read as a GraphQL query, `workflows(after, first: 10) { … nodes { … } }`, through gqlgen's handler.\n\n| Nodes resolved by | Result |\n| --- | --- |\n")
		for _, r := range []struct {
			name string
			res  readResult
		}{{"one query per workflow", g.naive}, {"a dataloader (dataloadgen)", g.loaded}} {
			fmt.Fprintf(&b, "| %s | %s; %d pages; statements per page: %v |\n", r.name,
				okText(r.res.ok, fmt.Sprintf("%d workflows, in order, nodes in position order, none of the other owner's", r.res.workflows)), r.res.pages, r.res.queries)
		}
		fmt.Fprintf(&b, "\nThe statements of one page read with the dataloader:\n\n```sql\n%s\n```\n", strings.Join(g.loaded.statements, ";\n\n"))
	}
	return os.WriteFile("RESULTS.md", []byte(b.String()), 0o644)
}

func crashText(r crashResult) string {
	return fmt.Sprintf("stopped mid-stream in %d of %d runs (cursor at %v); cursor, recorded events and executions agreed with no gap or duplicate in %d of %d; after resuming, %d events once each in %d of %d",
		r.midStream, r.runs, r.stoppedAt, r.consistent, r.runs, crashEvents, r.resumed, r.runs)
}

func okText(ok bool, s string) string {
	if ok {
		return s
	}
	return "FAILED: " + s
}

func durations(ds []time.Duration) string {
	parts := make([]string, len(ds))
	for i, d := range ds {
		parts[i] = d.Round(10 * time.Millisecond).String()
	}
	return strings.Join(parts, ", ")
}

func argsText(args []any) string {
	var parts []string
	for _, a := range args {
		switch v := a.(type) {
		case pgx.QueryResultFormatsByOID, pgx.QueryExecMode:
			// pgx's stdlib adapter passes its own options as leading arguments.
		case time.Time:
			parts = append(parts, v.UTC().Format(time.RFC3339Nano))
		default:
			parts = append(parts, truncate(fmt.Sprintf("%q", fmt.Sprint(v)), 80))
		}
	}
	if len(parts) == 0 {
		return "none."
	}
	return "`" + strings.Join(parts, "`, `") + "`."
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func moduleVersions() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "module versions unknown"
	}
	want := []string{"github.com/jackc/pgx/v5", "entgo.io/ent", "github.com/uptrace/bun", "github.com/uptrace/bun/dialect/pgdialect", "github.com/pressly/goose/v3", "ariga.io/atlas", "github.com/99designs/gqlgen", "github.com/vikstrous/dataloadgen"}
	var parts []string
	for _, d := range info.Deps {
		if slices.Contains(want, d.Path) {
			parts = append(parts, d.Path+" "+d.Version)
		}
	}
	return strings.Join(parts, ", ") + "; sqlc-generated code from sqlc v1.31.1"
}
