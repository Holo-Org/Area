package store_test

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"area/server/db/store"
)

var _ store.DBTX = (*pgxpool.Pool)(nil)
