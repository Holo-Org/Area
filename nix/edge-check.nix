# The server behind the edge answers on one origin: the client with its CSP, the
# API with none of CORS, and the CSP reports reach the server's log. The server
# runs against a PostgreSQL of its own, started inside the check, as it refuses to
# start without one.
{
  lib,
  callPackage,
  runCommand,
  curl,
  gnugrep,
  jq,
  nginx,
  area-db,
  server,
  web,
}:
let
  edgePort = 18480;
  apiPort = 18481;
  edge = callPackage ./edge.nix {
    inherit web;
    listen = "127.0.0.1:${toString edgePort}";
    api = "127.0.0.1:${toString apiPort}";
  };
in
runCommand "area-edge-check"
  {
    nativeBuildInputs = [
      curl
      gnugrep
      jq
    ];
    __darwinAllowLocalNetworking = true;
  }
  ''
    set -euo pipefail
    edge=http://127.0.0.1:${toString edgePort}
    fail() { echo "FAIL: $*" >&2; cat server.log nginx.log >&2; exit 1; }
    headers() { curl -sS -D - -o /dev/null "$@"; }

    # `area-db` looks for the migrations in a workspace, which is a directory
    # with a flake.nix above it; the cluster is kept in the build directory.
    mkdir -p workspace/server/db
    touch workspace/flake.nix
    cp -r ${../server/db/migrations} workspace/server/db/migrations
    export AREA_DB_DIR=$PWD/pg
    trap 'kill $(jobs -p) 2>/dev/null || true; ${lib.getExe area-db} stop >/dev/null 2>&1 || true' EXIT
    (cd workspace && ${lib.getExe area-db} start) > db.log 2>&1 || { cat db.log >&2; exit 1; }
    export $(${lib.getExe area-db} env)
    export AREA_DATABASE_URL=postgres://

    AREA_MODE=development AREA_ADDR=127.0.0.1:${toString apiPort} ${lib.getExe server} 2> server.log &
    mkdir edge
    ${lib.getExe nginx} -e stderr -p "$PWD/edge/" -c ${edge} > nginx.log 2>&1 &
    for _ in $(seq 1 50); do
      curl -fsS -o /dev/null -X POST -H 'Content-Type: application/json' \
        -d '{"query":"{ version }"}' "$edge/graphql" 2>/dev/null && break
      sleep 0.2
    done

    page=$(headers "$edge/")
    echo "$page" | grep -qi '^HTTP/1.1 200' || fail "/ is not 200"
    csp=$(echo "$page" | grep -i '^content-security-policy-report-only:') || fail "no report-only CSP on /"
    for want in "default-src 'none'" "script-src 'self'" "style-src 'self'" "report-uri /csp-reports"; do
      echo "$csp" | grep -qF "$want" || fail "the CSP lacks $want: $csp"
    done
    echo "$csp" | grep -qE "unsafe-(inline|eval)" && fail "the CSP allows unsafe-inline or unsafe-eval: $csp"
    echo "$page" | grep -qi '^content-security-policy:' && fail "the client's CSP is enforced already"

    cmp <(curl -fsS "$edge/workflows/42") ${web}/index.html || fail "a client route is not index.html"
    asset=$(cd ${web}/assets && ls index-*.js | head -n1)
    headers "$edge/assets/$asset" | grep -qi '^cache-control: .*immutable' || fail "an asset is not immutable"
    [ "$(curl -sS -o /dev/null -w '%{http_code}' "$edge/assets/missing.js")" = 404 ] || fail "a missing asset is not 404"

    answer=$(curl -fsS -D api.headers -X POST -H 'Origin: https://evil.example' \
      -H 'Content-Type: application/json' -d '{"query":"{ version }"}' "$edge/graphql")
    echo "$answer" | jq -e '.data.version' > /dev/null || fail "/graphql did not answer: $answer"
    headers -X OPTIONS -H 'Origin: https://evil.example' -H 'Access-Control-Request-Method: POST' \
      "$edge/graphql" >> api.headers
    headers -H 'Origin: https://evil.example' "$edge/" >> api.headers
    grep -qi '^access-control-' api.headers && fail "a CORS header: $(grep -i '^access-control-' api.headers)"

    for route in ${lib.escapeShellArgs edge.routes}; do
      reply=$(curl -sS -D - "$edge$route")
      echo "$reply" | grep -qi '^content-security-policy-report-only:' && fail "$route is the client's, not the server's"
      echo "$reply" | grep -qF '<div id="app">' && fail "$route answered index.html"
    done

    graphiql=$(headers "$edge/graphql")
    echo "$graphiql" | grep -i '^content-security-policy:' | grep -qF cdn.jsdelivr.net \
      || fail "GraphiQL lost its own CSP"
    echo "$graphiql" | grep -qi '^content-security-policy-report-only:' && fail "GraphiQL got the client's CSP"

    [ "$(curl -sS -o /dev/null -w '%{http_code}' -X POST -H 'Content-Type: application/csp-report' \
      -d '{"csp-report":{"document-uri":"http://x/","blocked-uri":"inline","violated-directive":"script-src-elem"}}' \
      "$edge/csp-reports")" = 204 ] || fail "the report was refused"
    for _ in $(seq 1 20); do grep -q 'csp violation' server.log && break; sleep 0.1; done
    grep -q 'csp violation' server.log || fail "the report was not logged"

    touch $out
  ''
