package services_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"

	"area/server/catalogue"
	"area/server/connectors/github"
	"area/server/services"
)

var update = flag.Bool("update", false, "write the snapshot of the catalogue again")

const snapshotFile = "catalogue.json"

type (
	label     struct{ En, Fr string }
	component struct {
		ID          string
		Name        label
		Description label
		Parameters  []parameter
		Keys        []key
	}
	parameter struct {
		ID          string
		Label       label
		Kind        catalogue.Kind
		Required    bool
		KeyPaths    bool
		Destination bool
		LookedUp    bool
		Options     []option
	}
	option struct {
		Value string
		Label label
	}
	key struct {
		ID       string
		Label    label
		Kind     catalogue.Kind
		Presence catalogue.Presence
	}
	service struct {
		ID          string
		Name        label
		Description label
		Provider    string
		Actions     []component
		REActions   []component
	}
	comparison struct {
		ID        string
		Label     label
		Kinds     []catalogue.Kind
		RightSide catalogue.RightSide
		Units     []catalogue.Unit
	}
	snapshot struct {
		Services    []service
		Comparisons []comparison
	}
)

func labelOf(l catalogue.Localized) label { return label{En: l.English, Fr: l.French} }

func componentOf(id string, name, description catalogue.Localized, params []catalogue.Param, keys []catalogue.Key) component {
	c := component{ID: id, Name: labelOf(name), Description: labelOf(description)}
	for _, p := range params {
		out := parameter{
			ID: p.ID, Label: labelOf(p.Label), Kind: p.Kind, Required: p.Required,
			KeyPaths: p.KeyPaths, Destination: p.Destination, LookedUp: p.Lookup != nil,
		}
		for _, o := range p.Options {
			out.Options = append(out.Options, option{Value: o.Value, Label: labelOf(o.Label)})
		}
		c.Parameters = append(c.Parameters, out)
	}
	for _, k := range keys {
		c.Keys = append(c.Keys, key{ID: k.ID, Label: labelOf(k.Label), Kind: k.Kind, Presence: k.Presence})
	}
	return c
}

func snapshotOf(reg *catalogue.Registry) snapshot {
	var s snapshot
	for _, x := range reg.Services() {
		out := service{ID: x.ID, Name: labelOf(x.Name), Description: labelOf(x.Description), Provider: x.Provider}
		for _, a := range x.Actions {
			out.Actions = append(out.Actions, componentOf(a.ID, a.Name, a.Description, a.Params, a.Keys))
		}
		for _, a := range x.REActions {
			out.REActions = append(out.REActions, componentOf(a.ID, a.Name, a.Description, a.Params, a.Keys))
		}
		s.Services = append(s.Services, out)
	}
	for _, c := range reg.Comparisons() {
		s.Comparisons = append(s.Comparisons, comparison{ID: c.ID, Label: labelOf(c.Label), Kinds: c.Kinds, RightSide: c.Right, Units: c.Units})
	}
	return s
}

// identifiers lists what saved workflows refer to: they are never removed nor reused.
func (s snapshot) identifiers() []string {
	var ids []string
	add := func(kind string, c component) {
		ids = append(ids, kind+" "+c.ID)
		for _, p := range c.Parameters {
			ids = append(ids, "parameter "+c.ID+"."+p.ID)
			for _, o := range p.Options {
				ids = append(ids, "option "+c.ID+"."+p.ID+"="+o.Value)
			}
		}
		for _, k := range c.Keys {
			ids = append(ids, "key "+c.ID+"."+k.ID)
		}
	}
	for _, x := range s.Services {
		ids = append(ids, "service "+x.ID)
		for _, a := range x.Actions {
			add("action", a)
		}
		for _, a := range x.REActions {
			add("reaction", a)
		}
	}
	for _, c := range s.Comparisons {
		ids = append(ids, "comparison "+c.ID)
	}
	return ids
}

func from(env map[string]string) services.Services {
	return services.FromEnv(func(k string) string { return env[k] }, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func configured() services.Services {
	return from(map[string]string{github.TokenVariable: "token", github.RepositoriesVariable: "owner/name"})
}

func registry(t *testing.T) *catalogue.Registry {
	t.Helper()
	reg, err := configured().Catalogue()
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestTheCatalogueIsTheCommittedSnapshot(t *testing.T) {
	now := snapshotOf(registry(t))
	written, err := json.MarshalIndent(now, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	written = append(written, '\n')

	committed, err := os.ReadFile(snapshotFile)
	if err != nil && (!*update || !os.IsNotExist(err)) {
		t.Fatal(err)
	}
	var before snapshot
	if len(committed) > 0 {
		if err := json.Unmarshal(committed, &before); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range before.identifiers() {
		if !slices.Contains(now.identifiers(), id) {
			t.Errorf("%s is gone, and the workflows saved with it would break: an incompatible change gets a new identifier", id)
		}
	}
	if t.Failed() {
		return
	}
	if *update {
		if err := os.WriteFile(snapshotFile, written, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if !bytes.Equal(committed, written) {
		t.Errorf("%s differs from the registry; if the change is meant, run: go test ./services -update", snapshotFile)
	}
}

func TestTheCatalogueListsTheThreeServicesOfTheMVP(t *testing.T) {
	var ids []string
	for _, s := range registry(t).Services() {
		ids = append(ids, s.ID)
	}
	if want := []string{"github", "discord", "todoist"}; !slices.Equal(ids, want) {
		t.Errorf("got %v, want %v", ids, want)
	}
}

func TestEveryLabelOfTheSnapshotIsInEveryLocale(t *testing.T) {
	committed, err := os.ReadFile(snapshotFile)
	if err != nil {
		t.Fatal(err)
	}
	var tree any
	if err := json.Unmarshal(committed, &tree); err != nil {
		t.Fatal(err)
	}
	labels := 0
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch v := v.(type) {
		case []any:
			for _, x := range v {
				walk(path, x)
			}
		case map[string]any:
			if id, ok := v["ID"].(string); ok {
				path += "/" + id
			}
			if en, ok := v["En"]; ok {
				labels++
				for locale, text := range map[string]any{"English": en, "French": v["Fr"]} {
					if s, _ := text.(string); strings.TrimSpace(s) == "" {
						t.Errorf("%s: a text is missing in %s", path, locale)
					}
				}
			}
			for name, x := range v {
				walk(path+"/"+name, x)
			}
		}
	}
	walk("", tree)
	if labels == 0 {
		t.Error("the snapshot holds no label")
	}
}

func TestEveryComponentOfTheCatalogueHasAConnector(t *testing.T) {
	s := configured()
	for _, x := range registry(t).Services() {
		for _, a := range x.Actions {
			if s.Sources()[a.ID] == nil {
				t.Errorf("nothing polls %s", a.ID)
			}
		}
		for _, a := range x.REActions {
			if s.REActions()[a.ID] == nil {
				t.Errorf("nothing performs %s", a.ID)
			}
		}
	}
}

func TestGitHubIsLeftOutWhenItIsNotConfigured(t *testing.T) {
	for name, env := range map[string]map[string]string{
		"nothing":             {},
		"no repository":       {github.TokenVariable: "token"},
		"no token":            {github.RepositoriesVariable: "owner/name"},
		"a malformed setting": {github.TokenVariable: "token", github.RepositoriesVariable: "name"},
	} {
		s := from(env)
		reg, err := s.Catalogue()
		if err != nil {
			t.Fatal(err)
		}
		if _, offered := reg.Action(github.ReviewRequestedID); offered || len(s.Sources()) != 0 {
			t.Errorf("%s: GitHub is offered", name)
		}
	}
}
