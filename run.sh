#!/usr/bin/env bash
# PROTOTYPE, wipe me. usage: ./run.sh [stack ...]   (default: all four)
# Builds each stack, starts each configuration, runs probe.sh against it and
# writes evidence/<stack>-<config>.txt, plus evidence/<stack>-versions.txt.
# Ports: ts 4100, go 4102, python 4103, java 4104.
if [ -z "${AREA_NIX:-}" ]; then
  AREA_NIX=1 exec nix shell nixpkgs#go nixpkgs#nodejs_22 nixpkgs#jdk21 nixpkgs#maven \
    nixpkgs#python3 nixpkgs#curl nixpkgs#gnused -c "$0" "$@"
fi
set -u
HERE=$(cd "$(dirname "$0")" && pwd)
WORK=${WORK:-$HERE/.work}; EV=$HERE/evidence
MVN_OPTS=(-q -B); [ -n "${MVN_REPO:-}" ] && MVN_OPTS+=("-Dmaven.repo.local=$MVN_REPO")
mkdir -p "$WORK" "$EV"
export NO_COLOR=1

run_config() { # stack config port workdir command...
  local stack=$1 config=$2 port=$3 dir=$4; shift 4
  local log=$WORK/$stack-$config.log out=$EV/$stack-$config.txt
  echo "== $stack / $config"
  : > "$log"
  { echo "# $stack / $config"; echo "# date: $(date -u +%FT%TZ)"; echo "# cwd: ${dir#$HERE/}"; echo "# command: $*"; echo "# NODE_ENV: ${NODE_ENV:-(unset)}"; echo; } > "$out"
  (cd "$dir" && exec "$@") > "$log" 2>&1 &
  local pid=$!
  for _ in $(seq 90); do
    curl -s -m 2 -X POST "http://127.0.0.1:$port/graphql" -H 'content-type: application/json' \
      -d '{"query":"{ __typename }"}' > /dev/null && break
    sleep 1
  done
  sleep 1  # let start-up logging settle, so it is not attributed to the first case
  "$HERE/probe.sh" "$port" "$log" "$out"
  kill "$pid" 2> /dev/null; wait "$pid" 2> /dev/null
}

versions() { # stack, then commands
  local stack=$1; shift; { for c in "$@"; do echo "\$ $c"; bash -c "$c" 2>&1; done; } > "$EV/$stack-versions.txt"
}

go_stack() {
  local d=$HERE/go-gqlgen
  versions go-gqlgen "go version" "cd $d && go list -m github.com/99designs/gqlgen github.com/vektah/gqlparser/v2"
  (cd "$d" && go build -o "$WORK/go-default" ./cmd/default && go build -o "$WORK/go-masked" ./cmd/masked) || return
  run_config go-gqlgen default 4102 "$d" "$WORK/go-default"
  run_config go-gqlgen masked 4102 "$d" "$WORK/go-masked"
}

ts_stack() {
  local d=$HERE/ts-fastify-yoga-pothos
  (cd "$d" && npm ci --no-audit --no-fund --loglevel=error) || return
  versions ts-fastify-yoga-pothos "node --version" "npm --version" \
    "cd $d && npm ls --all 2>&1 | grep -E ' (graphql-yoga|@envelop/core|@graphql-tools/utils|@pothos/core|graphql|fastify|tsx|typescript)@'"
  run_config ts-fastify-yoga-pothos default 4100 "$d" node --import tsx default.ts
  NODE_ENV=development run_config ts-fastify-yoga-pothos default-dev 4100 "$d" node --import tsx default.ts
  NODE_ENV=development run_config ts-fastify-yoga-pothos masked 4100 "$d" node --import tsx masked.ts
}

java_stack() {
  local d=$HERE/java-spring-graphql
  (cd "$d" && mvn "${MVN_OPTS[@]}" package) || return
  versions java-spring-graphql "java -version" "mvn -version | head -1" \
    "cd $d && mvn ${MVN_OPTS[*]} dependency:tree -Dincludes=org.springframework.graphql,com.graphql-java,org.springframework.boot:spring-boot -DoutputFile=/dev/stdout"
  run_config java-spring-graphql default 4104 "$d" java -jar target/error-masking-0.0.1.jar
  run_config java-spring-graphql masked 4104 "$d" java -jar target/error-masking-0.0.1.jar --spring.profiles.active=masked
}

python_stack() {
  local d=$HERE/python-strawberry-fastapi v=$WORK/venv-py
  [ -x "$v/bin/pip" ] || python3 -m venv "$v"
  "$v/bin/pip" install -q --disable-pip-version-check -r "$d/requirements.txt" || return
  versions python-strawberry-fastapi "python3 --version" "$v/bin/pip freeze | grep -iE '^(strawberry-graphql|fastapi|starlette|uvicorn|graphql-core)=='"
  for c in default masked masked_naive; do
    run_config python-strawberry-fastapi "${c//_/-}" 4103 "$d" "$v/bin/uvicorn" "app_$c:app" --port 4103
  done
}

diffs() { # the configuration, as a diff against the default (Java: the whole file)
  cd "$HERE"
  diff -u go-gqlgen/cmd/default/main.go go-gqlgen/cmd/masked/main.go > "$EV/config-go-gqlgen.diff"
  diff -u ts-fastify-yoga-pothos/default.ts ts-fastify-yoga-pothos/masked.ts > "$EV/config-ts-fastify-yoga-pothos.diff"
  diff -u python-strawberry-fastapi/app_default.py python-strawberry-fastapi/app_masked.py > "$EV/config-python-strawberry-fastapi.diff"
  cp java-spring-graphql/src/main/java/area/Masking.java "$EV/config-java-spring-graphql.java"
}

stacks=("$@"); [ ${#stacks[@]} -eq 0 ] && stacks=(go ts java python)
for s in "${stacks[@]}"; do "${s}_stack"; done
diffs
