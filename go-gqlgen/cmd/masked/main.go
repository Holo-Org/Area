package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"area/errormasking/graph"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

func main() {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}))
	srv.AddTransport(transport.POST{})
	srv.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
		// gqlgen has already wrapped an ordinary error in a *gqlerror.Error whose Err is
		// the original (graphql.ErrorOnPath); one built for the client has no Err.
		if e, ok := errors.AsType[*gqlerror.Error](err); ok && e.Err == nil {
			return e
		}
		log.Printf("masked error at %v: %v", graphql.GetPath(ctx), err)
		return gqlerror.WrapPath(graphql.GetPath(ctx), errors.New("internal system error"))
	})

	mux := http.NewServeMux()
	mux.Handle("POST /graphql", srv)
	log.Fatal(http.ListenAndServe(":4102", mux))
}
