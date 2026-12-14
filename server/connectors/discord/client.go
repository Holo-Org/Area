// Package discord is the connector for Discord: the REAction "Post a channel
// message". AREA owns one Discord application whose bot only makes REST calls (no
// Gateway, no public URL), as decided in #38. The message mentions the Owner by
// their Discord user id, which AREA stores as an external identity.
package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL is Discord's REST API.
const DefaultBaseURL = "https://discord.com/api/v10"

const (
	maxBody   = 4 << 20
	userAgent = "DiscordBot (https://github.com/Holo-Org/Area, 0.1)"
)

// Client is the bot's REST client. The token is sent only to Discord, and no
// error this package returns contains it.
type Client struct {
	// BaseURL is DefaultBaseURL, except in tests.
	BaseURL string
	HTTP    *http.Client

	token string
	mu    sync.Mutex
	botID string
}

// NewClient returns a client that authenticates as the bot with token.
func NewClient(botToken string) *Client {
	return &Client{BaseURL: DefaultBaseURL, HTTP: &http.Client{Timeout: 20 * time.Second}, token: botToken}
}

// APIError is an error status of Discord.
type APIError struct {
	Status  int
	Code    int // Discord's own error code, such as 10007 for an unknown member
	Message string
	// RetryAfter is how long Discord asked to wait, on a 429.
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	s := fmt.Sprintf("discord answered %d", e.Status)
	if e.Message != "" {
		s += ": " + e.Message
	}
	if e.RetryAfter > 0 {
		s += fmt.Sprintf(" (retry after %s)", e.RetryAfter)
	}
	return s
}

// notFound is true for a 404 or a 403, which for a channel, a guild or a member
// means that the bot cannot see it.
func notFound(err error) bool {
	var e *APIError
	return errors.As(err, &e) && (e.Status == http.StatusNotFound || e.Status == http.StatusForbidden)
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+c.token)
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("discord: %s %s: %w", method, path, err)
	}
	defer func() { _ = res.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return fmt.Errorf("discord: %s %s: %w", method, path, err)
	}
	if res.StatusCode >= 300 {
		e := &APIError{Status: res.StatusCode}
		var d struct {
			Message    string  `json:"message"`
			Code       int     `json:"code"`
			RetryAfter float64 `json:"retry_after"`
		}
		if json.Unmarshal(b, &d) == nil {
			e.Message, e.Code = d.Message, d.Code
			e.RetryAfter = time.Duration(d.RetryAfter * float64(time.Second))
		}
		if s, err := strconv.ParseFloat(res.Header.Get("Retry-After"), 64); err == nil && e.RetryAfter == 0 {
			e.RetryAfter = time.Duration(s * float64(time.Second))
		}
		return e
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(b, out); err != nil {
		return fmt.Errorf("discord: %s %s: not JSON: %w", method, path, err)
	}
	return nil
}

// The parts of Discord's objects that the connector reads.
type (
	guild struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		OwnerID string `json:"owner_id"`
	}
	role struct {
		ID          string `json:"id"`
		Permissions string `json:"permissions"`
	}
	member struct {
		Roles         []string   `json:"roles"`
		TimedOutUntil *time.Time `json:"communication_disabled_until"`
	}
	overwrite struct {
		ID    string `json:"id"`
		Type  int    `json:"type"` // 0 role, 1 member
		Allow string `json:"allow"`
		Deny  string `json:"deny"`
	}
	channel struct {
		ID         string      `json:"id"`
		GuildID    string      `json:"guild_id"`
		Name       string      `json:"name"`
		Type       int         `json:"type"`
		Position   int         `json:"position"`
		Overwrites []overwrite `json:"permission_overwrites"`
	}
)

// Channel types that take a message from a bot: a text channel and an
// announcement channel. Threads and forums are not offered.
const (
	typeText         = 0
	typeAnnouncement = 5
)

func (c *Client) me(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.botID != "" {
		return c.botID, nil
	}
	var u struct {
		ID string `json:"id"`
	}
	if err := c.do(ctx, http.MethodGet, "/users/@me", nil, &u); err != nil {
		return "", err
	}
	c.botID = u.ID
	return u.ID, nil
}

func (c *Client) guilds(ctx context.Context) (gs []guild, err error) {
	err = c.do(ctx, http.MethodGet, "/users/@me/guilds?limit=200", nil, &gs)
	return
}

func (c *Client) guild(ctx context.Context, id string) (g guild, err error) {
	err = c.do(ctx, http.MethodGet, "/guilds/"+url.PathEscape(id), nil, &g)
	return
}

func (c *Client) roles(ctx context.Context, guildID string) (rs []role, err error) {
	err = c.do(ctx, http.MethodGet, "/guilds/"+url.PathEscape(guildID)+"/roles", nil, &rs)
	return
}

func (c *Client) channels(ctx context.Context, guildID string) (cs []channel, err error) {
	err = c.do(ctx, http.MethodGet, "/guilds/"+url.PathEscape(guildID)+"/channels", nil, &cs)
	return
}

func (c *Client) channel(ctx context.Context, id string) (ch channel, err error) {
	err = c.do(ctx, http.MethodGet, "/channels/"+url.PathEscape(id), nil, &ch)
	return
}

// member returns nil, nil when the user is not in the guild.
func (c *Client) member(ctx context.Context, guildID, userID string) (*member, error) {
	var m member
	err := c.do(ctx, http.MethodGet, "/guilds/"+url.PathEscape(guildID)+"/members/"+url.PathEscape(userID), nil, &m)
	if notFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

type message struct {
	Content         string          `json:"content"`
	AllowedMentions allowedMentions `json:"allowed_mentions"`
	Nonce           string          `json:"nonce,omitempty"`
	EnforceNonce    bool            `json:"enforce_nonce,omitempty"`
}

// allowedMentions names every mention that may notify someone. `parse` is left
// out, so nothing else is looked for in the text: not @everyone, not a role, not
// a user the text happens to name.
type allowedMentions struct {
	Users []string `json:"users"`
}

func (c *Client) post(ctx context.Context, channelID string, m message) error {
	return c.do(ctx, http.MethodPost, "/channels/"+url.PathEscape(channelID)+"/messages", m, nil)
}
