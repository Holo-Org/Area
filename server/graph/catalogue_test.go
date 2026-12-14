package graph_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"area/server/api"
	"area/server/catalogue"
	"area/server/graph"
	"area/server/graph/model"
)

func both(en, fr string) catalogue.Localized { return catalogue.Localized{English: en, French: fr} }

type recorded struct{ q catalogue.LookupQuery }

func fixture(t *testing.T, lookup catalogue.Lookup) *catalogue.Registry {
	t.Helper()
	r, err := catalogue.New(
		catalogue.Service{
			ID: "github", Name: both("GitHub", "GitHub"), Description: both("Code hosting", "Hébergement de code"), Provider: "github",
			Actions: []catalogue.Action{{
				ID: "github.review_requested", Name: both("Review requested", "Revue demandée"), Description: both("d", "d"),
				Params: []catalogue.Param{{ID: "repository", Label: both("Repository", "Dépôt"), Kind: catalogue.Text, Required: true}},
				Keys:   []catalogue.Key{{ID: "title", Label: both("Title", "Titre"), Kind: catalogue.Text, Presence: catalogue.Always}},
			}},
		},
		catalogue.Service{
			ID: "discord", Name: both("Discord", "Discord"), Description: both("Chat", "Messagerie"),
			REActions: []catalogue.REAction{{
				ID: "discord.post_message", Name: both("Post a message", "Publier un message"), Description: both("d", "d"),
				Params: []catalogue.Param{
					{ID: "channel", Label: both("Channel", "Salon"), Kind: catalogue.Choice, Required: true, Destination: true, Lookup: lookup},
					{ID: "style", Label: both("Style", "Style"), Kind: catalogue.Choice, Options: []catalogue.Option{{Value: "plain", Label: both("Plain", "Simple")}}},
					{ID: "body", Label: both("Body", "Corps"), Kind: catalogue.LongText, Required: true, KeyPaths: true},
				},
			}},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func handler(res *graph.Resolver) http.Handler {
	res.ServerVersion = func(context.Context) (string, error) { return "test", nil }
	return api.New(res, api.Production, slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
}

type response struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message    string         `json:"message"`
		Extensions map[string]any `json:"extensions"`
	} `json:"errors"`
}

func (r response) code() string {
	if len(r.Errors) != 1 {
		return ""
	}
	code, _ := r.Errors[0].Extensions["code"].(string)
	return code
}

func run(t *testing.T, h http.Handler, q string) response {
	t.Helper()
	return runWith(t, h, q, nil)
}

func runWith(t *testing.T, h http.Handler, q string, variables map[string]any) response {
	t.Helper()
	payload, _ := json.Marshal(map[string]any{"query": q, "variables": variables})
	req := httptest.NewRequest(http.MethodPost, api.Path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var resp response
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("status %d, not a GraphQL response: %q", rec.Code, rec.Body.String())
	}
	return resp
}

const wholeCatalogue = `
query($locale: Locale!) {
  catalogue(locale: $locale) {
    services { id name description provider
      actions { id name description keys { id label kind presence }
        parameters { id label kind required acceptsKeyPaths destination lookedUp options { value label } } }
      reactions { id name description keys { id label kind presence }
        parameters { id label kind required acceptsKeyPaths destination lookedUp options { value label } } } }
    comparisons { id label kinds rightSide units }
  }
}`

func runWhole(t *testing.T, h http.Handler, locale string) response {
	t.Helper()
	return runWith(t, h, wholeCatalogue, map[string]any{"locale": locale})
}

type catalogueData struct {
	Catalogue struct {
		Services []struct {
			ID, Name, Description string
			Provider              *string
			Actions               []struct {
				ID, Name string
				Keys     []struct{ ID, Label, Kind, Presence string }
				Params   []struct {
					ID, Label, Kind                        string
					Required, AcceptsKeyPaths, Destination bool
					LookedUp                               bool
					Options                                []struct{ Value, Label string }
				} `json:"parameters"`
			}
			Reactions []struct {
				ID     string
				Params []struct {
					ID                    string
					Destination, LookedUp bool
					AcceptsKeyPaths       bool
					Options               []struct{ Value, Label string }
				} `json:"parameters"`
			}
		}
		Comparisons []struct {
			ID, Label, RightSide string
			Kinds, Units         []string
		}
	}
}

func decode(t *testing.T, resp response) catalogueData {
	t.Helper()
	if len(resp.Errors) != 0 {
		t.Fatalf("errors: %+v", resp.Errors)
	}
	var d catalogueData
	if err := json.Unmarshal(resp.Data, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestCatalogueIsPublicAndAnsweredFromTheRegistry(t *testing.T) {
	h := handler(&graph.Resolver{Registry: fixture(t, nil2)})
	d := decode(t, runWhole(t, h, "EN"))

	if len(d.Catalogue.Services) != 2 {
		t.Fatalf("services = %+v", d.Catalogue.Services)
	}
	gh, dc := d.Catalogue.Services[0], d.Catalogue.Services[1]
	if gh.ID != "github" || gh.Name != "GitHub" || gh.Description != "Code hosting" || gh.Provider == nil || *gh.Provider != "github" {
		t.Errorf("github = %+v", gh)
	}
	if dc.Provider != nil {
		t.Errorf("discord has a provider %q", *dc.Provider)
	}
	if len(gh.Actions) != 1 || gh.Actions[0].ID != "github.review_requested" || gh.Actions[0].Name != "Review requested" {
		t.Fatalf("github actions = %+v", gh.Actions)
	}
	if k := gh.Actions[0].Keys; len(k) != 1 || k[0].Kind != "TEXT" || k[0].Presence != "ALWAYS" {
		t.Errorf("keys = %+v", k)
	}
	if p := gh.Actions[0].Params; len(p) != 1 || !p[0].Required || p[0].Kind != "TEXT" || p[0].AcceptsKeyPaths || p[0].Destination {
		t.Errorf("action parameters = %+v", p)
	}
	if len(dc.Actions) != 0 || len(dc.Reactions) != 1 || dc.Reactions[0].ID != "discord.post_message" {
		t.Fatalf("discord = %+v", dc)
	}
	ps := dc.Reactions[0].Params
	if !ps[0].Destination || !ps[0].LookedUp || ps[0].AcceptsKeyPaths || len(ps[0].Options) != 0 {
		t.Errorf("channel = %+v", ps[0])
	}
	if ps[1].LookedUp || len(ps[1].Options) != 1 || ps[1].Options[0] != (struct{ Value, Label string }{"plain", "Plain"}) {
		t.Errorf("style = %+v", ps[1])
	}
	if !ps[2].AcceptsKeyPaths || ps[2].Destination {
		t.Errorf("body = %+v", ps[2])
	}
}

func TestCatalogueSpeaksTheLocaleAsked(t *testing.T) {
	h := handler(&graph.Resolver{Registry: fixture(t, nil2)})
	fr := decode(t, runWhole(t, h, "FR"))
	if fr.Catalogue.Services[0].Description != "Hébergement de code" || fr.Catalogue.Services[0].Actions[0].Name != "Revue demandée" {
		t.Errorf("french = %+v", fr.Catalogue.Services[0])
	}
	if fr.Catalogue.Services[1].Reactions[0].Params[1].Options[0].Label != "Simple" {
		t.Errorf("option = %+v", fr.Catalogue.Services[1].Reactions[0].Params[1].Options)
	}
	frComparison := map[string]string{}
	for _, c := range fr.Catalogue.Comparisons {
		frComparison[c.ID] = c.Label
	}
	if frComparison["text.starts_with"] != "commence par" {
		t.Errorf("comparison = %q", frComparison["text.starts_with"])
	}

	def := decode(t, run(t, h, `{ catalogue { services { description } } }`))
	if def.Catalogue.Services[0].Description != "Code hosting" {
		t.Errorf("default locale gave %q", def.Catalogue.Services[0].Description)
	}
}

func TestCatalogueListsTheComparisonsOfEachKind(t *testing.T) {
	h := handler(&graph.Resolver{Registry: fixture(t, nil2)})
	d := decode(t, runWhole(t, h, "EN"))
	byID := map[string][]string{}
	for _, c := range d.Catalogue.Comparisons {
		byID[c.ID] = c.Kinds
	}
	if got := strings.Join(byID["text.contains"], ","); got != "TEXT,LONG_TEXT,URL" {
		t.Errorf("text.contains applies to %s", got)
	}
	if len(byID["any.is_absent"]) != len(catalogue.Kinds()) {
		t.Errorf("any.is_absent applies to %v", byID["any.is_absent"])
	}
}

func TestAnEmptyRegistryAnswersEmptyLists(t *testing.T) {
	r, _ := catalogue.New()
	h := handler(&graph.Resolver{Registry: r})
	resp := run(t, h, `{ catalogue { services { id } comparisons { id } } }`)
	if len(resp.Errors) != 0 || !strings.Contains(string(resp.Data), `"services":[]`) {
		t.Fatalf("response = %s %+v", resp.Data, resp.Errors)
	}
}

func TestTheWholeCatalogueFitsTheCostLimit(t *testing.T) {
	h := handler(&graph.Resolver{Registry: fixture(t, nil2)})
	if resp := runWhole(t, h, "EN"); len(resp.Errors) != 0 {
		t.Fatalf("errors: %+v", resp.Errors)
	}
}

func TestAnOutgrownRegistryIsRefusedByTheCostLimit(t *testing.T) {
	var services []catalogue.Service
	for i := range 40 {
		id := "s" + string(rune('a'+i%26)) + string(rune('a'+i/26))
		a := catalogue.Action{ID: id + ".a", Name: both("n", "n"), Description: both("d", "d")}
		for j := range 10 {
			a.Params = append(a.Params, catalogue.Param{ID: "p" + string(rune('a'+j)), Label: both("l", "l"), Kind: catalogue.Text})
		}
		services = append(services, catalogue.Service{ID: id, Name: both("n", "n"), Description: both("d", "d"), Actions: []catalogue.Action{a}})
	}
	r, err := catalogue.New(services...)
	if err != nil {
		t.Fatal(err)
	}
	resp := runWhole(t, handler(&graph.Resolver{Registry: r}), "EN")
	if len(resp.Errors) == 0 || !strings.Contains(resp.Errors[0].Message, "complexity") {
		t.Fatalf("response = %s %+v", resp.Data, resp.Errors)
	}
}

func nil2(context.Context, catalogue.LookupQuery) ([]catalogue.Option, error) { return nil, nil }

const optionsQuery = `{ parameterOptions(component: "discord.post_message", parameter: "channel", search: "gen", first: 2) { value label } }`

func TestOptionsNeedASignedInAccount(t *testing.T) {
	called := false
	lookup := func(context.Context, catalogue.LookupQuery) ([]catalogue.Option, error) {
		called = true
		return nil, nil
	}
	for name, owner := range map[string]func(context.Context) (int64, bool){
		"no sign-in at all": nil,
		"not signed in":     func(context.Context) (int64, bool) { return 0, false },
	} {
		t.Run(name, func(t *testing.T) {
			h := handler(&graph.Resolver{Registry: fixture(t, lookup), Owner: owner})
			if resp := run(t, h, optionsQuery); resp.code() != graph.CodeUnauthenticated {
				t.Fatalf("response = %s %+v", resp.Data, resp.Errors)
			}
			if called {
				t.Fatal("the lookup ran for nobody")
			}
		})
	}
}

func TestOptionsAreLookedUpForTheOwner(t *testing.T) {
	var got catalogue.LookupQuery
	lookup := func(_ context.Context, q catalogue.LookupQuery) ([]catalogue.Option, error) {
		got = q
		return []catalogue.Option{
			{Value: "1", Label: catalogue.Verbatim("server / general")},
			{Value: "2", Label: both("server / b", "serveur / b")},
			{Value: "3", Label: catalogue.Verbatim("server / c")},
		}, nil
	}
	h := handler(&graph.Resolver{Registry: fixture(t, lookup), Owner: func(context.Context) (int64, bool) { return 42, true }})
	resp := run(t, h, `{ parameterOptions(component: "discord.post_message", parameter: "channel", search: "gen", first: 2, locale: FR) { value label } }`)
	if len(resp.Errors) != 0 {
		t.Fatalf("errors: %+v", resp.Errors)
	}
	if got != (catalogue.LookupQuery{Owner: 42, Search: "gen", Limit: 2}) {
		t.Errorf("lookup was asked %+v", got)
	}
	var d struct {
		ParameterOptions []struct{ Value, Label string }
	}
	if err := json.Unmarshal(resp.Data, &d); err != nil {
		t.Fatal(err)
	}
	if len(d.ParameterOptions) != 2 || d.ParameterOptions[1].Label != "serveur / b" {
		t.Errorf("options = %+v", d.ParameterOptions)
	}
}

func TestOptionsRefuseWhatIsNotLookedUp(t *testing.T) {
	h := handler(&graph.Resolver{Registry: fixture(t, nil2), Owner: func(context.Context) (int64, bool) { return 1, true }})
	for name, q := range map[string]string{
		"unknown component": `{ parameterOptions(component: "discord.nothing", parameter: "channel") { value } }`,
		"unknown parameter": `{ parameterOptions(component: "discord.post_message", parameter: "nothing") { value } }`,
		"declared options":  `{ parameterOptions(component: "discord.post_message", parameter: "style") { value } }`,
		"not a choice":      `{ parameterOptions(component: "github.review_requested", parameter: "repository") { value } }`,
	} {
		t.Run(name, func(t *testing.T) {
			if resp := run(t, h, q); resp.code() != graph.CodeNotFound {
				t.Fatalf("response = %s %+v", resp.Data, resp.Errors)
			}
		})
	}
}

func TestOptionsAreBounded(t *testing.T) {
	lookup := func(context.Context, catalogue.LookupQuery) ([]catalogue.Option, error) {
		t.Fatal("lookup ran")
		return nil, nil
	}
	h := handler(&graph.Resolver{Registry: fixture(t, lookup), Owner: func(context.Context) (int64, bool) { return 1, true }})
	const head = `{ parameterOptions(component: "discord.post_message", parameter: "channel", `
	for name, q := range map[string]string{
		"first is zero":      head + `first: 0) { value } }`,
		"first is too large": head + `first: 101) { value } }`,
		"search is too long": head + `search: "` + strings.Repeat("é", catalogue.MaxSearchLength+1) + `") { value } }`,
	} {
		t.Run(name, func(t *testing.T) {
			if resp := run(t, h, q); resp.code() != graph.CodeBadInput {
				t.Fatalf("response = %s %+v", resp.Data, resp.Errors)
			}
		})
	}
}

func TestOptionsCostScalesWithFirst(t *testing.T) {
	h := handler(&graph.Resolver{Registry: fixture(t, nil2), Owner: func(context.Context) (int64, bool) { return 1, true }})
	one := `parameterOptions(component: "discord.post_message", parameter: "channel", first: 100) { value label }`
	var aliased strings.Builder
	aliased.WriteString("{ ")
	for i := range 6 {
		aliased.WriteString("o" + string(rune('a'+i)) + ": " + one + " ")
	}
	aliased.WriteString("}")
	if resp := run(t, h, aliased.String()); len(resp.Errors) == 0 || !strings.Contains(resp.Errors[0].Message, "complexity") {
		t.Fatalf("response = %s %+v", resp.Data, resp.Errors)
	}
}

func TestALookupFailureIsNotShownToTheClient(t *testing.T) {
	lookup := func(context.Context, catalogue.LookupQuery) ([]catalogue.Option, error) {
		return nil, errors.New("discord answered 500 with token abc")
	}
	h := handler(&graph.Resolver{Registry: fixture(t, lookup), Owner: func(context.Context) (int64, bool) { return 1, true }})
	resp := run(t, h, optionsQuery)
	if len(resp.Errors) != 1 || strings.Contains(resp.Errors[0].Message, "token") {
		t.Fatalf("response = %+v", resp.Errors)
	}
}

func TestEveryCatalogueEnumIsInTheSchema(t *testing.T) {
	for _, l := range catalogue.Locales() {
		if !model.Locale(strings.ToUpper(string(l))).IsValid() {
			t.Errorf("locale %s", l)
		}
	}
	for _, k := range catalogue.Kinds() {
		if !model.Kind(strings.ToUpper(string(k))).IsValid() {
			t.Errorf("kind %s", k)
		}
	}
	if len(catalogue.Locales()) != len(model.AllLocale) || len(catalogue.Kinds()) != len(model.AllKind) {
		t.Error("the schema and the catalogue disagree on the number of locales or kinds")
	}
	for _, p := range []catalogue.Presence{catalogue.Always, catalogue.Maybe} {
		if !model.Presence(strings.ToUpper(string(p))).IsValid() {
			t.Errorf("presence %s", p)
		}
	}
	for _, r := range []catalogue.RightSide{catalogue.RightNone, catalogue.RightSameKind, catalogue.RightOption, catalogue.RightAmount} {
		if !model.RightSide(strings.ToUpper(string(r))).IsValid() {
			t.Errorf("right side %s", r)
		}
	}
	for _, u := range []catalogue.Unit{catalogue.Days, catalogue.Hours} {
		if !model.Unit(strings.ToUpper(string(u))).IsValid() {
			t.Errorf("unit %s", u)
		}
	}
	if len(model.AllPresence) != 2 || len(model.AllRightSide) != 4 || len(model.AllUnit) != 2 {
		t.Error("the schema has an enum value the catalogue does not")
	}
}
