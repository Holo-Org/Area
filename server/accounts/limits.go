package accounts

import (
	"math"
	"sync"
	"time"
)

// Limits are the values of the decisions on confirmation (#27), password
// hashing and sign-in (#74) and sessions (#39, #46). Every one is configuration.
type Limits struct {
	CodeTTL         time.Duration // how long a confirmation code is valid
	CodeAttempts    int           // guesses per code
	ResendAfter     time.Duration // minimum time between two codes for an account
	SendsPerAddress int           // mails per address per SendsWindow
	SendsWindow     time.Duration
	SignUpsPerIP    int // sign-ups per IP per SignUpsWindow
	SignUpsWindow   time.Duration
	UnconfirmedTTL  time.Duration // an unconfirmed account is deleted after this
	FreeFailures    int           // failures per account before any wait
	MaxWait         time.Duration // longest wait after repeated failures
	IPBurst         int           // failures an IP may make at once
	IPRefillPerMin  int           // failures an IP regains per minute
	HashSlots       int           // hashes at once in the process
	HashWait        time.Duration // how long a sign-in waits for a slot
	WebIdle, WebMax time.Duration
	AppIdle, AppMax time.Duration
}

func DefaultLimits() Limits {
	return Limits{
		CodeTTL:         15 * time.Minute,
		CodeAttempts:    5,
		ResendAfter:     60 * time.Second,
		SendsPerAddress: 5,
		SendsWindow:     time.Hour,
		SignUpsPerIP:    20,
		SignUpsWindow:   time.Hour,
		UnconfirmedTTL:  7 * 24 * time.Hour,
		FreeFailures:    4,
		MaxWait:         15 * time.Minute,
		IPBurst:         30,
		IPRefillPerMin:  2,
		HashSlots:       2,
		HashWait:        time.Second,
		WebIdle:         30 * time.Minute,
		WebMax:          2 * time.Hour,
		AppIdle:         30 * 24 * time.Hour,
		AppMax:          90 * 24 * time.Hour,
	}
}

// maxTracked bounds each in-memory table. When it is full, entries that no
// longer constrain anyone are dropped first.
const maxTracked = 50_000

// throttle slows guessing of passwords: per account, a wait that doubles after
// each failure past the free ones, answered without hashing; per IP, a bucket of
// failures that refills slowly. It is in memory, so a restart forgets it and
// several server processes would each keep their own.
type throttle struct {
	mu       sync.Mutex
	l        Limits
	now      func() time.Time
	accounts map[string]*failures
	ips      map[string]*bucket
}

type failures struct {
	count int
	last  time.Time
}

type bucket struct {
	tokens float64
	at     time.Time
}

func newThrottle(l Limits, now func() time.Time) *throttle {
	return &throttle{l: l, now: now, accounts: map[string]*failures{}, ips: map[string]*bucket{}}
}

func (t *throttle) wait(count int) time.Duration {
	over := count - t.l.FreeFailures // 1 for the first failure past the free ones
	if over < 1 {
		return 0
	}
	secs := math.Pow(2, float64(over-1))
	if d := time.Duration(secs * float64(time.Second)); d < t.l.MaxWait && secs < 1<<20 {
		return d
	}
	return t.l.MaxWait
}

func (t *throttle) refill(b *bucket, now time.Time) {
	perSec := float64(t.l.IPRefillPerMin) / 60
	b.tokens = math.Min(float64(t.l.IPBurst), b.tokens+now.Sub(b.at).Seconds()*perSec)
	b.at = now
}

// allow says whether an attempt on key from ip may be checked now, and if not,
// how long to wait.
func (t *throttle) allow(key, ip string) (time.Duration, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	var retry time.Duration
	if f := t.accounts[key]; f != nil {
		if until := f.last.Add(t.wait(f.count)); now.Before(until) {
			retry = until.Sub(now)
		}
	}
	if b := t.ips[ip]; b != nil {
		t.refill(b, now)
		if b.tokens < 1 {
			perSec := float64(t.l.IPRefillPerMin) / 60
			if d := time.Duration((1 - b.tokens) / perSec * float64(time.Second)); d > retry {
				retry = d
			}
		}
	}
	return retry, retry == 0
}

// failure records a wrong password. A success on key forgets it.
func (t *throttle) failure(key, ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := t.now()
	t.prune(now)
	f := t.accounts[key]
	if f == nil {
		f = &failures{}
		t.accounts[key] = f
	}
	f.count++
	f.last = now
	b := t.ips[ip]
	if b == nil {
		b = &bucket{tokens: float64(t.l.IPBurst), at: now}
		t.ips[ip] = b
	}
	t.refill(b, now)
	b.tokens--
}

func (t *throttle) success(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.accounts, key)
}

func (t *throttle) prune(now time.Time) {
	if len(t.accounts) >= maxTracked {
		for k, f := range t.accounts {
			if now.Sub(f.last) > t.l.MaxWait {
				delete(t.accounts, k)
			}
		}
		// Still full: what remains is all recent. Keep the table bounded anyway.
		for k := range t.accounts {
			if len(t.accounts) < maxTracked {
				break
			}
			delete(t.accounts, k)
		}
	}
	if len(t.ips) >= maxTracked {
		for k, b := range t.ips {
			t.refill(b, now)
			if b.tokens >= float64(t.l.IPBurst) {
				delete(t.ips, k)
			}
		}
		for k := range t.ips {
			if len(t.ips) < maxTracked {
				break
			}
			delete(t.ips, k)
		}
	}
}

// window allows at most max events per key in a sliding window.
type window struct {
	mu   sync.Mutex
	max  int
	per  time.Duration
	now  func() time.Time
	hits map[string][]time.Time
}

func newWindow(max int, per time.Duration, now func() time.Time) *window {
	return &window{max: max, per: per, now: now, hits: map[string][]time.Time{}}
}

// take records an event on key and returns true, or returns false with the time
// until the oldest one leaves the window.
func (w *window) take(key string) (time.Duration, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := w.now()
	cut := now.Add(-w.per)
	hits := w.hits[key][:0]
	for _, h := range w.hits[key] {
		if h.After(cut) {
			hits = append(hits, h)
		}
	}
	if len(hits) >= w.max {
		w.hits[key] = hits
		return hits[0].Add(w.per).Sub(now), false
	}
	if len(w.hits) >= maxTracked {
		for k, hs := range w.hits {
			if len(hs) == 0 || !hs[len(hs)-1].After(cut) {
				delete(w.hits, k)
			}
		}
		for k := range w.hits {
			if len(w.hits) < maxTracked {
				break
			}
			delete(w.hits, k)
		}
	}
	w.hits[key] = append(hits, now)
	return 0, true
}
