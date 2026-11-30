package main

import (
	"log"
	"net/http"

	"area/snippet2/graph"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
)

func main() {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}))
	srv.AddTransport(transport.POST{})
	srv.Use(extension.Introspection{})

	mux := http.NewServeMux()
	mux.Handle("POST /graphql", srv)
	mux.Handle("GET /graphql", playground.Handler("AREA", "/graphql")) // GraphiQL
	log.Fatal(http.ListenAndServe(":4002", mux))
}
