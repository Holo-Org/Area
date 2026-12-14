# What `nix run` starts: the server behind the edge, under process-compose.
{
  lib,
  callPackage,
  writeText,
  writeShellApplication,
  bash,
  nginx,
  process-compose,
  server,
  web,
}:
let
  host = "127.0.0.1";
  edgePort = 8080;
  apiPort = 8081;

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

  config = writeText "process-compose.yaml" (
    builtins.toJSON {
      version = "0.5";
      shell = {
        shell_command = lib.getExe bash;
        shell_argument = "-c";
      };
      processes = {
        server = {
          command = lib.getExe server;
          environment = [
            "AREA_ADDR=${host}:${toString apiPort}"
            "AREA_TRUSTED_PROXIES=1"
          ];
          readiness_probe = probe apiPort "/graphql";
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
    process-compose up --no-server --disable-dotenv --ordered-shutdown \
      --config ${config} "$@"
  '';
  meta.description = "Start the AREA server behind the edge that serves the web client";
}
