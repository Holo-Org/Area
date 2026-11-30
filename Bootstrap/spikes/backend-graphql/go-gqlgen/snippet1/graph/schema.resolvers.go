package graph

import (
	"area/snippet1/graph/model"
	"context"
)

// Workflows is the resolver for the workflows field.
func (r *queryResolver) Workflows(ctx context.Context) ([]*model.Workflow, error) {
	return []*model.Workflow{{
		ID: "1", Name: "Mail to Discord", Enabled: true,
		Nodes: []*model.Node{{ID: "n1", Kind: model.NodeKindTrigger}},
	}}, nil
}

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type queryResolver struct{ *Resolver }
