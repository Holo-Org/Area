package accounts

import (
	"testing"
	"time"
)

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time          { return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

func TestAccountWaitDoublesPastTheFreeFailures(t *testing.T) {
	clock := &fakeClock{t: time.Unix(1_700_000_000, 0)}
	th := newThrottle(DefaultLimits(), clock.Now)

	// 4 free failures: never made to wait.
	for i := 0; i < 4; i++ {
		if _, ok := th.allow("alice", "1.1.1.1"); !ok {
			t.Fatalf("attempt %d was throttled", i+1)
		}
		th.failure("alice", "1.1.1.1")
	}
	// Then min(2^(c-5) s, 15 min): 1 s after the 5th failure, 2 s after the 6th...
	want := []time.Duration{1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 900, 900}
	for i, w := range want {
		if _, ok := th.allow("alice", "1.1.1.1"); !ok {
			t.Fatalf("attempt %d was throttled before it was due", i+5)
		}
		th.failure("alice", "1.1.1.1")
		retry, ok := th.allow("alice", "1.1.1.1")
		if ok || retry != w*time.Second {
			t.Fatalf("after failure %d: ok=%v retry=%v, want %v", i+5, ok, retry, w*time.Second)
		}
		clock.Advance(w * time.Second)
		th.ips["1.1.1.1"].tokens = 30 // this test is about the account, not the IP
	}
}

func TestSuccessForgetsTheFailures(t *testing.T) {
	clock := &fakeClock{t: time.Unix(1_700_000_000, 0)}
	th := newThrottle(DefaultLimits(), clock.Now)
	for i := 0; i < 6; i++ {
		th.failure("alice", "1.1.1.1")
	}
	th.success("alice")
	if _, ok := th.allow("alice", "2.2.2.2"); !ok {
		t.Fatal("still throttled after a success")
	}
}

func TestIPBucketDrainsAndRefills(t *testing.T) {
	clock := &fakeClock{t: time.Unix(1_700_000_000, 0)}
	th := newThrottle(DefaultLimits(), clock.Now)
	// 30 failures against 30 different accounts, so no account is throttled.
	for i := 0; i < 30; i++ {
		if _, ok := th.allow(string(rune('a'+i)), "9.9.9.9"); !ok {
			t.Fatalf("failure %d: throttled too early", i+1)
		}
		th.failure(string(rune('a'+i)), "9.9.9.9")
	}
	retry, ok := th.allow("zzz", "9.9.9.9")
	if ok {
		t.Fatal("the 31st attempt was allowed")
	}
	if retry != 30*time.Second { // 2 per minute: one every 30 s
		t.Fatalf("retry=%v, want 30s", retry)
	}
	if _, ok := th.allow("zzz", "8.8.8.8"); !ok {
		t.Fatal("another IP was throttled")
	}
	clock.Advance(30 * time.Second)
	if _, ok := th.allow("zzz", "9.9.9.9"); !ok {
		t.Fatal("no refill after 30 s")
	}
}

func TestWindow(t *testing.T) {
	clock := &fakeClock{t: time.Unix(1_700_000_000, 0)}
	w := newWindow(3, time.Hour, clock.Now)
	for i := 0; i < 3; i++ {
		if _, ok := w.take("k"); !ok {
			t.Fatalf("event %d refused", i+1)
		}
		clock.Advance(time.Minute)
	}
	retry, ok := w.take("k")
	if ok || retry != 57*time.Minute {
		t.Fatalf("ok=%v retry=%v, want refused for 57m", ok, retry)
	}
	if _, ok := w.take("other"); !ok {
		t.Fatal("keys are not independent")
	}
	clock.Advance(57 * time.Minute)
	if _, ok := w.take("k"); !ok {
		t.Fatal("not allowed again once the oldest left the window")
	}
}
