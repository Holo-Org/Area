// Package hooks runs the hooks: it polls the service of each enabled workflow's
// trigger and starts exactly one run per occurrence.
//
// A hook keeps one cursor, written in the same transaction as the occurrence it
// moves past and the run that occurrence starts, so a crash, a second writer or a
// duplicate delivery never starts a workflow twice or skips one. The runner never
// reads a cursor: each Source owns its own, as an opaque string. What the runner
// does own is the floor, the first cursor of a hook, which a Source's overlap
// never reads below. No call to a service happens inside a transaction.
package hooks

import (
	"context"
	"errors"
	"time"
)

// Hook is one workflow's trigger, as a Source sees it. Settings are what the
// owner typed for the trigger's parameters.
type Hook struct {
	ID         int64
	WorkflowID int64
	Owner      int64
	Settings   map[string]string
}

// Cursor is where a hook stands. Value is the Source's own cursor, opaque to the
// runner. Floor is the first Value of the hook: the Source never reads anything
// older than it, which would start workflows on what happened before the owner
// created the hook.
type Cursor struct {
	Value string
	Floor string
}

// Occurrence is one happening of the trigger's Action.
type Occurrence struct {
	// Key identifies the happening within its hook, as the Action defines it: the
	// id of a GitHub event, say. The same Key is never started twice.
	Key string
	// Values are the keys the trigger publishes to the nodes after it.
	Values map[string]string
	// Cursor is what to persist once this occurrence is ingested. Leave it empty
	// when the occurrence does not move the cursor.
	Cursor string
	// OverlapOnly is set when a poll reading strictly after the cursor would have
	// missed this occurrence. The runner counts them, so that real use shows
	// whether the overlap is ever needed.
	OverlapOnly bool
}

// Result is what one poll found, oldest occurrence first.
type Result struct {
	Occurrences []Occurrence
	// Cursor is persisted once every occurrence is ingested. Leave it empty to
	// keep the current one.
	Cursor string
	// Wait is the least time the service asks for before the next poll, such as
	// GitHub's X-Poll-Interval. The runner never polls sooner than that.
	Wait time.Duration
}

// Source is what each connector implements for one Action. Its name is the
// service's identifier, a dot and the Action's, as in "github.review_requested".
type Source interface {
	// Start returns the cursor of a hook created now, which sees only what happens
	// from now on. The runner stores it as the hook's cursor and its floor.
	Start(ctx context.Context, h Hook) (string, error)
	// Poll returns the occurrences the service reports after c, with an overlap
	// that never goes below c.Floor.
	Poll(ctx context.Context, h Hook, c Cursor) (Result, error)
}

// RetryLater tells the runner that the service asked it to wait, for example
// after a 429 or a Retry-After. The hook is polled again after that time.
type RetryLater struct {
	After time.Duration
	Err   error
}

func (e *RetryLater) Error() string {
	if e.Err == nil {
		return "the service asked to retry later"
	}
	return "the service asked to retry later: " + e.Err.Error()
}

func (e *RetryLater) Unwrap() error { return e.Err }

// ReadFrom is the time a Source whose cursor is a timestamp reads from: the
// cursor, less the overlap, but never before the floor.
func ReadFrom(cursor, floor time.Time, overlap time.Duration) time.Time {
	from := cursor.Add(-overlap)
	if from.Before(floor) {
		return floor
	}
	return from
}

// ErrAlreadyRunning is returned by Runner.Run when another runner holds the lock.
var ErrAlreadyRunning = errors.New("another hook runner is already running")
