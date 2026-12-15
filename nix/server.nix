{
  buildGoModule,
  postgresql_18,
  version,
}:
buildGoModule (finalAttrs: {
  pname = "area-server";
  inherit version;

  src = ../server;

  vendorHash = "sha256-CE6hx1CUWb55Dypr9dLC5tIcJfgA+BkdvYxtmj2rROA=";

  ldflags = [ "-X main.version=${finalAttrs.version}" ];

  # Not postgresqlTestHook: nixpkgs marks it broken on Darwin, where the edge
  # check already runs PostgreSQL in the sandbox the same way.
  nativeCheckInputs = [ postgresql_18 ];

  preCheck = ''
    export PGDATA=$NIX_BUILD_TOP/pg PGHOST=$NIX_BUILD_TOP/pg
    initdb --username postgres --auth trust --no-locale --encoding UTF8 --no-instructions > /dev/null
    printf "listen_addresses = '''\nunix_socket_directories = '%s'\n" "$PGHOST" >> "$PGDATA/postgresql.conf"
    pg_ctl start --log "$NIX_BUILD_TOP/postgres.log" --wait --silent
    stopPostgres() { pg_ctl stop --mode fast --wait --silent || true; }
    failureHooks+=(stopPostgres)
    createdb --username postgres area_test
    export AREA_TEST_DATABASE_URL="postgres:///area_test?host=$PGHOST&user=postgres"
  '';

  postCheck = ''
    stopPostgres
  '';

  postInstall = ''
    mv $out/bin/server $out/bin/area-server
    mv $out/bin/hooks $out/bin/area-hooks
  '';

  meta = {
    description = "The AREA server: its GraphQL API and GraphiQL, and the hook runner";
    mainProgram = "area-server";
  };
})
