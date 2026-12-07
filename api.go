package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// runAPI serves the one typical request: read a workflow row and write a small
// row, in one transaction. It is the only part of the program that listens.
func runAPI(ctx context.Context, pool *pgxpool.Pool, addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /run", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.URL.Query().Get("workflow"))
		if err != nil {
			http.Error(w, "bad workflow", http.StatusBadRequest)
			return
		}
		tx, err := pool.Begin(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(r.Context())

		var name string
		var def []byte
		if err := tx.QueryRow(r.Context(),
			`SELECT name, definition FROM workflows WHERE id = $1`, id).Scan(&name, &def); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		var exec int64
		if err := tx.QueryRow(r.Context(),
			`INSERT INTO executions (workflow_id, note) VALUES ($1, $2) RETURNING id`,
			id, "api request").Scan(&exec); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"execution": exec, "workflow": name, "bytes": len(def)})
	})

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "api listening on %s\n", ln.Addr())
	srv := &http.Server{Handler: mux}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(sctx)
	}()
	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
