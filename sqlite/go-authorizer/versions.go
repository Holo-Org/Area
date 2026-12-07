package main

import (
	"context"
	"database/sql"
	"runtime/debug"

	sqlite3 "github.com/mattn/go-sqlite3"
)

func nil2ctx() context.Context { return context.Background() }

func moduleVersion(path string) string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "?"
	}
	for _, d := range bi.Deps {
		if d.Path == path {
			return d.Version
		}
	}
	return "?"
}

func sqlite3Version() string {
	v, _, _ := sqlite3.Version()
	return moduleVersion("github.com/mattn/go-sqlite3") + ", bundled SQLite " + v
}

func modernc() string {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return "?"
	}
	defer db.Close()
	var v string
	_ = db.QueryRow("SELECT sqlite_version()").Scan(&v)
	return moduleVersion("modernc.org/sqlite") + ", bundled SQLite " + v
}
