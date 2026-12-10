package main

// Regenerates graph/ from schema.graphql. Run it after every change to the
// schema; a test fails when generated code and schema disagree.
//
//go:generate go run github.com/99designs/gqlgen generate
