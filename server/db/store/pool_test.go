package store_test

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"area/server/db/store"
)

// The generated queries run on a pgxpool.Pool, and in a pgx.Tx through WithTx.
var _ store.DBTX = (*pgxpool.Pool)(nil)
