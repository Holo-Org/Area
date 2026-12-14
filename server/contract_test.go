package main_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"area/server/api"
	"area/server/graph"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

// schema.graphql is the contract between the server and its clients; the server
// is generated from it. Two tests keep the two from drifting apart: the running
// server must describe the schema the file holds, and generating again from the
// file must change nothing.

const introspectionQuery = `
query IntrospectionQuery {
  __schema {
    description
    queryType { name }
    mutationType { name }
    subscriptionType { name }
    types { ...FullType }
    directives {
      name description locations isRepeatable
      args(includeDeprecated: true) { ...InputValue }
    }
  }
}
fragment FullType on __Type {
  kind name description specifiedByURL
  fields(includeDeprecated: true) {
    name description
    args(includeDeprecated: true) { ...InputValue }
    type { ...TypeRef }
    isDeprecated deprecationReason
  }
  inputFields(includeDeprecated: true) { ...InputValue }
  interfaces { ...TypeRef }
  enumValues(includeDeprecated: true) { name description isDeprecated deprecationReason }
  possibleTypes { ...TypeRef }
}
fragment InputValue on __InputValue {
  name description type { ...TypeRef } defaultValue isDeprecated deprecationReason
}
fragment TypeRef on __Type {
  kind name
  ofType { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name ofType { kind name } } } } } } }
}`

func introspect(t *testing.T, h http.Handler) any {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{"query": introspectionQuery})
	req := httptest.NewRequest(http.MethodPost, api.Path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var resp struct {
		Data   any `json:"data"`
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || len(resp.Errors) != 0 || resp.Data == nil {
		t.Fatalf("introspection failed: status %d, %.300s", rec.Code, rec.Body)
	}
	return resp.Data
}

// contractHandler answers like the committed schema.graphql says it should: the
// same generated server, with the schema it describes read from the file.
func contractHandler(t *testing.T, path string) http.Handler {
	t.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	schema, gerr := gqlparser.LoadSchema(&ast.Source{Name: path, Input: string(src)})
	if gerr != nil {
		t.Fatalf("%s does not load: %v", path, gerr)
	}
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}, Schema: schema}))
	srv.AddTransport(transport.POST{})
	srv.Use(extension.Introspection{})
	return srv
}

func TestRunningServerMatchesSchemaFile(t *testing.T) {
	running := api.New(&graph.Resolver{ServerVersion: func(context.Context) (string, error) { return "test", nil }},
		api.Production, slog.New(slog.NewTextHandler(os.Stderr, nil)))

	got, want := introspect(t, running), introspect(t, contractHandler(t, "schema.graphql"))
	if !reflect.DeepEqual(got, want) {
		g, _ := json.MarshalIndent(got, "", " ")
		w, _ := json.MarshalIndent(want, "", " ")
		t.Fatalf("the running server does not describe schema.graphql: generate it again with\n"+
			"  go generate ./...\nserver:\n%s\nschema.graphql:\n%s", g, w)
	}
}

// The check must be able to fail: a server generated from another schema is
// told apart from the file.
func TestSchemaFileMismatchIsDetected(t *testing.T) {
	other := filepath.Join(t.TempDir(), "other.graphql")
	if err := os.WriteFile(other, []byte("type Query { somethingElse: Int! }"), 0o644); err != nil {
		t.Fatal(err)
	}
	running := api.New(&graph.Resolver{ServerVersion: func(context.Context) (string, error) { return "test", nil }},
		api.Production, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if reflect.DeepEqual(introspect(t, running), introspect(t, contractHandler(t, other))) {
		t.Fatal("a different schema was not told apart from the running server")
	}
}

func TestGeneratedCodeIsCurrent(t *testing.T) {
	if testing.Short() {
		t.Skip("runs gqlgen")
	}
	work := t.TempDir()
	if err := os.CopyFS(work, os.DirFS(".")); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "github.com/99designs/gqlgen", "generate")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gqlgen generate: %v\n%s", err, out)
	}

	files := func(root string) map[string][]byte {
		m := map[string][]byte{}
		err := fs.WalkDir(os.DirFS(root), "graph", func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
				return err
			}
			b, err := os.ReadFile(filepath.Join(root, p))
			m[p] = b
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	before, after := files("."), files(work)

	for p, b := range after {
		if bytes.Contains(b, []byte(`not implemented`)) {
			t.Errorf("%s: generating again leaves a `not implemented` stub: write the resolver", p)
		}
		if !bytes.Equal(before[p], b) {
			t.Errorf("%s: generating again from schema.graphql changes it: run `go generate ./...` and commit", p)
		}
	}
	for p := range before {
		if _, ok := after[p]; !ok {
			t.Errorf("%s: generating again removes it", p)
		}
	}
}
