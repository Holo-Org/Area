package main

// PROTOTYPE, throwaway. The hook runner and the interface each Action implements.

import (
	"context"
	"time"
)

// An Occurrence is one happening of an Action, keyed the way the Action defines.
type Occurrence struct {
	Key    string
	At     time.Time
	Detail string
}

// A Step is an occurrence and the cursor to persist once it is ingested.
type Step struct {
	Occurrence Occurrence
	Cursor     string
}

// Action is what each connector implements for one kind of happening. The
// cursor is opaque to the runner: only the Action reads or writes it.
type Action interface {
	// Start returns the cursor of a hook created now, which sees only what
	// happens from now on.
	Start(ctx context.Context) (string, error)
	// Poll returns the occurrences after cursor, oldest first, and the cursor
	// to persist once they are all ingested.
	Poll(ctx context.Context, cursor string) ([]Step, string, error)
}

type PollResult struct {
	Read, Started int
}

// PollOnce is one turn of a hook: read the cursor, poll, ingest each occurrence
// with its cursor in one transaction, then persist the final cursor.
func PollOnce(ctx context.Context, s *Store, hook string, a Action) (PollResult, error) {
	var r PollResult
	cur, ok, err := s.Cursor(ctx, hook)
	if err != nil {
		return r, err
	}
	if !ok {
		if cur, err = a.Start(ctx); err != nil {
			return r, err
		}
		// Written at once: a restart before the first occurrence would otherwise
		// compute "now" again and skip what happened in between.
		if err := s.SetCursor(ctx, hook, cur); err != nil {
			return r, err
		}
	}
	steps, final, err := a.Poll(ctx, cur)
	if err != nil {
		return r, err
	}
	for _, st := range steps {
		started, err := s.Ingest(ctx, hook, st.Occurrence.Key, st.Occurrence.Detail, st.Cursor)
		if err != nil {
			return r, err
		}
		r.Read++
		if started {
			r.Started++
		}
	}
	if final != cur {
		err = s.SetCursor(ctx, hook, final)
	}
	return r, err
}
