{ pkgs ? import <nixpkgs> { } }:

# Environnement du prototype PostgreSQL : un serveur éphémère et Python avec psycopg 3.
pkgs.mkShell {
  packages = [
    pkgs.postgresql
    (pkgs.python3.withPackages (ps: [ ps.psycopg ]))
  ];
}
