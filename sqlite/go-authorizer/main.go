// PROTOTYPE, wipe me. Does each Go SQLite driver let the application install
// an authorizer that denies DDL, and can the same process remove it again?
//
// Usage: go run . WORKDIR
package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	sqlite3 "github.com/mattn/go-sqlite3"
	"modernc.org/sqlite"
)

// The action codes of https://www.sqlite.org/c3ref/c_alter_table.html that a
// DML-only application needs. Everything else is denied.
var allow = map[int]bool{
	21: true, // SQLITE_SELECT
	20: true, // SQLITE_READ
	18: true, // SQLITE_INSERT
	23: true, // SQLITE_UPDATE
	9:  true, // SQLITE_DELETE
	22: true, // SQLITE_TRANSACTION
	32: true, // SQLITE_SAVEPOINT
	31: true, // SQLITE_FUNCTION
	33: true, // SQLITE_RECURSIVE
}

func decide(op int) int {
	if allow[op] {
		return 0 // SQLITE_OK
	}
	return 1 // SQLITE_DENY
}

func init() {
	// mattn/go-sqlite3: a ConnectHook gets the *SQLiteConn of every new connection.
	sql.Register("mattn_authz", &sqlite3.SQLiteDriver{
		ConnectHook: func(c *sqlite3.SQLiteConn) error {
			c.RegisterAuthorizer(func(op int, a1, a2, a3 string) int { return decide(op) })
			return nil
		},
	})

	// modernc.org/sqlite: the same, through a caller-constructed Driver.
	d := &sqlite.Driver{}
	d.RegisterConnectionHook(func(c sqlite.ExecQuerierContext, dsn string) error {
		r, ok := c.(sqlite.AuthorizerRegisterer)
		if !ok {
			return fmt.Errorf("driver does not support an authorizer")
		}
		return r.RegisterAuthorizer(func(action sqlite.AuthorizerActionCode, a1, a2, db, trig string) sqlite.AuthorizerReturnCode {
			return sqlite.AuthorizerReturnCode(decide(int(action)))
		})
	})
	sql.Register("modernc_authz", d)
}

func try(db *sql.DB, q string) {
	if _, err := db.Exec(q); err != nil {
		fmt.Printf("  REFUSED  %s\n           %v\n", q, err)
		return
	}
	fmt.Printf("  ALLOWED  %s\n", q)
}

func seed(path, driver string) {
	_ = os.Remove(path)
	db, err := sql.Open(driver, path)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	for _, q := range []string{
		"CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT UNIQUE)",
		"CREATE TABLE workflows (id INTEGER PRIMARY KEY, name TEXT)",
	} {
		if _, err := db.Exec(q); err != nil {
			panic(err)
		}
	}
}

func run(name, authzDriver, plainDriver, path string, removeAuthorizer func(*sql.Conn) error) {
	fmt.Printf("\n==== %s\n", name)
	seed(path, plainDriver)

	db, err := sql.Open(authzDriver, path)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	fmt.Println("  -- with the authorizer")
	try(db, "INSERT INTO users (email) VALUES ('a@example.org')")
	try(db, "UPDATE users SET email = 'b@example.org'")
	try(db, "DELETE FROM users")
	try(db, "CREATE TABLE evil (id INTEGER)")
	try(db, "ALTER TABLE users ADD COLUMN evil INTEGER")
	try(db, "CREATE INDEX evil_idx ON users (email)")
	try(db, "DROP TABLE workflows")

	fmt.Println("  -- the same process, a connection without the authorizer")
	plain, err := sql.Open(plainDriver, path)
	if err != nil {
		panic(err)
	}
	try(plain, "DROP TABLE workflows")
	plain.Close()

	fmt.Println("  -- the same process removes the authorizer from the authorized connection")
	db.Close()
	seed(path, plainDriver)
	db, err = sql.Open(authzDriver, path)
	if err != nil {
		panic(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	conn, err := db.Conn(nil2ctx())
	if err != nil {
		panic(err)
	}
	if _, err := conn.ExecContext(nil2ctx(), "DROP TABLE workflows"); err != nil {
		fmt.Printf("  REFUSED  DROP TABLE workflows (authorizer installed)\n           %v\n", err)
	}
	if err := removeAuthorizer(conn); err != nil {
		fmt.Printf("  removing the authorizer failed: %v\n", err)
	}
	if _, err := conn.ExecContext(nil2ctx(), "DROP TABLE workflows"); err != nil {
		fmt.Printf("  REFUSED  DROP TABLE workflows\n           %v\n", err)
	} else {
		fmt.Println("  ALLOWED  DROP TABLE workflows")
	}
	conn.Close()
}

func main() {
	dir := os.Args[1]
	_ = os.MkdirAll(dir, 0o755)

	fmt.Println("mattn/go-sqlite3  ", sqlite3Version())
	fmt.Println("modernc.org/sqlite", modernc())

	run("github.com/mattn/go-sqlite3: SQLiteConn.RegisterAuthorizer", "mattn_authz", "sqlite3",
		filepath.Join(dir, "mattn.db"),
		func(c *sql.Conn) error {
			return c.Raw(func(dc any) error {
				dc.(*sqlite3.SQLiteConn).RegisterAuthorizer(nil)
				return nil
			})
		})

	run("modernc.org/sqlite: AuthorizerRegisterer.RegisterAuthorizer", "modernc_authz", "sqlite",
		filepath.Join(dir, "modernc.db"),
		func(c *sql.Conn) error {
			return c.Raw(func(dc any) error {
				return dc.(sqlite.AuthorizerRegisterer).RegisterAuthorizer(nil)
			})
		})

	fmt.Println("\n==== modernc.org/sqlite: DSN parameter _defensive=1")
	path := filepath.Join(dir, "modernc-defensive.db")
	seed(path, "sqlite")
	db, err := sql.Open("sqlite", path+"?_defensive=1")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	try(db, "PRAGMA writable_schema=ON")
	try(db, "DELETE FROM sqlite_schema WHERE name = 'workflows'")
	try(db, "CREATE TABLE evil (id INTEGER)")
	try(db, "DROP TABLE workflows")
}
