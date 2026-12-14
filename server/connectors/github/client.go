// Package github is the connector for GitHub. For now it holds the Action
// "Review requested on a pull request", which the hook runner polls.
//
// Until delegated tokens exist (T57) the connector uses one personal token read
// from configuration outside the repository. It is sent only to GitHub, and no
// error or log line this package produces contains it. Use a fine-grained token that
// can only read the repositories the demo needs, and list those in
// AREA_GITHUB_REPOSITORIES: the token serves every account, so a workflow may only
// watch a repository on that list.
package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"area/server/hooks"
)

const (
	// DefaultBaseURL is GitHub's REST API.
	DefaultBaseURL = "https://api.github.com"

	apiVersion   = "2022-11-28"
	maxBody      = 8 << 20
	perPage      = 100
	minPerPage   = 5
	defaultRetry = time.Minute
)

// errTooLarge is a page that does not fit in maxBody. The caller can ask for
// smaller pages: it is not a failure of GitHub.
var errTooLarge = errors.New("github: a page of events is larger than the connector reads")

// Client is the part of GitHub's REST API the connector reads. The zero value is
// not usable: build one with NewClient.
type Client struct {
	// BaseURL is DefaultBaseURL, except in tests.
	BaseURL string
	HTTP    *http.Client
	// Now is time.Now, except in tests.
	Now func() time.Time

	token string
}

// NewClient returns a client that authenticates with token.
func NewClient(token string) *Client {
	return &Client{
		BaseURL: DefaultBaseURL,
		HTTP:    &http.Client{Timeout: 20 * time.Second},
		Now:     time.Now,
		token:   token,
	}
}

// The environment variables that switch the connector on. Both are read outside the
// repository: the token is a secret, and the list says what it may be used for.
const (
	TokenVariable        = "AREA_GITHUB_TOKEN"
	RepositoriesVariable = "AREA_GITHUB_REPOSITORIES"
)

// Configured reports whether the connector has what it needs: a token, and the
// repositories it may read with it.
func Configured(getenv func(string) string) bool {
	return getenv(TokenVariable) != "" && strings.TrimSpace(getenv(RepositoriesVariable)) != ""
}

// ParseRepositories reads a comma-separated list of "owner/name".
func ParseRepositories(list string) ([]string, error) {
	var repos []string
	for _, item := range strings.Split(list, ",") {
		if item = strings.TrimSpace(item); item == "" {
			continue
		}
		if err := CheckRepository(item); err != nil {
			return nil, err
		}
		repos = append(repos, item)
	}
	return repos, nil
}

// repo is "owner/name": one path segment each, as GitHub allows them.
var repoName = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)

// CheckRepository refuses anything that is not "owner/name", so that what the
// owner typed can never choose another path of the API.
func CheckRepository(s string) error {
	if !repoName.MatchString(s) {
		return fmt.Errorf("the repository %q is not of the form owner/name", s)
	}
	for _, part := range strings.Split(s, "/") {
		if part == "." || part == ".." {
			return fmt.Errorf("the repository %q is not of the form owner/name", s)
		}
	}
	return nil
}

// event is the part of an item of GET /repos/{owner}/{repo}/issues/events that
// the Action reads. A null the API sends is a nil pointer here.
type event struct {
	ID        int64     `json:"id"`
	Event     string    `json:"event"`
	CreatedAt time.Time `json:"created_at"`
	Reviewer  *struct {
		Login string `json:"login"`
	} `json:"requested_reviewer"`
	Issue struct {
		Title       string `json:"title"`
		HTMLURL     string `json:"html_url"`
		PullRequest *struct {
			HTMLURL string `json:"html_url"`
		} `json:"pull_request"`
	} `json:"issue"`
}

// page is one answer of the issue events, newest event first.
type page struct {
	// NotModified is true when the ETag sent still matches, which GitHub answers
	// without counting against the quota.
	NotModified bool
	ETag        string
	Events      []event
	// PollInterval is what X-Poll-Interval asked for, or zero.
	PollInterval time.Duration
}

func (c *Client) events(ctx context.Context, repo string, n, size int, etag string) (page, error) {
	if err := CheckRepository(repo); err != nil {
		return page{}, err
	}
	owner, name, _ := strings.Cut(repo, "/")
	u := fmt.Sprintf("%s/repos/%s/%s/issues/events?per_page=%d&page=%d",
		strings.TrimRight(c.BaseURL, "/"), url.PathEscape(owner), url.PathEscape(name), size, n)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return page{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", apiVersion)
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		// The token travels in a header, never in the URL the error quotes.
		return page{}, fmt.Errorf("github: reading the events of %s: %w", repo, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody+1))
	if err != nil {
		return page{}, fmt.Errorf("github: reading the events of %s: %w", repo, err)
	}
	if len(body) > maxBody {
		return page{}, errTooLarge
	}

	p := page{ETag: res.Header.Get("ETag"), PollInterval: seconds(res.Header.Get("X-Poll-Interval"))}
	switch {
	case res.StatusCode == http.StatusNotModified:
		p.NotModified = true
		return p, nil
	case res.StatusCode == http.StatusOK:
		if err := json.Unmarshal(body, &p.Events); err != nil {
			return page{}, fmt.Errorf("github: the events of %s are not JSON: %w", repo, err)
		}
		return p, nil
	}
	return page{}, c.failure(res, repo)
}

// failure turns an error status into what the runner understands: a RetryLater
// when GitHub asks to wait, a plain error otherwise.
func (c *Client) failure(res *http.Response, repo string) error {
	err := fmt.Errorf("github: the events of %s answered %s", repo, res.Status)
	switch res.StatusCode {
	case http.StatusUnauthorized:
		return errors.New("github: the token was refused (401): it is wrong, expired or revoked")
	case http.StatusNotFound:
		return fmt.Errorf("github: %s was not found, or the token cannot read it (404)", repo)
	case http.StatusTooManyRequests, http.StatusForbidden:
		// 429 is always a limit. 403 is one only when GitHub says so: a plain 403
		// is a permission, and waiting will not fix it.
		if wait := seconds(res.Header.Get("Retry-After")); wait > 0 {
			return &hooks.RetryLater{After: wait, Err: err}
		}
		if res.Header.Get("X-RateLimit-Remaining") == "0" {
			if at, e := strconv.ParseInt(res.Header.Get("X-RateLimit-Reset"), 10, 64); e == nil {
				if wait := time.Unix(at, 0).Sub(c.Now()); wait > 0 {
					return &hooks.RetryLater{After: wait, Err: err}
				}
			}
			return &hooks.RetryLater{After: defaultRetry, Err: err}
		}
		if res.StatusCode == http.StatusTooManyRequests {
			return &hooks.RetryLater{After: defaultRetry, Err: err}
		}
	}
	return err
}

// seconds reads a header that holds a whole number of seconds.
func seconds(v string) time.Duration {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n <= 0 {
		return 0
	}
	return time.Duration(n) * time.Second
}
