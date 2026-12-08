package graph

import "area/snippet2/graph/model"

// validate is the domain rule (stub): a workflow needs a trigger node.
// Kept outside schema.resolvers.go: gqlgen rewrites that file on `generate`.
func validate(in model.CreateWorkflowInput) *model.ValidationError {
	for _, n := range in.Nodes {
		if n.Kind == model.NodeKindTrigger {
			return nil
		}
	}
	return &model.ValidationError{Field: "nodes", Message: "A workflow needs a trigger node"}
}
