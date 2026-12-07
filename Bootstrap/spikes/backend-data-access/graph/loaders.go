package graph

import (
	"context"
	"net/http"
	"time"

	"github.com/vikstrous/dataloadgen"

	"area/dataaccess/sqlcstore/db"
)

type ctxKey string

const (
	loadersKey ctxKey = "loaders"
	ownerKey   ctxKey = "owner"
)

// Loaders batch the lookups the resolvers of one request make, so that a page
// of workflows costs one query for all their nodes.
type Loaders struct {
	Nodes *dataloadgen.Loader[int64, []*db.Node]
}

func NewLoaders(q *db.Queries) *Loaders {
	return &Loaders{Nodes: dataloadgen.NewLoader(nodesOfWorkflows(q), dataloadgen.WithWait(time.Millisecond))}
}

// nodesOfWorkflows answers in the order of workflowIDs, as dataloadgen
// matches results to keys by position; a workflow with no node gets an empty
// list, not a missing entry.
func nodesOfWorkflows(q *db.Queries) func(ctx context.Context, workflowIDs []int64) ([][]*db.Node, []error) {
	return func(ctx context.Context, workflowIDs []int64) ([][]*db.Node, []error) {
		rows, err := q.NodesOfWorkflows(ctx, workflowIDs)
		if err != nil {
			errs := make([]error, len(workflowIDs))
			for i := range errs {
				errs[i] = err
			}
			return nil, errs
		}
		byWorkflow := make(map[int64][]*db.Node, len(workflowIDs))
		for i := range rows {
			byWorkflow[rows[i].WorkflowID] = append(byWorkflow[rows[i].WorkflowID], &rows[i])
		}
		nodes := make([][]*db.Node, len(workflowIDs))
		for i, id := range workflowIDs {
			nodes[i] = byWorkflow[id]
			if nodes[i] == nil {
				nodes[i] = []*db.Node{}
			}
		}
		return nodes, nil
	}
}

// Middleware gives every request its own loaders, so that nothing is cached
// across requests, nor across owners.
func Middleware(q *db.Queries, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), loadersKey, NewLoaders(q))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func LoadersFrom(ctx context.Context) *Loaders {
	return ctx.Value(loadersKey).(*Loaders)
}

// WithOwner stands in for the session: the owner never comes from the query.
func WithOwner(ctx context.Context, owner int64) context.Context {
	return context.WithValue(ctx, ownerKey, owner)
}

func OwnerFrom(ctx context.Context) int64 {
	return ctx.Value(ownerKey).(int64)
}

func pointers[T any](rows []T) []*T {
	out := make([]*T, len(rows))
	for i := range rows {
		out[i] = &rows[i]
	}
	return out
}
