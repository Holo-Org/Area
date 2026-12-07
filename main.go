// PROTOTYPE, throwaway: measures the process split (API process and hook-worker
// process against one process), not the production server. See README.md.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const usage = `usage: procsplit <command> [flags]

  all        API and hook runner as goroutines of one process
  api        the HTTP API only (listens on -addr)
  worker     the hook runner only (listens on nothing)
  setup      create the schema, seed workflows and hooks (-reset empties them)
  load       open-loop load generator against the API
  watch      print the sum of the hook cursors over time
  verify     check the occurrences against the cursors
  calibrate  find the hash rounds that make one occurrence cost about 1 ms of CPU
`

// common flags, shared by every command that talks to the database.
type common struct {
	dsn      string
	hooks    int
	perHook  int
	rounds   int
	workflow int
}

func (c *common) register(fs *flag.FlagSet) {
	fs.StringVar(&c.dsn, "dsn", os.Getenv("PROCSPLIT_DSN"), "PostgreSQL DSN (or PROCSPLIT_DSN)")
	fs.IntVar(&c.hooks, "hooks", 16, "number of hooks, each with its own cursor")
	fs.IntVar(&c.perHook, "per-hook", 1_000_000, "occurrences each hook has to catch up (backlog = hooks x per-hook)")
	fs.IntVar(&c.rounds, "rounds", 2000, "SHA-256 rounds per occurrence (see calibrate)")
	fs.IntVar(&c.workflow, "workflows", 100, "number of seeded workflows")
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var err error
	switch cmd {
	case "all", "api", "worker":
		err = serve(ctx, cmd, args)
	case "setup":
		err = setupCmd(ctx, args)
	case "load":
		err = loadCmd(ctx, args)
	case "watch":
		err = watchCmd(ctx, args)
	case "verify":
		err = verifyCmd(ctx, args)
	case "calibrate":
		err = calibrateCmd(args)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s: %v\n", cmd, err)
		os.Exit(1)
	}
}

func serve(ctx context.Context, mode string, args []string) error {
	fs := flag.NewFlagSet(mode, flag.ExitOnError)
	var c common
	c.register(fs)
	addr := fs.String("addr", "127.0.0.1:47311", "API listen address")
	conc := fs.Int("worker-concurrency", 16, "hooks the worker processes at the same time")
	apiConns := fs.Int("api-conns", 10, "API connection pool size")
	fs.Parse(args)

	errc := make(chan error, 2)
	running := 0
	fmt.Fprintf(os.Stderr, "procsplit %s pid=%d\n", mode, os.Getpid())

	if mode == "api" || mode == "all" {
		pool, err := connect(ctx, c.dsn, *apiConns)
		if err != nil {
			return err
		}
		defer pool.Close()
		running++
		go func() { errc <- runAPI(ctx, pool, *addr) }()
	}
	if mode == "worker" || mode == "all" {
		pool, err := connect(ctx, c.dsn, *conc+2)
		if err != nil {
			return err
		}
		defer pool.Close()
		running++
		go func() { errc <- runWorker(ctx, pool, c.rounds, c.perHook, *conc) }()
	}
	// A half that fails takes the whole process down, as it would in `all` mode.
	// A worker that finishes its backlog returns nil and the API keeps serving.
	for i := 0; i < running; i++ {
		if err := <-errc; err != nil {
			return err
		}
	}
	return nil
}

func connect(ctx context.Context, dsn string, conns int) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = int32(conns)
	cfg.MinConns = int32(conns)
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return pgxpool.NewWithConfig(cctx, cfg)
}
