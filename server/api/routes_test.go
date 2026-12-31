package api

import (
	"log/slog"
	"maps"
	"os"
	"regexp"
	"slices"
	"testing"

	"area/server/graph"
)

func TestEveryRouteIsDocumented(t *testing.T) {
	doc, err := os.ReadFile("../../docs/http-routes.md")
	if err != nil {
		t.Fatal(err)
	}
	var documented []string
	for _, m := range regexp.MustCompile("(?m)^## `([A-Z]+ /\\S*)`$").FindAllSubmatch(doc, -1) {
		documented = append(documented, string(m[1]))
	}
	slices.Sort(documented)
	answered := slices.Sorted(maps.Keys(routes(&graph.Resolver{}, Production, slog.Default(), options{})))
	if !slices.Equal(documented, answered) {
		t.Errorf("docs/http-routes.md lists %q, and the server answers %q", documented, answered)
	}
}
