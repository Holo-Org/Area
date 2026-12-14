package discord

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"area/server/catalogue"
	"area/server/connectors"
	"area/server/db/store"
)

const (
	botID  = "900"
	userID = "100"
	// Discord permission bits, as the API sends them: decimal strings.
	view   = 1 << 10
	send   = 1 << 11
	admin  = 1 << 3
	basic  = view | send
	ownerA = 7 // the account of the Owner in these tests
)

type fakeGuild struct {
	Name     string
	OwnerID  string
	Roles    map[string]uint64
	Members  map[string]member
	Channels []channel
}

// world is a Discord of a few guilds, served as the REST API answers.
type world struct {
	t      *testing.T
	mu     sync.Mutex
	guilds map[string]*fakeGuild
	posted []map[string]any
	auths  []string
	calls  []string
	srv    *httptest.Server
	// failPost makes the next messages answer with this status.
	failPost int
}

func newWorld(t *testing.T) *world {
	w := &world{t: t, guilds: map[string]*fakeGuild{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/@me", func(rw http.ResponseWriter, r *http.Request) {
		w.send(rw, map[string]string{"id": botID})
	})
	mux.HandleFunc("GET /users/@me/guilds", func(rw http.ResponseWriter, r *http.Request) {
		var out []guild
		for id, g := range w.guilds {
			out = append(out, guild{ID: id, Name: g.Name})
		}
		w.send(rw, out)
	})
	mux.HandleFunc("GET /guilds/{id}", func(rw http.ResponseWriter, r *http.Request) {
		g, ok := w.guilds[r.PathValue("id")]
		if !ok {
			w.fail(rw, 404, 10004, "Unknown Guild")
			return
		}
		w.send(rw, guild{ID: r.PathValue("id"), Name: g.Name, OwnerID: g.OwnerID})
	})
	mux.HandleFunc("GET /guilds/{id}/roles", func(rw http.ResponseWriter, r *http.Request) {
		g := w.guilds[r.PathValue("id")]
		var out []role
		for id, p := range g.Roles {
			out = append(out, role{ID: id, Permissions: strconv.FormatUint(p, 10)})
		}
		w.send(rw, out)
	})
	mux.HandleFunc("GET /guilds/{id}/channels", func(rw http.ResponseWriter, r *http.Request) {
		w.send(rw, w.guilds[r.PathValue("id")].Channels)
	})
	mux.HandleFunc("GET /guilds/{id}/members/{uid}", func(rw http.ResponseWriter, r *http.Request) {
		m, ok := w.guilds[r.PathValue("id")].Members[r.PathValue("uid")]
		if !ok {
			w.fail(rw, 404, 10007, "Unknown Member")
			return
		}
		w.send(rw, m)
	})
	mux.HandleFunc("GET /channels/{id}", func(rw http.ResponseWriter, r *http.Request) {
		for gid, g := range w.guilds {
			for _, ch := range g.Channels {
				if ch.ID == r.PathValue("id") {
					ch.GuildID = gid
					w.send(rw, ch)
					return
				}
			}
		}
		w.fail(rw, 404, 10003, "Unknown Channel")
	})
	mux.HandleFunc("POST /channels/{id}/messages", func(rw http.ResponseWriter, r *http.Request) {
		if w.failPost != 0 {
			rw.Header().Set("Retry-After", "3")
			w.fail(rw, w.failPost, 0, "You are being rate limited.")
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.t.Errorf("the message body is not JSON: %v", err)
		}
		body["channel"] = r.PathValue("id")
		w.posted = append(w.posted, body)
		w.send(rw, map[string]string{"id": "1"})
	})
	w.srv = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		defer w.mu.Unlock()
		w.auths = append(w.auths, r.Header.Get("Authorization"))
		w.calls = append(w.calls, r.Method+" "+r.URL.Path)
		mux.ServeHTTP(rw, r)
	}))
	t.Cleanup(w.srv.Close)
	return w
}

func (w *world) fail(rw http.ResponseWriter, status, code int, msg string) {
	rw.WriteHeader(status)
	w.send(rw, map[string]any{"message": msg, "code": code})
}

func (w *world) send(rw http.ResponseWriter, v any) {
	if err := json.NewEncoder(rw).Encode(v); err != nil {
		w.t.Errorf("the fake Discord could not answer: %v", err)
	}
}

func (w *world) connector(linked bool) *Connector {
	c := New("bot-secret", func(_ context.Context, account int64) (string, error) {
		if !linked || account != ownerA {
			return "", ErrNotLinked
		}
		return userID, nil
	})
	c.Client.BaseURL = w.srv.URL
	c.Now = func() time.Time { return time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC) }
	return c
}

func text(id, name string, pos int, ow ...overwrite) channel {
	return channel{ID: id, Name: name, Type: typeText, Position: pos, Overwrites: ow}
}

// team is one guild where the bot and the Owner are plain members, with channels
// for every combination of who may write.
func (w *world) team() *fakeGuild {
	g := &fakeGuild{
		Name:    "Team",
		OwnerID: "1",
		Roles:   map[string]uint64{"g1": basic},
		Members: map[string]member{botID: {}, userID: {}},
		Channels: []channel{
			text("201", "general", 0),
			text("202", "staff", 1, overwrite{ID: "g1", Type: 0, Deny: strconv.Itoa(view)}, overwrite{ID: botID, Type: 1, Allow: strconv.Itoa(basic)}),
			text("203", "no-bot", 2, overwrite{ID: botID, Type: 1, Deny: strconv.Itoa(send)}),
			text("204", "no-user", 3, overwrite{ID: userID, Type: 1, Deny: strconv.Itoa(view)}),
			{ID: "205", Name: "voice", Type: 2, Position: 4},
			text("206", "news", 5),
		},
	}
	w.guilds["g1"] = g
	return g
}

func values(opts []catalogue.Option) []string {
	var v []string
	for _, o := range opts {
		v = append(v, o.Value)
	}
	return v
}

func TestOnlyChannelsWhereTheBotAndTheOwnerCanBothWriteAreOffered(t *testing.T) {
	w := newWorld(t)
	w.team()
	// Another server where the Owner is not a member: nothing from it.
	w.guilds["g2"] = &fakeGuild{Name: "Elsewhere", OwnerID: "2", Roles: map[string]uint64{"g2": basic},
		Members:  map[string]member{botID: {}},
		Channels: []channel{text("301", "random", 0)}}
	opts, err := w.connector(true).Lookup(context.Background(), catalogue.LookupQuery{Owner: ownerA, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"201", "206"}
	if got := values(opts); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("offered %v, want %v: not the staff channel (the Owner cannot see it), not the one the bot cannot write in, not the one the Owner cannot see, not the voice channel, not another server", got, want)
	}
	if got := opts[0].Label.English; got != "Team / #general" {
		t.Errorf("label = %q", got)
	}
}

func TestLookupSearchesTheLabelAndHonoursTheLimit(t *testing.T) {
	w := newWorld(t)
	w.team()
	c := w.connector(true)
	opts, _ := c.Lookup(context.Background(), catalogue.LookupQuery{Owner: ownerA, Search: "NEW", Limit: 100})
	if got := values(opts); fmt.Sprint(got) != "[206]" {
		t.Fatalf("search NEW = %v", got)
	}
	opts, _ = c.Lookup(context.Background(), catalogue.LookupQuery{Owner: ownerA, Search: "team /", Limit: 1})
	if len(opts) != 1 {
		t.Fatalf("limit 1 gave %d options", len(opts))
	}
}

func TestLookupSaysWhyItCannotList(t *testing.T) {
	w := newWorld(t)
	w.team()
	if _, err := w.connector(false).Lookup(context.Background(), catalogue.LookupQuery{Owner: ownerA}); !errors.Is(err, ErrNotLinked) {
		t.Errorf("an Owner without a Discord account: %v", err)
	}
	if _, err := New("", nil).Lookup(context.Background(), catalogue.LookupQuery{Owner: ownerA}); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("a server without a bot token: %v", err)
	}
}

func TestPermissions(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	later := now.Add(time.Hour)
	earlier := now.Add(-time.Hour)
	g := guildView{ID: "g", OwnerID: "boss", Roles: map[string]uint64{"g": basic, "mute": 0, "adm": admin, "talk": send}}
	deny := func(p uint64) string { return strconv.FormatUint(p, 10) }
	cases := []struct {
		name string
		ch   channel
		who  string
		m    member
		want bool
	}{
		{"@everyone may write", channel{}, "u", member{}, true},
		{"the owner of the server may always write", channel{Overwrites: []overwrite{{ID: "g", Deny: deny(view)}}}, "boss", member{}, true},
		{"an administrator ignores every overwrite", channel{Overwrites: []overwrite{{ID: "g", Deny: deny(view)}}}, "u", member{Roles: []string{"adm"}}, true},
		{"@everyone denied the view", channel{Overwrites: []overwrite{{ID: "g", Deny: deny(view)}}}, "u", member{}, false},
		{"a role's allow beats @everyone's deny", channel{Overwrites: []overwrite{
			{ID: "g", Deny: deny(view)}, {ID: "talk", Allow: deny(view)}}}, "u", member{Roles: []string{"talk"}}, true},
		{"a member's deny beats a role's allow", channel{Overwrites: []overwrite{
			{ID: "talk", Allow: deny(send)}, {ID: "u", Type: 1, Deny: deny(send)}}}, "u", member{Roles: []string{"talk"}}, false},
		{"a member's allow beats everything before it", channel{Overwrites: []overwrite{
			{ID: "g", Deny: deny(view | send)}, {ID: "u", Type: 1, Allow: deny(basic)}}}, "u", member{}, true},
		{"sending without the view is not enough", channel{Overwrites: []overwrite{{ID: "g", Deny: deny(view)}}}, "u", member{Roles: []string{"talk"}}, false},
		{"an overwrite of a role the member lacks does nothing", channel{Overwrites: []overwrite{{ID: "mute", Deny: deny(send)}}}, "u", member{}, true},
		{"another member's overwrite does nothing", channel{Overwrites: []overwrite{{ID: "x", Type: 1, Deny: deny(send)}}}, "u", member{}, true},
		{"a member in timeout cannot send", channel{}, "u", member{TimedOutUntil: &later}, false},
		{"a timeout that is over does nothing", channel{}, "u", member{TimedOutUntil: &earlier}, true},
	}
	for _, tc := range cases {
		if got := canWrite(g, tc.ch, tc.who, tc.m, now); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestCheckRefusesWhatTheBotOrTheOwnerCannotWriteIn(t *testing.T) {
	w := newWorld(t)
	w.team()
	c := w.connector(true)
	cases := map[string]string{
		"201":  "",
		"202":  "you cannot write",
		"203":  "bot cannot write",
		"204":  "you cannot write",
		"205":  "not a text channel",
		"299":  "cannot see this channel",
		"../x": "choose a channel",
		"":     "choose a channel",
	}
	for id, want := range cases {
		err := c.Check(context.Background(), ownerA, map[string]string{"channel": id})
		var pe *connectors.ParamError
		switch {
		case want == "" && err != nil:
			t.Errorf("%q: %v", id, err)
		case want != "" && !errors.As(err, &pe):
			t.Errorf("%q: got %v, want a ParamError about %q", id, err, want)
		case want != "" && (!strings.Contains(pe.Message, want) || pe.Param != "channel"):
			t.Errorf("%q: %v, want %q", id, pe, want)
		}
	}
	var pe *connectors.ParamError
	if err := w.connector(false).Check(context.Background(), ownerA, map[string]string{"channel": "201"}); !errors.As(err, &pe) || !strings.Contains(pe.Message, "link your Discord") {
		t.Errorf("an Owner without a Discord account: %v", err)
	}
}

func perform(c *Connector, channel, msg string) error {
	_, err := c.Perform(context.Background(), connectors.Call{Owner: ownerA, Key: "run-1/node_2",
		Params: map[string]string{"channel": channel, "message": msg}})
	return err
}

func TestTheMessageMentionsTheOwnerAndNobodyElse(t *testing.T) {
	w := newWorld(t)
	w.team()
	// A pull request title written by a stranger tries to ping everyone.
	msg := "Review: @everyone <@&55> <@666> https://github.com/o/r/pull/7"
	if err := perform(w.connector(true), "201", msg); err != nil {
		t.Fatal(err)
	}
	if len(w.posted) != 1 {
		t.Fatalf("%d messages posted", len(w.posted))
	}
	p := w.posted[0]
	if p["content"] != "<@100> "+msg {
		t.Errorf("content = %q", p["content"])
	}
	am, _ := json.Marshal(p["allowed_mentions"])
	if string(am) != `{"users":["100"]}` {
		t.Errorf("allowed_mentions = %s, want the Owner alone and no parse", am)
	}
	if p["channel"] != "201" {
		t.Errorf("posted in %v", p["channel"])
	}
	if n, _ := p["nonce"].(string); len(n) != 25 || p["enforce_nonce"] != true {
		t.Errorf("nonce %q, enforce_nonce %v: a retry could post twice", p["nonce"], p["enforce_nonce"])
	}
}

func TestThePermissionsAreCheckedAgainBeforeEachMessage(t *testing.T) {
	w := newWorld(t)
	g := w.team()
	c := w.connector(true)
	if err := perform(c, "201", "one"); err != nil {
		t.Fatal(err)
	}
	// The Owner loses the right to write after the workflow was saved.
	g.Channels[0] = text("201", "general", 0, overwrite{ID: userID, Type: 1, Deny: strconv.Itoa(send)})
	err := perform(c, "201", "two")
	var pe *connectors.ParamError
	if !errors.As(err, &pe) {
		t.Fatalf("got %v, want the channel refused", err)
	}
	if len(w.posted) != 1 {
		t.Fatalf("%d messages posted, want only the first", len(w.posted))
	}
}

func TestALongMessageIsCutToDiscordsLimit(t *testing.T) {
	w := newWorld(t)
	w.team()
	if err := perform(w.connector(true), "201", strings.Repeat("é", 3000)); err != nil {
		t.Fatal(err)
	}
	got := w.posted[0]["content"].(string)
	if n := units(got); n > MaxContent {
		t.Fatalf("content is %d units, over %d", n, MaxContent)
	}
	if !strings.HasPrefix(got, "<@100> ") || !strings.HasSuffix(got, "…") {
		t.Errorf("the mention must stay and the cut must show: %q…%q", got[:12], got[len(got)-6:])
	}
	// An astral character counts as two units: the limit holds for them too.
	w.posted = nil
	if err := perform(w.connector(true), "201", strings.Repeat("😀", 3000)); err != nil {
		t.Fatal(err)
	}
	if n := units(w.posted[0]["content"].(string)); n > MaxContent {
		t.Fatalf("astral content is %d units", n)
	}
}

func TestAnEmptyMessageIsRefusedBeforeAnyCall(t *testing.T) {
	w := newWorld(t)
	w.team()
	var pe *connectors.ParamError
	if err := perform(w.connector(true), "201", "  \n "); !errors.As(err, &pe) || pe.Param != "message" {
		t.Fatalf("got %v", err)
	}
	if len(w.calls) != 0 {
		t.Fatalf("%d calls for an empty message", len(w.calls))
	}
}

func TestTheBotTokenIsOnlyInTheAuthorizationHeader(t *testing.T) {
	w := newWorld(t)
	w.team()
	c := w.connector(true)
	if err := perform(c, "201", "hi"); err != nil {
		t.Fatal(err)
	}
	for _, a := range w.auths {
		if a != "Bot bot-secret" {
			t.Fatalf("Authorization = %q", a)
		}
	}
	w.failPost = 429
	err := perform(c, "201", "again")
	if err == nil {
		t.Fatal("a 429 is an error")
	}
	var api *APIError
	if !errors.As(err, &api) || api.RetryAfter != 3*time.Second {
		t.Errorf("the wait Discord asked for is lost: %v", err)
	}
	if strings.Contains(err.Error(), "bot-secret") {
		t.Errorf("the error holds the token: %v", err)
	}
}

func TestTheCatalogueDeclarationIsValid(t *testing.T) {
	c := New("", nil)
	reg, err := catalogue.New(c.Service())
	if err != nil {
		t.Fatal(err)
	}
	a, ok := reg.REAction(PostMessageID)
	if !ok {
		t.Fatalf("%s is not in the catalogue", PostMessageID)
	}
	for _, p := range a.Params {
		switch p.ID {
		case "channel":
			if !p.Destination || p.Lookup == nil || p.KeyPaths {
				t.Errorf("the channel is a looked-up destination that takes no key path: %+v", p)
			}
		case "message":
			if !p.KeyPaths || !p.Required {
				t.Errorf("the message takes key paths: %+v", p)
			}
		default:
			t.Errorf("unexpected parameter %q", p.ID)
		}
	}
}

type identities []store.ExternalIdentity

func (i identities) ListExternalIdentities(context.Context, int64) ([]store.ExternalIdentity, error) {
	return i, nil
}

func TestTheOwnersDiscordIdIsTheSubjectOfTheirDiscordIdentity(t *testing.T) {
	ids := IdentitiesFrom(identities{{Provider: "github", Subject: "octocat"}, {Provider: "discord", Subject: "123"}})
	if got, err := ids(context.Background(), 1); err != nil || got != "123" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := IdentitiesFrom(identities{{Provider: "github", Subject: "octocat"}})(context.Background(), 1); !errors.Is(err, ErrNotLinked) {
		t.Fatalf("without a Discord identity: %v", err)
	}
}
