{ pkgs ? import <nixpkgs> { } }:

# PROTOTYPE environment: Go, an ephemeral PostgreSQL 18, and gh for the token.
pkgs.mkShell {
  packages = [
    pkgs.go
    pkgs.postgresql_18
    pkgs.gh
  ];
}
