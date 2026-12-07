#!/usr/bin/env bash
# PROTOTYPE, wipe me. Needs `go` and a C compiler (mattn/go-sqlite3 uses cgo)
# on PATH, and the network the first time (module downloads).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
work=${WORK:-$(mktemp -d)}/go
mkdir -p "$work"

# Keep every Go cache out of the home directory.
export GOMODCACHE=$work/mod GOPATH=$work/path GOCACHE=$work/cache GOTMPDIR=$work/tmp
export GOFLAGS=-modcacherw
mkdir -p "$GOTMPDIR"

go version
(cd "$here/go-authorizer" && go mod download)

# Where each driver exposes (or does not expose) the two mitigations. The
# paths are inside the module cache, at the exact versions of go.mod.
mattn=$GOMODCACHE/github.com/mattn/go-sqlite3@$(cd "$here/go-authorizer" && go list -m -f '{{.Version}}' github.com/mattn/go-sqlite3)
modernc=$GOMODCACHE/modernc.org/sqlite@$(cd "$here/go-authorizer" && go list -m -f '{{.Version}}' modernc.org/sqlite)
strip() { sed "s#$GOMODCACHE/##"; }

echo
echo "==== source: authorizer"
grep -n "^func (c \*SQLiteConn) RegisterAuthorizer\|sqlite3_set_authorizer(c.db" "$mattn/sqlite3.go" | strip
grep -n "^type AuthorizerRegisterer\|^func (c \*conn) RegisterAuthorizer\|Passing nil removes it" "$modernc/authorizer.go" | strip
echo
echo "==== source: SQLITE_DBCONFIG_DEFENSIVE"
echo "-- mattn/go-sqlite3: Go files (tests excluded) that mention sqlite3_db_config, DBCONFIG or DEFENSIVE"
hits=$(grep -il "sqlite3_db_config\|dbconfig\|defensive" "$mattn"/*.go | grep -v "_test.go" || true)
echo "${hits:-(none: the driver has no Go-callable wrapper for sqlite3_db_config)}" | strip
echo "-- modernc.org/sqlite:"
grep -n "^// _defensive:\|SQLITE_DBCONFIG_DEFENSIVE" "$modernc/driver.go" "$modernc/conn.go" | strip

echo
echo "==== run"
cd "$here/go-authorizer"
go run . "$work/db"
