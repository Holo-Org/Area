package graph

import "area/snippet2/graph/model"

// Resolver is the root; dependencies (DB, services) go here.
type Resolver struct{ workflows []*model.Workflow }
