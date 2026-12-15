package graph

import (
	"github.com/99designs/gqlgen/graphql/errcode"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

const (
	CodeUnauthenticated  = "UNAUTHENTICATED"
	CodeEmailUnconfirmed = "EMAIL_UNCONFIRMED"
	CodeNotFound         = "NOT_FOUND"
	CodeBadInput         = "BAD_USER_INPUT"
)

// Refuse is an error the client may act on. Its code passes through the error
// presenter, which masks any error without one.
func Refuse(code, message string) *gqlerror.Error {
	err := gqlerror.Errorf("%s", message)
	errcode.Set(err, code)
	return err
}
