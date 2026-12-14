package discord

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf16"

	"area/server/catalogue"
	"area/server/connectors"
	"area/server/db/store"
)

// PostMessageID is the identifier of the REAction in the catalogue.
const PostMessageID = "discord.post_message"

// MaxContent is Discord's limit on the content of a message.
const MaxContent = 2000

// Provider is the provider of the external identity that holds the Owner's
// Discord user id as its subject.
const Provider = "discord"

var (
	// ErrNotLinked means the Owner has no Discord user id stored.
	ErrNotLinked = errors.New("no Discord account is linked to this account")
	// ErrNotConfigured means the server has no bot token.
	ErrNotConfigured = errors.New("this server is not configured for Discord")

	snowflake = regexp.MustCompile(`^[0-9]{1,20}$`)
)

// Identities returns the Discord user id of an account, or ErrNotLinked.
type Identities func(ctx context.Context, account int64) (string, error)

// IdentityQueries is the part of the database the connector reads.
type IdentityQueries interface {
	ListExternalIdentities(ctx context.Context, accountID int64) ([]store.ExternalIdentity, error)
}

// IdentitiesFrom reads the Owner's Discord user id from their external
// identities. Until the OAuth link of T57 exists, a row is inserted by hand:
//
//	INSERT INTO external_identities (account_id, provider, subject)
//	VALUES (<account>, 'discord', '<Discord user id>');
func IdentitiesFrom(q IdentityQueries) Identities {
	return func(ctx context.Context, account int64) (string, error) {
		ids, err := q.ListExternalIdentities(ctx, account)
		if err != nil {
			return "", err
		}
		for _, id := range ids {
			if id.Provider == Provider {
				return id.Subject, nil
			}
		}
		return "", ErrNotLinked
	}
}

// Connector is the REAction "Post a channel message".
type Connector struct {
	// Client is nil when the server has no bot token.
	Client     *Client
	Identities Identities
	// Now is time.Now, except in tests.
	Now func() time.Time
}

var _ connectors.REAction = (*Connector)(nil)

// New returns a connector; an empty botToken leaves it unconfigured.
func New(botToken string, ids Identities) *Connector {
	c := &Connector{Identities: ids, Now: time.Now}
	if botToken != "" {
		c.Client = NewClient(botToken)
	}
	return c
}

func (c *Connector) now() time.Time {
	if c.Now == nil {
		return time.Now()
	}
	return c.Now()
}

func (c *Connector) ready() error {
	if c.Client == nil || c.Identities == nil {
		return ErrNotConfigured
	}
	return nil
}

// room is a guild as the checks need it, read once per operation.
type room struct {
	guildView
	name string
	bot  *member
	user *member
}

// open reads what is needed to tell whether the bot and the Owner can write in a
// guild's channels. It returns nil when either is not in the guild.
func (c *Connector) open(ctx context.Context, guildID, name, botID, userID string) (*room, error) {
	user, err := c.Client.member(ctx, guildID, userID)
	if err != nil || user == nil {
		return nil, err
	}
	bot, err := c.Client.member(ctx, guildID, botID)
	if err != nil || bot == nil {
		return nil, err
	}
	g, err := c.Client.guild(ctx, guildID)
	if err != nil {
		return nil, err
	}
	rs, err := c.Client.roles(ctx, guildID)
	if err != nil {
		return nil, err
	}
	r := &room{guildView: guildView{ID: guildID, OwnerID: g.OwnerID, Roles: map[string]uint64{}}, name: name, bot: bot, user: user}
	for _, x := range rs {
		r.Roles[x.ID] = bits(x.Permissions)
	}
	if r.name == "" {
		r.name = g.Name
	}
	return r, nil
}

func (r *room) both(ch channel, botID, userID string, now time.Time) bool {
	return canWrite(r.guildView, ch, botID, *r.bot, now) && canWrite(r.guildView, ch, userID, *r.user, now)
}

// Lookup lists the channels in which both the bot and the Owner can write, as
// "server / #channel". A channel the Owner cannot see is never listed, even if the
// bot can: one bot serves every Owner, and it would otherwise name the private
// channels of every server it is in.
func (c *Connector) Lookup(ctx context.Context, q catalogue.LookupQuery) ([]catalogue.Option, error) {
	if err := c.ready(); err != nil {
		return nil, err
	}
	userID, err := c.Identities(ctx, q.Owner)
	if err != nil {
		return nil, err
	}
	botID, err := c.Client.me(ctx)
	if err != nil {
		return nil, err
	}
	gs, err := c.Client.guilds(ctx)
	if err != nil {
		return nil, err
	}
	sort.Slice(gs, func(i, j int) bool { return strings.ToLower(gs[i].Name) < strings.ToLower(gs[j].Name) })

	search := strings.ToLower(strings.TrimSpace(q.Search))
	now := c.now()
	var out []catalogue.Option
	for _, g := range gs {
		if q.Limit > 0 && len(out) >= q.Limit {
			break
		}
		r, err := c.open(ctx, g.ID, g.Name, botID, userID)
		if err != nil {
			return nil, err
		}
		if r == nil {
			continue
		}
		chs, err := c.Client.channels(ctx, g.ID)
		if err != nil {
			return nil, err
		}
		sort.Slice(chs, func(i, j int) bool {
			if chs[i].Position != chs[j].Position {
				return chs[i].Position < chs[j].Position
			}
			return chs[i].ID < chs[j].ID
		})
		for _, ch := range chs {
			label := r.name + " / #" + ch.Name
			if (ch.Type != typeText && ch.Type != typeAnnouncement) ||
				!strings.Contains(strings.ToLower(label), search) || !r.both(ch, botID, userID, now) {
				continue
			}
			out = append(out, catalogue.Option{Value: ch.ID, Label: catalogue.Verbatim(label)})
			if q.Limit > 0 && len(out) >= q.Limit {
				break
			}
		}
	}
	return out, nil
}

// Check refuses a channel that the bot or the Owner cannot write in, or that
// does not exist. It runs when a workflow is saved and again before each message.
func (c *Connector) Check(ctx context.Context, owner int64, params map[string]string) error {
	_, _, err := c.check(ctx, owner, params["channel"])
	return err
}

func (c *Connector) check(ctx context.Context, owner int64, channelID string) (userID string, ch channel, err error) {
	bad := func(msg string) error { return &connectors.ParamError{Param: "channel", Message: msg} }
	if err := c.ready(); err != nil {
		return "", ch, err
	}
	if !snowflake.MatchString(channelID) {
		return "", ch, bad("choose a channel from the list")
	}
	if userID, err = c.Identities(ctx, owner); errors.Is(err, ErrNotLinked) {
		return "", ch, bad("link your Discord account first")
	} else if err != nil {
		return "", ch, err
	}
	botID, err := c.Client.me(ctx)
	if err != nil {
		return "", ch, err
	}
	switch ch, err = c.Client.channel(ctx, channelID); {
	case notFound(err):
		return "", ch, bad("AREA's bot cannot see this channel")
	case err != nil:
		return "", ch, err
	case ch.GuildID == "" || (ch.Type != typeText && ch.Type != typeAnnouncement):
		return "", ch, bad("this is not a text channel of a server")
	}
	r, err := c.open(ctx, ch.GuildID, "", botID, userID)
	if err != nil {
		return "", ch, err
	}
	if r == nil {
		return "", ch, bad("you and AREA's bot must both be members of this server")
	}
	now := c.now()
	if !canWrite(r.guildView, ch, botID, *r.bot, now) {
		return "", ch, bad("AREA's bot cannot write in this channel")
	}
	if !canWrite(r.guildView, ch, userID, *r.user, now) {
		return "", ch, bad("you cannot write in this channel")
	}
	return userID, ch, nil
}

// Perform posts "<@owner> message". The mention is the only one allowed to
// notify anyone: whatever the message says, an @everyone, a role or another user
// stays plain text.
func (c *Connector) Perform(ctx context.Context, call connectors.Call) (map[string]string, error) {
	text := strings.TrimSpace(call.Params["message"])
	if text == "" {
		return nil, &connectors.ParamError{Param: "message", Message: "the message is empty"}
	}
	userID, ch, err := c.check(ctx, call.Owner, call.Params["channel"])
	if err != nil {
		return nil, err
	}
	m := message{
		Content:         content(userID, text),
		AllowedMentions: allowedMentions{Users: []string{userID}},
	}
	if call.Key != "" {
		// Discord drops a second message with the same nonce for a few minutes.
		sum := sha256.Sum256([]byte(call.Key))
		m.Nonce, m.EnforceNonce = hex.EncodeToString(sum[:])[:25], true
	}
	if err := c.Client.post(ctx, ch.ID, m); err != nil {
		return nil, fmt.Errorf("posting to Discord: %w", err)
	}
	return nil, nil
}

// content is the mention, a space and the text, cut to Discord's limit. Discord
// counts UTF-16 code units at worst, so that is what is counted here.
func content(userID, text string) string {
	head := "<@" + userID + "> "
	room := MaxContent - units(head)
	if units(text) <= room {
		return head + text
	}
	var b strings.Builder
	used := units("…")
	for _, r := range text {
		if used+units(string(r)) > room {
			break
		}
		b.WriteRune(r)
		used += units(string(r))
	}
	return head + b.String() + "…"
}

func units(s string) int { return len(utf16.Encode([]rune(s))) }
