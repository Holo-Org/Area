package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/jackc/pgx/v5"
)

// cluster is a throwaway PostgreSQL: loopback only, trust authentication,
// removed when the harness ends.
type cluster struct {
	dir  string
	port int
	n    int
}

func newCluster() (*cluster, error) {
	dir, err := os.MkdirTemp("", "data-access-pg-")
	if err != nil {
		return nil, err
	}
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	c := &cluster{dir: dir, port: port}
	if out, err := exec.Command("initdb", "-D", dir, "-A", "trust", "-U", "proto").CombinedOutput(); err != nil {
		return nil, fmt.Errorf("initdb: %v\n%s", err, out)
	}
	return c, c.start()
}

func (c *cluster) start() error {
	opts := fmt.Sprintf("-c listen_addresses=127.0.0.1 -c port=%d -c unix_socket_directories= -c max_connections=200", c.port)
	out, err := exec.Command("pg_ctl", "-D", c.dir, "-w", "-l", filepath.Join(c.dir, "log.txt"), "-o", opts, "start").CombinedOutput()
	if err != nil {
		return fmt.Errorf("pg_ctl start: %v\n%s", err, out)
	}
	return nil
}

func (c *cluster) stop(mode string) error {
	out, err := exec.Command("pg_ctl", "-D", c.dir, "-m", mode, "-w", "stop").CombinedOutput()
	if err != nil {
		return fmt.Errorf("pg_ctl stop -m %s: %v\n%s", mode, err, out)
	}
	return nil
}

func (c *cluster) destroy() {
	_ = c.stop("immediate")
	_ = os.RemoveAll(c.dir)
}

func (c *cluster) dsn(db string) string {
	return fmt.Sprintf("host=127.0.0.1 port=%d user=proto dbname=%s sslmode=disable", c.port, db)
}

func (c *cluster) newDB(ctx context.Context) (string, error) {
	c.n++
	name := fmt.Sprintf("proto_%d", c.n)
	conn, err := pgx.Connect(ctx, c.dsn("postgres"))
	if err != nil {
		return "", err
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		return "", err
	}
	return c.dsn(name), nil
}

func (c *cluster) version(ctx context.Context) (string, error) {
	conn, err := pgx.Connect(ctx, c.dsn("postgres"))
	if err != nil {
		return "", err
	}
	defer conn.Close(ctx)
	var v string
	err = conn.QueryRow(ctx, "SHOW server_version").Scan(&v)
	return v, err
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}
