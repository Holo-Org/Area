package main

// PROTOTYPE, throwaway. The race and crash controls of the Python PostgreSQL
// rerun, ported to the Go store, with a synthetic source instead of GitHub.

import (
	"context"
	"log"
	"math/rand/v2"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// Race presents each of n occurrences to Ingest from 8 goroutines at once.
func Race(ctx context.Context, e *Env, n int) {
	const hook, ways = "race", 8
	t0 := time.Now()
	started := 0
	for i := 0; i < n; i++ {
		var wg sync.WaitGroup
		var mu sync.Mutex
		gate := make(chan struct{})
		for w := 0; w < ways; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-gate
				ok, err := e.Store.Ingest(ctx, hook, strconv.Itoa(i), "race", strconv.Itoa(i))
				if err != nil {
					log.Fatal(err)
				}
				if ok {
					mu.Lock()
					started++
					mu.Unlock()
				}
			}()
		}
		close(gate)
		wg.Wait()
	}
	execs, _ := e.Store.Executions(ctx, hook)
	once, twice := 0, 0
	for _, c := range execs {
		if c == 1 {
			once++
		} else {
			twice++
		}
	}
	e.printf("## 5. Race: one occurrence presented by 8 connections at once\n\n")
	e.printf("%d occurrences, %d calls to `Ingest` in %s: %d started exactly one execution, %d more than one, %d none.\n\n",
		n, n*ways, time.Since(t0).Round(100*time.Millisecond), once, twice, n-len(execs))
}

// CrashChild ingests occurrences 1..n one per transaction, from its cursor on.
func CrashChild(ctx context.Context, e *Env, n int) {
	from := 0
	if c, ok, _ := e.Store.Cursor(ctx, "crash"); ok {
		from, _ = strconv.Atoi(c)
	}
	for i := from + 1; i <= n; i++ {
		if _, err := e.Store.Ingest(ctx, "crash", strconv.Itoa(i), "crash", strconv.Itoa(i)); err != nil {
			log.Fatal(err)
		}
	}
}

// Crash kills the child with SIGKILL at a random moment, checks that the cursor
// and the occurrences agree, then lets a new child finish.
func Crash(ctx context.Context, e *Env, runs, n int) {
	e.printf("## 6. Crash: the hook killed by SIGKILL while it ingests\n\n")
	e.printf("| Run | Killed midway | Recorded at the kill | Cursor | Consistent | After resuming: exactly once | Missed | Twice |\n| ---: | --- | ---: | ---: | --- | ---: | ---: | ---: |\n")
	for r := 1; r <= runs; r++ {
		e.Store.pool.Exec(ctx, `DELETE FROM occurrences WHERE hook_id = 'crash'; DELETE FROM executions WHERE hook_id = 'crash'; DELETE FROM hook_state WHERE hook_id = 'crash'`)
		child := func() *exec.Cmd {
			c := exec.Command(os.Args[0], "crash-child", strconv.Itoa(n))
			c.Env, c.Stderr = os.Environ(), os.Stderr
			if err := c.Start(); err != nil {
				log.Fatal(err)
			}
			return c
		}
		c := child()
		time.Sleep(time.Duration(500+rand.IntN(2500)) * time.Millisecond)
		c.Process.Signal(syscall.SIGKILL)
		err := c.Wait()
		midway := err != nil
		var recorded, cursor int
		e.Store.pool.QueryRow(ctx, `SELECT count(*) FROM occurrences WHERE hook_id = 'crash'`).Scan(&recorded)
		if cur, ok, _ := e.Store.Cursor(ctx, "crash"); ok {
			cursor, _ = strconv.Atoi(cur)
		}
		c = child()
		c.Wait()
		execs, _ := e.Store.Executions(ctx, "crash")
		once, twice := 0, 0
		for _, k := range execs {
			if k == 1 {
				once++
			} else {
				twice++
			}
		}
		e.printf("| %d | %v | %d | %d | %v | %d/%d | %d | %d |\n", r, midway, recorded, cursor, recorded == cursor, once, n, n-len(execs), twice)
	}
	e.printf("\n")
}
