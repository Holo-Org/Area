package catalogue_test

import (
	"context"
	"strings"
	"testing"

	"area/server/catalogue"
)

func both(s string) catalogue.Localized { return catalogue.Localized{English: s, French: s + " (fr)"} }

func channelLookup(context.Context, catalogue.LookupQuery) ([]catalogue.Option, error) {
	return nil, nil
}

func valid() catalogue.Service {
	return catalogue.Service{
		ID: "github", Name: both("GitHub"), Description: both("Code hosting"), Provider: "github",
		Actions: []catalogue.Action{{
			ID: "github.review_requested", Name: both("Review requested"), Description: both("A review is requested"),
			Params: []catalogue.Param{{ID: "repository", Label: both("Repository"), Kind: catalogue.Text, Required: true}},
			Keys: []catalogue.Key{
				{ID: "title", Label: both("Title"), Kind: catalogue.Text, Presence: catalogue.Always},
				{ID: "reviewer", Label: both("Reviewer"), Kind: catalogue.Text, Presence: catalogue.Maybe},
			},
		}},
		REActions: []catalogue.REAction{{
			ID: "github.comment", Name: both("Comment"), Description: both("Comment on an issue"),
			Params: []catalogue.Param{
				{ID: "channel", Label: both("Channel"), Kind: catalogue.Choice, Destination: true, Lookup: channelLookup},
				{ID: "level", Label: both("Level"), Kind: catalogue.Choice, Options: []catalogue.Option{{Value: "low", Label: both("Low")}}},
				{ID: "body", Label: both("Body"), Kind: catalogue.LongText, KeyPaths: true},
			},
		}},
	}
}

func TestNewKeepsWhatItIsGiven(t *testing.T) {
	r, err := catalogue.New(valid())
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Services(); len(got) != 1 || got[0].ID != "github" {
		t.Fatalf("services = %+v", got)
	}
	if a, ok := r.Action("github.review_requested"); !ok || len(a.Keys) != 2 {
		t.Fatalf("action = %+v, %v", a, ok)
	}
	if a, ok := r.REAction("github.comment"); !ok || len(a.Params) != 3 {
		t.Fatalf("reaction = %+v, %v", a, ok)
	}
	if _, ok := r.Action("github.comment"); ok {
		t.Fatal("a reaction was found as an action")
	}
	if _, ok := r.REAction("github.review_requested"); ok {
		t.Fatal("an action was found as a reaction")
	}
	if _, ok := r.Action("github.nothing"); ok {
		t.Fatal("an unknown identifier was found")
	}
}

func TestAnEmptyRegistryIsValid(t *testing.T) {
	r, err := catalogue.New()
	if err != nil || len(r.Services()) != 0 {
		t.Fatalf("services = %v, err = %v", r.Services(), err)
	}
}

func TestNewRefuses(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*catalogue.Service)
		want   string
	}{
		{"service identifier", func(s *catalogue.Service) { s.ID = "Git.Hub" }, "identifier must match"},
		{"service name in French", func(s *catalogue.Service) { s.Name.French = " " }, "every locale"},
		{"service description in English", func(s *catalogue.Service) { s.Description.English = "" }, "every locale"},
		{"provider identifier", func(s *catalogue.Service) { s.Provider = "Some One" }, "provider"},
		{"action outside its service", func(s *catalogue.Service) { s.Actions[0].ID = "gitlab.review_requested" }, "must be github."},
		{"action without a name", func(s *catalogue.Service) { s.Actions[0].ID = "github." }, "must be github."},
		{"reaction reusing an action identifier", func(s *catalogue.Service) { s.REActions[0].ID = "github.review_requested" }, "reuses an identifier"},
		{"action description", func(s *catalogue.Service) { s.Actions[0].Description.French = "" }, "every locale"},
		{"parameter identifier", func(s *catalogue.Service) { s.Actions[0].Params[0].ID = "Repo" }, "parameter"},
		{"parameter declared twice", func(s *catalogue.Service) {
			s.Actions[0].Params = append(s.Actions[0].Params, s.Actions[0].Params[0])
		}, "declared twice"},
		{"parameter label", func(s *catalogue.Service) { s.Actions[0].Params[0].Label.French = "" }, "label is needed"},
		{"parameter kind", func(s *catalogue.Service) { s.Actions[0].Params[0].Kind = "blob" }, "unknown kind"},
		{"destination with key paths", func(s *catalogue.Service) {
			s.REActions[0].Params[0].KeyPaths = true
		}, "destination accepts no key path"},
		{"action parameter with key paths", func(s *catalogue.Service) { s.Actions[0].Params[0].KeyPaths = true }, "no node before it"},
		{"options on a text", func(s *catalogue.Service) {
			s.Actions[0].Params[0].Options = []catalogue.Option{{Value: "a", Label: both("A")}}
		}, "only a choice"},
		{"lookup on a text", func(s *catalogue.Service) { s.Actions[0].Params[0].Lookup = channelLookup }, "only a choice"},
		{"choice with nothing", func(s *catalogue.Service) {
			s.REActions[0].Params[0].Lookup = nil
		}, "options or a lookup"},
		{"choice with both", func(s *catalogue.Service) {
			s.REActions[0].Params[1].Lookup = channelLookup
		}, "options or a lookup"},
		{"option declared twice", func(s *catalogue.Service) {
			p := &s.REActions[0].Params[1]
			p.Options = append(p.Options, p.Options[0])
		}, "empty or declared twice"},
		{"option label", func(s *catalogue.Service) { s.REActions[0].Params[1].Options[0].Label.French = "" }, "needs a label"},
		{"key identifier", func(s *catalogue.Service) { s.Actions[0].Keys[0].ID = "" }, "key"},
		{"key declared twice", func(s *catalogue.Service) { s.Actions[0].Keys[1].ID = "title" }, "declared twice"},
		{"key label", func(s *catalogue.Service) { s.Actions[0].Keys[0].Label.English = "" }, "needs a label"},
		{"key kind", func(s *catalogue.Service) { s.Actions[0].Keys[0].Kind = "" }, "unknown kind"},
		{"key presence", func(s *catalogue.Service) { s.Actions[0].Keys[0].Presence = "sometimes" }, "unknown presence"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := clone(valid())
			c.mutate(&s)
			_, err := catalogue.New(s)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want it to contain %q", err, c.want)
			}
		})
	}
}

func TestNewRefusesAServiceDeclaredTwice(t *testing.T) {
	if _, err := catalogue.New(valid(), valid()); err == nil || !strings.Contains(err.Error(), "declared twice") {
		t.Fatalf("err = %v", err)
	}
}

func TestNewReportsEveryProblem(t *testing.T) {
	s := clone(valid())
	s.Name.French = ""
	s.Actions[0].Keys[0].Kind = ""
	_, err := catalogue.New(s)
	if err == nil || !strings.Contains(err.Error(), "every locale") || !strings.Contains(err.Error(), "unknown kind") {
		t.Fatalf("err = %v", err)
	}
}

func clone(s catalogue.Service) catalogue.Service {
	out := s
	out.Actions = append([]catalogue.Action(nil), s.Actions...)
	out.REActions = append([]catalogue.REAction(nil), s.REActions...)
	for i, a := range out.Actions {
		out.Actions[i].Params = append([]catalogue.Param(nil), a.Params...)
		out.Actions[i].Keys = append([]catalogue.Key(nil), a.Keys...)
	}
	for i, a := range out.REActions {
		out.REActions[i].Params = append([]catalogue.Param(nil), a.Params...)
		for j, p := range out.REActions[i].Params {
			out.REActions[i].Params[j].Options = append([]catalogue.Option(nil), p.Options...)
		}
		out.REActions[i].Keys = append([]catalogue.Key(nil), a.Keys...)
	}
	return out
}

func TestText(t *testing.T) {
	x := catalogue.Localized{English: "a", French: "b"}
	if x.In(catalogue.English) != "a" || x.In(catalogue.French) != "b" || x.In("de") != "a" {
		t.Fatal("a locale picks the wrong text")
	}
	if v := catalogue.Verbatim("x"); v.In(catalogue.English) != "x" || v.In(catalogue.French) != "x" {
		t.Fatal("verbatim differs between locales")
	}
}

func TestComparisons(t *testing.T) {
	r, _ := catalogue.New()
	seen := map[string]bool{}
	for _, c := range r.Comparisons() {
		if seen[c.ID] {
			t.Errorf("%s is declared twice", c.ID)
		}
		seen[c.ID] = true
		if got, ok := r.Comparison(c.ID); !ok || got.ID != c.ID {
			t.Errorf("%s is not found by its identifier", c.ID)
		}
		if c.Label.English == "" || c.Label.French == "" {
			t.Errorf("%s has no label in every locale", c.ID)
		}
		if len(c.Kinds) == 0 || !c.Right.Valid() {
			t.Errorf("%s has kinds %v and a right side %q", c.ID, c.Kinds, c.Right)
		}
		for _, k := range c.Kinds {
			if !k.Valid() {
				t.Errorf("%s applies to the unknown kind %q", c.ID, k)
			}
		}
		if (c.Right == catalogue.RightAmount) != (len(c.Units) > 0) {
			t.Errorf("%s has right side %q and units %v", c.ID, c.Right, c.Units)
		}
	}
	if _, ok := r.Comparison("text.nothing"); ok {
		t.Fatal("an unknown comparison was found")
	}
}

func TestEveryKindHasPresenceComparisons(t *testing.T) {
	r, _ := catalogue.New()
	for _, k := range catalogue.Kinds() {
		for _, id := range []string{"any.is_present", "any.is_absent"} {
			c, ok := r.Comparison(id)
			if !ok || !c.AppliesTo(k) {
				t.Errorf("%s does not apply to %s", id, k)
			}
		}
	}
}

func TestTextComparisonsApplyToTextualKinds(t *testing.T) {
	r, _ := catalogue.New()
	want := []string{
		"text.equals", "text.does_not_equal", "text.contains", "text.does_not_contain",
		"text.starts_with", "text.does_not_start_with", "text.ends_with", "text.does_not_end_with",
	}
	for _, id := range want {
		c, ok := r.Comparison(id)
		if !ok {
			t.Errorf("%s is missing", id)
			continue
		}
		for _, k := range catalogue.Kinds() {
			textual := k == catalogue.Text || k == catalogue.LongText || k == catalogue.URL
			if c.AppliesTo(k) != textual {
				t.Errorf("%s applies to %s: %v", id, k, c.AppliesTo(k))
			}
		}
		if c.Right != catalogue.RightSameKind {
			t.Errorf("%s takes %q", id, c.Right)
		}
	}
}
