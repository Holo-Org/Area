package main

import (
	"log"
	"net/http"

	"area/errormasking/graph"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
)

func main() {
	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}))
	srv.AddTransport(transport.POST{})

	mux := http.NewServeMux()
	mux.Handle("POST /graphql", srv)
	log.Fatal(http.ListenAndServe(":4102", mux))
}
