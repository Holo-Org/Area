{ pkgs ? import <nixpkgs> { } }:

# The data-access comparison: an ephemeral PostgreSQL 18 started by the harness,
# Go, and the code generators sqlc and ent. goose is here for manual runs only:
# the harness applies the migrations through goose's Go library.
pkgs.mkShell {
  packages = [
    pkgs.go
    pkgs.postgresql_18
    pkgs.sqlc
    pkgs.goose
  ];
}
