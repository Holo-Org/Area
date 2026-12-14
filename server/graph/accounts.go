package graph

import (
	"context"
	"strconv"
	"time"

	"area/server/accounts"
	"area/server/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
)

// principal is the signed-in caller, or a coded error for the client.
func (r *Resolver) principal(ctx context.Context) (accounts.Principal, error) {
	p, err := r.Accounts.Authenticate(ctx, accounts.RequestFrom(ctx).Token)
	if err == accounts.ErrUnauthenticated {
		return p, CodedError("UNAUTHENTICATED", "sign in first")
	}
	return p, err
}

// RequireConfirmed is the guard for what an unconfirmed account may not do:
// create or enable a workflow, connect a service. Its error is coded
// EMAIL_UNCONFIRMED.
func (r *Resolver) RequireConfirmed(ctx context.Context) (accounts.Principal, error) {
	p, err := r.principal(ctx)
	if err != nil {
		return p, err
	}
	if accounts.RequireConfirmed(p) != nil {
		return p, CodedError("EMAIL_UNCONFIRMED", "confirm your address first")
	}
	return p, nil
}

// CodedError is an error the client may act on. Its code passes through the
// error presenter, which masks any error without one.
func CodedError(code, message string) error {
	return &gqlerror.Error{Message: message, Extensions: map[string]any{"code": code}}
}

func account(a accounts.Account) *model.Account {
	return &model.Account{ID: strconv.FormatInt(a.ID, 10), Username: a.Username, Email: a.Email, EmailConfirmed: a.EmailConfirmed}
}

func inputField(f string) model.InputField {
	switch f {
	case "username":
		return model.InputFieldUsername
	case "email":
		return model.InputFieldEmail
	}
	return model.InputFieldPassword
}

// seconds rounds up, so that a client that waits that long is not refused again.
func seconds(d time.Duration) int32 {
	return int32((d + time.Second - 1) / time.Second)
}
