package graph

import (
	"context"
	"time"

	"area/server/db/store"
	"area/server/runs"

	"github.com/vikstrous/dataloadgen"
)

type loadersKey struct{}

type loaders struct {
	nodes       *dataloadgen.Loader[int64, []store.Node]
	lastChecked *dataloadgen.Loader[int64, time.Time]
	lastRun     *dataloadgen.Loader[int64, runs.Run]
}

// WithLoaders returns ctx with the dataloaders of one request, which batch the
// related records its resolvers ask for.
func (r *Resolver) WithLoaders(ctx context.Context) context.Context {
	return context.WithValue(ctx, loadersKey{}, &loaders{
		nodes: dataloadgen.NewMappedLoader(func(ctx context.Context, ids []int64) (map[int64][]store.Node, error) {
			return r.WorkflowStore.Nodes(ctx, ids)
		}),
		lastChecked: dataloadgen.NewMappedLoader(func(ctx context.Context, ids []int64) (map[int64]time.Time, error) {
			return r.WorkflowStore.LastChecked(ctx, ids)
		}),
		lastRun: dataloadgen.NewMappedLoader(func(ctx context.Context, ids []int64) (map[int64]runs.Run, error) {
			return r.History.Last(ctx, ids)
		}),
	})
}

func loadersFrom(ctx context.Context) *loaders {
	return ctx.Value(loadersKey{}).(*loaders)
}
