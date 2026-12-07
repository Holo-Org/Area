package graph

//go:generate go tool gqlgen generate --config gqlgen.yml

import (
	"context"

	"area/dataaccess/sqlcstore/db"
)

// Resolver serves the schema from sqlc's queries. Naive resolves each
// workflow's nodes with its own query, to show the N+1 the loader removes.
type Resolver struct {
	Q     *db.Queries
	Naive bool
}

// Workflows is the resolver for the workflows field.
func (r *queryResolver) Workflows(ctx context.Context, after *int64, first int32) ([]*db.Workflow, error) {
	var from int64
	if after != nil {
		from = *after
	}
	rows, err := r.Q.WorkflowsPage(ctx, db.WorkflowsPageParams{OwnerID: OwnerFrom(ctx), After: from, PageSize: first})
	if err != nil {
		return nil, err
	}
	page := make([]*db.Workflow, len(rows))
	for i := range rows {
		page[i] = &rows[i]
	}
	return page, nil
}

// Nodes is the resolver for the nodes field.
func (r *workflowResolver) Nodes(ctx context.Context, obj *db.Workflow) ([]*db.Node, error) {
	if r.Naive {
		nodes, err := r.Q.NodesOfWorkflows(ctx, []int64{obj.ID})
		if err != nil {
			return nil, err
		}
		return pointers(nodes), nil
	}
	return LoadersFrom(ctx).Nodes.Load(ctx, obj.ID)
}

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

// Workflow returns WorkflowResolver implementation.
func (r *Resolver) Workflow() WorkflowResolver { return &workflowResolver{r} }

type (
	queryResolver    struct{ *Resolver }
	workflowResolver struct{ *Resolver }
)
