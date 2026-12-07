package main

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v5"
)

// sent is one statement as pgx put it on the wire: the SQL text, and the
// values that travelled separately as bind parameters.
type sent struct {
	SQL  string
	Args []any
}

type tracer struct {
	mu   sync.Mutex
	on   bool
	sent []sent
}

func (t *tracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	t.mu.Lock()
	if t.on {
		t.sent = append(t.sent, sent{SQL: data.SQL, Args: data.Args})
	}
	t.mu.Unlock()
	return ctx
}

func (t *tracer) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (t *tracer) record() {
	t.mu.Lock()
	t.on, t.sent = true, nil
	t.mu.Unlock()
}

func (t *tracer) stop() []sent {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.on = false
	return t.sent
}
