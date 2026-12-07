package entstore

import (
	"context"
	"io/fs"

	"ariga.io/atlas/sql/sqltool"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/schema"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"area/dataaccess/entstore/ent/migrate"
)

// Diff writes a goose migration taking the schema the migrations in dir
// already describe to the one in ent/schema. devDB must be an empty database:
// Atlas replays the existing migrations on it to learn the current state.
func Diff(ctx context.Context, devDB *pgx.ConnConfig, dir, name string) error {
	gooseDir, err := sqltool.NewGooseDir(dir)
	if err != nil {
		return err
	}
	drv := entsql.OpenDB(dialect.Postgres, stdlib.OpenDB(*devDB))
	defer drv.Close()
	return migrate.NewSchema(drv).NamedDiff(ctx, name,
		schema.WithDir(gooseDir),
		schema.WithMigrationMode(schema.ModeReplay),
		schema.WithDialect(dialect.Postgres),
		schema.WithFormatter(sqltool.GooseFormatter),
	)
}

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
