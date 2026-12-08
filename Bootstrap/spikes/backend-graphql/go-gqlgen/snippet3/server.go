package main

import (
	"fmt"
	"log"
	"net/http"

	"area/snippet3/auth"
	"area/snippet3/graph"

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
	mux.Handle("POST /graphql", auth.Middleware(srv))
	mux.Handle("GET /graphql", playground.Handler("AREA", "/graphql"))
	// Plain HTTP route next to /graphql
	mux.HandleFunc("GET /oauth/{service}/callback", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "OAuth callback for %s (code=%s)", r.PathValue("service"), r.URL.Query().Get("code"))
	})
	log.Fatal(http.ListenAndServe(":4002", mux))
}
