package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"sort"
	"sync"
	"time"
)

type sample struct {
	sched time.Duration // from the start of the run to the intended send time
	lat   time.Duration // intended send time to the end of the response (open loop)
	svc   time.Duration // actual send to the end of the response
	ok    bool
}

// loadCmd is an open-loop generator: request i is due at start + i/rate whatever
// happened to the previous ones, and its latency counts from that due time, so a
// stalled server cannot hide the requests it made wait.
func loadCmd(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("load", flag.ExitOnError)
	url := fs.String("url", "http://127.0.0.1:47311", "API base URL")
	rate := fs.Float64("rate", 50, "requests per second")
	dur := fs.Duration("duration", 30*time.Second, "measured duration")
	warm := fs.Duration("warmup", 3*time.Second, "requests sent first and not measured")
	label := fs.String("label", "", "label printed in the result line")
	timeline := fs.Bool("timeline", false, "print ok and failed requests per second")
	nwf := fs.Int("workflows", 100, "number of seeded workflows")
	fs.Parse(args)

	client := &http.Client{
		Timeout:   3 * time.Second,
		Transport: &http.Transport{MaxIdleConnsPerHost: 256, MaxIdleConns: 256},
	}
	interval := time.Duration(float64(time.Second) / *rate)
	total := int((*warm + *dur) / interval)
	start := time.Now()
	fmt.Printf("LOADSTART label=%s epoch_ms=%d\n", *label, start.UnixMilli())
	var mu sync.Mutex
	var samples []sample
	var lastErr string
	var wg sync.WaitGroup
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < total && ctx.Err() == nil; i++ {
		due := time.Duration(i) * interval
		// Sleep to just before the due time, then spin: macOS timers wake a
		// sleeping thread about a millisecond late, which would be counted as latency.
		if d := due - time.Since(start) - 500*time.Microsecond; d > 0 {
			time.Sleep(d)
		}
		for time.Since(start) < due {
		}
		wf := 1 + rng.Intn(*nwf)
		wg.Add(1)
		go func(due time.Duration, wf int) {
			defer wg.Done()
			sent := time.Now()
			resp, err := client.Post(fmt.Sprintf("%s/run?workflow=%d", *url, wf), "application/json", nil)
			ok := err == nil
			if err == nil {
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
				ok = resp.StatusCode == 200
			}
			end := time.Now()
			mu.Lock()
			if !ok { // keep the last failure: it says why a restart did not recover
				lastErr = fmt.Sprint(err)
				if err == nil {
					lastErr = resp.Status
				}
			}
			samples = append(samples, sample{due, end.Sub(start) - due, end.Sub(sent), ok})
			mu.Unlock()
		}(due, wf)
	}
	wg.Wait()
	if lastErr != "" {
		fmt.Printf("LASTERROR label=%s %s\n", *label, lastErr)
	}

	if *timeline {
		secs := int((*warm + *dur) / time.Second)
		ok := make([]int, secs+1)
		bad := make([]int, secs+1)
		for _, s := range samples {
			i := int(s.sched / time.Second)
			if i > secs {
				continue
			}
			if s.ok {
				ok[i]++
			} else {
				bad[i]++
			}
		}
		for i := 0; i < secs; i++ {
			fmt.Printf("TIMELINE label=%s t=%d ok=%d failed=%d\n", *label, i, ok[i], bad[i])
		}
	}

	var lat, svc []time.Duration
	failed := 0
	for _, s := range samples {
		if s.sched < *warm {
			continue
		}
		if !s.ok {
			failed++
			continue
		}
		lat = append(lat, s.lat)
		svc = append(svc, s.svc)
	}
	if len(lat) == 0 {
		return fmt.Errorf("no successful request (%d failed)", failed)
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	sort.Slice(svc, func(i, j int) bool { return svc[i] < svc[j] })
	pct := func(d []time.Duration, p float64) float64 {
		i := int(p*float64(len(d))+0.9999999) - 1 // nearest rank
		if i < 0 {
			i = 0
		}
		return float64(d[i].Microseconds()) / 1000
	}
	// lat counts from the due time (open loop); svc from the moment the request
	// was actually sent, so it leaves out the generator's own scheduling delay.
	fmt.Printf("RESULT label=%s n=%d failed=%d p50_ms=%.2f p95_ms=%.2f p99_ms=%.2f max_ms=%.2f svc_p50_ms=%.2f svc_p95_ms=%.2f svc_p99_ms=%.2f svc_max_ms=%.2f\n",
		*label, len(lat), failed, pct(lat, .50), pct(lat, .95), pct(lat, .99), pct(lat, 1),
		pct(svc, .50), pct(svc, .95), pct(svc, .99), pct(svc, 1))
	return nil
}
