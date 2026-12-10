package api

import (
	"context"
	"fmt"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/errcode"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Error codes of the two bounds, next to gqlgen's own for the cost limit.
const (
	CodeSelectionLimit     = "SELECTION_LIMIT_EXCEEDED"
	CodeIntrospectionLimit = "INTROSPECTION_LIMIT_EXCEEDED"
)

// bounds refuses an operation before its cost is computed when, once its
// fragments are expanded, it selects more than maxSelections fields, or when it
// asks for more than one introspection root field (__schema or __type). Each
// fragment is counted once and the count stops at the limit, so the walk is
// linear in the size of the document whatever the fragments expand to. It must
// be added with Use before the cost limit, since mutators run in the order they
// were added.
type bounds struct {
	maxSelections int
}

func (bounds) ExtensionName() string                   { return "Bounds" }
func (bounds) Validate(graphql.ExecutableSchema) error { return nil }

func (b bounds) MutateOperationContext(_ context.Context, oc *graphql.OperationContext) *gqlerror.Error {
	op := oc.Doc.Operations.ForName(oc.OperationName)
	if op == nil {
		return nil
	}
	fields := counter{doc: oc.Doc, limit: b.maxSelections, memo: map[string]int{}, field: func(*ast.Field) bool { return true }}
	if fields.count(op.SelectionSet, true) > b.maxSelections {
		return refuse(fmt.Sprintf("operation selects more than %d fields once its fragments are expanded", b.maxSelections), CodeSelectionLimit)
	}
	roots := counter{doc: oc.Doc, limit: 1, memo: map[string]int{}, field: func(f *ast.Field) bool {
		return f.Name == "__schema" || f.Name == "__type"
	}}
	if roots.count(op.SelectionSet, false) > 1 {
		return refuse("operation asks for more than one introspection root field", CodeIntrospectionLimit)
	}
	return nil
}

func refuse(msg, code string) *gqlerror.Error {
	err := gqlerror.Errorf("%s", msg)
	errcode.Set(err, code)
	return err
}

type counter struct {
	doc   *ast.QueryDocument
	limit int
	memo  map[string]int
	field func(*ast.Field) bool
}

// count returns the number of matching fields in set, capped at limit+1. With
// deep false it stays at the level of set, following fragments only.
func (c *counter) count(set ast.SelectionSet, deep bool) int {
	n := 0
	add := func(k int) { n = min(n+k, c.limit+1) }
	for _, s := range set {
		switch s := s.(type) {
		case *ast.Field:
			if c.field(s) {
				add(1)
			}
			if deep {
				add(c.count(s.SelectionSet, deep))
			}
		case *ast.InlineFragment:
			add(c.count(s.SelectionSet, deep))
		case *ast.FragmentSpread:
			k, ok := c.memo[s.Name]
			if !ok {
				if def := c.doc.Fragments.ForName(s.Name); def != nil {
					k = c.count(def.SelectionSet, deep)
				}
				c.memo[s.Name] = k
			}
			add(k)
		}
		if n > c.limit {
			return n
		}
	}
	return n
}
