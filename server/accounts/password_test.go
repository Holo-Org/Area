package accounts

import (
	"context"
	"strings"
	"testing"
	"time"
)

func newTestHasher(t *testing.T) *hasher {
	t.Helper()
	h, err := newHasher(2, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHashUsesTheDecidedParameters(t *testing.T) {
	h := newTestHasher(t)
	phc, err := h.Hash(context.Background(), "correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(phc, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("unexpected encoding %q", phc)
	}
	ok, rehash, err := h.Verify(context.Background(), phc, "correct horse battery staple")
	if err != nil || !ok || rehash {
		t.Fatalf("ok=%v rehash=%v err=%v", ok, rehash, err)
	}
	ok, _, err = h.Verify(context.Background(), phc, "correct horse battery stapl")
	if err != nil || ok {
		t.Fatalf("a wrong password matched: ok=%v err=%v", ok, err)
	}
}

func TestTwoHashesOfOnePasswordDiffer(t *testing.T) {
	h := newTestHasher(t)
	a, _ := h.Hash(context.Background(), "correct horse battery staple")
	b, _ := h.Hash(context.Background(), "correct horse battery staple")
	if a == b {
		t.Fatal("the salt is not random")
	}
}

func TestVerifyAsksForARehashWhenParametersDiffer(t *testing.T) {
	h := newTestHasher(t)
	// A hash made with a lower cost, as an older version of the server would.
	phc := OldHash("correct horse battery staple")
	ok, rehash, err := h.Verify(context.Background(), phc, "correct horse battery staple")
	if err != nil || !ok || !rehash {
		t.Fatalf("ok=%v rehash=%v err=%v", ok, rehash, err)
	}
}

func TestVerifyOfAnUnknownAccountNeverMatches(t *testing.T) {
	h := newTestHasher(t)
	ok, rehash, err := h.Verify(context.Background(), "", "anything at all, really")
	if err != nil || ok || rehash {
		t.Fatalf("ok=%v rehash=%v err=%v", ok, rehash, err)
	}
}

func TestVerifyRejectsAMalformedStoredHash(t *testing.T) {
	h := newTestHasher(t)
	for _, bad := range []string{
		"plaintext",
		"$argon2i$v=19$m=19456,t=2,p=1$c2FsdHNhbHRzYWx0$dGFndGFndGFndGFndGFndGFn",
		"$argon2id$v=19$m=999999999,t=2,p=1$c2FsdHNhbHRzYWx0$dGFndGFndGFndGFndGFndGFn",
		"$argon2id$v=19$m=19456,t=2,p=1$$",
	} {
		if _, _, err := h.Verify(context.Background(), bad, "x"); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

func TestHashingCapacityIsBounded(t *testing.T) {
	h, err := newHasher(2, 50*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	r1, _ := h.acquire(context.Background())
	r2, _ := h.acquire(context.Background())
	if _, err := h.Hash(context.Background(), "correct horse battery staple"); err != ErrBusy {
		t.Fatalf("got %v, want ErrBusy", err)
	}
	r1()
	if _, err := h.Hash(context.Background(), "correct horse battery staple"); err != nil {
		t.Fatalf("a freed slot was not usable: %v", err)
	}
	r2()
}
