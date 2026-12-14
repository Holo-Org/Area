//go:build live

package github

import (
	"context"
	"os"
	"testing"

	"area/server/hooks"
)

// TestLiveAgainstGitHub reads a real repository once. It is for the rehearsal,
// not for CI: it needs the network and a token.
//
//	AREA_GITHUB_TOKEN=$(gh auth token) AREA_GITHUB_TEST_REPO=Holo-Org/playground \
//	    go test -tags live -run Live -v ./connectors/github
func TestLiveAgainstGitHub(t *testing.T) {
	token, repo := os.Getenv("AREA_GITHUB_TOKEN"), os.Getenv("AREA_GITHUB_TEST_REPO")
	if token == "" || repo == "" {
		t.Skip("set AREA_GITHUB_TOKEN and AREA_GITHUB_TEST_REPO")
	}
	a := &ReviewRequested{Client: NewClient(token), Repositories: []string{repo}}
	h := hooks.Hook{Settings: map[string]string{"repository": repo}}
	v, err := a.Start(context.Background(), h)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("start: %s", v)
	c := hooks.Cursor{Value: v, Floor: v}
	for i := 1; i <= 2; i++ {
		r, err := a.Poll(context.Background(), h, c)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("poll %d: %d occurrences, wait %v, cursor changed: %v", i, len(r.Occurrences), r.Wait, r.Cursor != "")
		if len(r.Occurrences) != 0 {
			t.Errorf("a hook that just started saw %d occurrences", len(r.Occurrences))
		}
		if r.Cursor != "" {
			c.Value = r.Cursor
		}
	}
}
