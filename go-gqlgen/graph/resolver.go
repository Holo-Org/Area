package graph

import "area/errormasking/graph/model"

// Resolver is the root; dependencies (DB, services) go here.
type Resolver struct{ workflows map[string]*model.Workflow }
