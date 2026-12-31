// Package todoist is the connector for Todoist: the REAction "Create a task".
//
// Until delegated tokens exist (T57) it creates tasks in the account of one
// personal token read from configuration, whoever owns the workflow. That is
// acceptable for a team that runs its own instance, and it is replaced by each
// Owner's own grant in T57.
package todoist

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"area/server/catalogue"
	"area/server/connectors"
)

// CreateTaskID is the identifier of the REAction in the catalogue.
const CreateTaskID = "todoist.create_task"

// DefaultBaseURL is Todoist's REST API.
const DefaultBaseURL = "https://api.todoist.com/api/v1"

// Connector is the REAction "Create a task".
type Connector struct {
	// BaseURL is DefaultBaseURL, except in tests.
	BaseURL string
	HTTP    *http.Client
	token   string
}

var _ connectors.REAction = (*Connector)(nil)

// New returns a connector that creates tasks with token. An empty token leaves it
// unconfigured: Perform then fails with ErrNotConfigured.
func New(token string) *Connector {
	return &Connector{BaseURL: DefaultBaseURL, HTTP: &http.Client{Timeout: 20 * time.Second}, token: token}
}

// ErrNotConfigured means the server has no Todoist token.
var ErrNotConfigured = errors.New("this server is not configured for Todoist")

// Check refuses a link that is not a web address. Nothing else depends on the
// Owner: Todoist has no destination to choose.
func (c *Connector) Check(ctx context.Context, owner int64, params map[string]string) error {
	return check(ctx, owner, params)
}

// check is Check without a connector, which the catalogue runs at save.
func check(_ context.Context, _ int64, params map[string]string) error {
	if strings.Contains(params["link"], "{{") {
		return nil // a key path: the value is not known until a run
	}
	if _, err := link(params["link"]); err != nil {
		return err
	}
	return nil
}

// link returns the web address to attach, or "" when there is none.
func link(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", &connectors.ParamError{Param: "link", Message: "the link must be a web address starting with http:// or https://"}
	}
	return u.String(), nil
}

// markdownTitle is the task's text. Todoist renders markdown in a task, so a link
// makes the title itself clickable. Brackets and backslashes in a title that came
// from elsewhere are escaped, so that it cannot end the link early.
func markdownTitle(title, href string) string {
	if href == "" {
		return title
	}
	title = strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`).Replace(title)
	href = strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29").Replace(href)
	return "[" + title + "](" + href + ")"
}

// Perform creates the task. Todoist answers a second request with the same
// X-Request-Id by returning the first task, so a retry does not make a second.
func (c *Connector) Perform(ctx context.Context, call connectors.Call) (map[string]string, error) {
	if c.token == "" {
		return nil, ErrNotConfigured
	}
	title := strings.TrimSpace(call.Params["title"])
	if title == "" {
		return nil, &connectors.ParamError{Param: "title", Message: "the title is empty"}
	}
	href, err := link(call.Params["link"])
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(map[string]string{"content": markdownTitle(title, href)})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+"/tasks", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	if call.Key != "" {
		sum := sha256.Sum256([]byte(call.Key))
		req.Header.Set("X-Request-Id", hex.EncodeToString(sum[:16]))
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("todoist: creating a task: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode >= 300 {
		msg := strings.TrimSpace(string(body))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return nil, fmt.Errorf("todoist: creating a task answered %s: %s", res.Status, msg)
	}
	return nil, nil
}

// Service is what the catalogue says about Todoist.
func Service() catalogue.Service {
	return catalogue.Service{
		ID:          "todoist",
		Name:        catalogue.Verbatim("Todoist"),
		Description: catalogue.Localized{English: "Task lists.", French: "Listes de tâches."},
		Provider:    "todoist",
		REActions: []catalogue.REAction{{
			ID:   CreateTaskID,
			Name: catalogue.Localized{English: "Create a task", French: "Créer une tâche"},
			Description: catalogue.Localized{
				English: "Adds a task to your inbox, with a link if you give one.",
				French:  "Ajoute une tâche à votre boîte de réception, avec un lien si vous en donnez un.",
			},
			Check: check,
			Params: []catalogue.Param{
				{ID: "title", Label: catalogue.Localized{English: "Title", French: "Titre"}, Kind: catalogue.Text, Required: true, KeyPaths: true},
				{ID: "link", Label: catalogue.Localized{English: "Link", French: "Lien"}, Kind: catalogue.URL, KeyPaths: true},
			},
		}},
	}
}
