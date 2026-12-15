# What `nix run` starts, under process-compose: the workspace's PostgreSQL, a
# Mailpit that catches the confirmation codes, the server, the hook runner beside
# it, and the edge in front of the server. Run it from inside the repository, as
# `area-db` finds the migrations and names the cluster after it.
{
  lib,
  callPackage,
  writeText,
  writeShellApplication,
  writeShellScript,
  bash,
  gnugrep,
  mailpit,
  nginx,
  postgresql_18,
  process-compose,
  area-db,
  server,
  web,
}:
let
  host = "127.0.0.1";
  edgePort = 8080;
  apiPort = 8081;
  smtpPort = 1025;
  mailPort = 8025;

  edge = callPackage ./edge.nix {
    inherit web;
    listen = "${host}:${toString edgePort}";
    api = "${host}:${toString apiPort}";
  };

  probe = port: path: {
    http_get = {
      inherit host port path;
      scheme = "http";
    };
    period_seconds = 1;
  };

  # The server connects as area_app over the Unix socket, with the libpq
  # variables `area-db env` prints. The URL only has to be set: it names nothing,
  # so every part comes from those variables.
  databaseEnv = ''
    export $(${lib.getExe area-db} env)
    export AREA_DATABASE_URL=postgres://
  '';

  startServer = writeShellScript "area-start-server" ''
    set -eu
    ${databaseEnv}
    exec ${lib.getExe server}
  '';

  startHooks = writeShellScript "area-start-hooks" ''
    set -eu
    ${databaseEnv}
    exec ${server}/bin/area-hooks
  '';

  # PostgreSQL answers while `area-db` is still migrating in the background, and
  # is then restarted in the foreground. So the database is ready once every
  # migration of this source tree is applied, and only after two answers in a row.
  migrations = builtins.length (
    builtins.filter (lib.hasSuffix ".sql") (
      builtins.attrNames (builtins.readDir ../server/db/migrations)
    )
  );

  databaseReady = writeShellScript "area-database-ready" ''
    set -eu
    ${databaseEnv}
    ${postgresql_18}/bin/psql --no-psqlrc --username area_owner --tuples-only --no-align \
      --command "SELECT count(*) >= ${toString migrations} FROM goose_db_version WHERE is_applied AND version_id > 0" \
      | ${gnugrep}/bin/grep -qx t
  '';

  config = writeText "process-compose.yaml" (
    builtins.toJSON {
      version = "0.5";
      shell = {
        shell_command = lib.getExe bash;
        shell_argument = "-c";
      };
      processes = {
        # Applies the migrations, then keeps PostgreSQL in the foreground.
        database = {
          command = lib.getExe area-db;
          readiness_probe = {
            exec.command = "${databaseReady}";
            period_seconds = 1;
            success_threshold = 2;
            failure_threshold = 120;
          };
        };
        # Catches every mail the server sends, so that a confirmation code is read
        # in the browser with no mail account.
        mailpit = {
          command = "${lib.getExe mailpit} --smtp ${host}:${toString smtpPort} --listen ${host}:${toString mailPort}";
          readiness_probe = probe mailPort "/readyz";
        };
        server = {
          command = "${startServer}";
          environment = [
            "AREA_ADDR=${host}:${toString apiPort}"
            "AREA_TRUSTED_PROXIES=1"
            # Sends its mail to localhost:1025, and shows the detail of an error.
            "AREA_MODE=development"
          ];
          depends_on = {
            database.condition = "process_healthy";
            mailpit.condition = "process_healthy";
          };
          readiness_probe = probe apiPort "/graphql";
        };
        # Polls the trigger of every enabled workflow. It reads AREA_GITHUB_TOKEN
        # and AREA_GITHUB_REPOSITORIES from the shell `nix run` starts in, as the
        # server does, and leaves GitHub out without them. It exits when it loses
        # the connection that holds its lock, and is started again.
        hooks = {
          command = "${startHooks}";
          depends_on.database.condition = "process_healthy";
          availability = {
            restart = "on_failure";
            backoff_seconds = 5;
          };
        };
        edge = {
          command = ''${lib.getExe nginx} -e stderr -p "$AREA_EDGE_DIR/" -c ${edge}'';
          depends_on.server.condition = "process_healthy";
        };
      };
    }
  );
in
writeShellApplication {
  name = "area";
  runtimeInputs = [ process-compose ];
  text = ''
    AREA_EDGE_DIR=$(mktemp -d -t area-edge.XXXXXX)
    export AREA_EDGE_DIR
    trap 'rm -rf "$AREA_EDGE_DIR"' EXIT
    echo "AREA: the web client and the API on http://localhost:${toString edgePort}" >&2
    echo "AREA: the confirmation codes on http://localhost:${toString mailPort}" >&2
    process-compose up --no-server --disable-dotenv --ordered-shutdown \
      --config ${config} "$@"
  '';
  meta.description = "Start the AREA server behind the edge that serves the web client";
}
