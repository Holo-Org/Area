package accounts

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// The Argon2id parameters of "How are local account passwords hashed, and how
// is sign-in limited?": OWASP's minimum. A stored hash that differs from them is
// rehashed after the next successful check.
const (
	argonMemory  uint32 = 19456 // KiB
	argonTime    uint32 = 2
	argonThreads uint8  = 1
	saltLen             = 16
	tagLen              = 32

	// currentPepperID is 0 at the MVP: no pepper. The column exists so that one
	// can be added without a migration.
	currentPepperID int16 = 0
)

// ErrBusy means every hashing slot stayed taken for longer than the wait.
var ErrBusy = errors.New("accounts: hashing capacity exhausted")

// hasher computes and checks Argon2id hashes, at most `slots` at once: that
// bounds hashing memory to slots × 19 MiB, however many sign-ins arrive.
type hasher struct {
	slots chan struct{}
	wait  time.Duration
	dummy string // checked against when the account does not exist
}

func newHasher(slots int, wait time.Duration) (*hasher, error) {
	h := &hasher{slots: make(chan struct{}, slots), wait: wait}
	var junk [16]byte
	if _, err := rand.Read(junk[:]); err != nil {
		return nil, err
	}
	dummy, err := encode(string(junk[:]))
	if err != nil {
		return nil, err
	}
	h.dummy = dummy
	return h, nil
}

func (h *hasher) acquire(ctx context.Context) (release func(), err error) {
	timer := time.NewTimer(h.wait)
	defer timer.Stop()
	select {
	case h.slots <- struct{}{}:
		return func() { <-h.slots }, nil
	case <-timer.C:
		return nil, ErrBusy
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Hash returns the PHC string of password.
func (h *hasher) Hash(ctx context.Context, password string) (string, error) {
	release, err := h.acquire(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	return encode(password)
}

// Verify checks password against a PHC string, in constant time. An empty
// encoded string is checked against a dummy hash so that an unknown account
// costs the same as a wrong password. rehash is true when the match used
// parameters other than the current ones.
func (h *hasher) Verify(ctx context.Context, encoded, password string) (ok, rehash bool, err error) {
	known := encoded != ""
	if !known {
		encoded = h.dummy
	}
	release, err := h.acquire(ctx)
	if err != nil {
		return false, false, err
	}
	defer release()
	p, salt, tag, err := decode(encoded)
	if err != nil {
		if known {
			// A stored hash we cannot read is a bug to report, not a wrong password.
			return false, false, err
		}
		return false, false, nil
	}
	got := argon2.IDKey([]byte(password), salt, p.t, p.m, p.p, uint32(len(tag)))
	match := subtle.ConstantTimeCompare(got, tag) == 1
	return match && known, match && known && p != current(), nil
}

type params struct {
	m, t uint32
	p    uint8
}

func current() params { return params{argonMemory, argonTime, argonThreads} }

func encode(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	tag := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, tagLen)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonTime, argonThreads, b64.EncodeToString(salt), b64.EncodeToString(tag)), nil
}

var errBadHash = errors.New("accounts: malformed password hash")

func decode(s string) (p params, salt, tag []byte, err error) {
	parts := strings.Split(s, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return p, nil, nil, errBadHash
	}
	if parts[2] != "v="+strconv.Itoa(argon2.Version) {
		return p, nil, nil, errBadHash
	}
	var m, t, th uint64
	for _, kv := range strings.Split(parts[3], ",") {
		k, v, found := strings.Cut(kv, "=")
		if !found {
			return p, nil, nil, errBadHash
		}
		n, perr := strconv.ParseUint(v, 10, 32)
		if perr != nil {
			return p, nil, nil, errBadHash
		}
		switch k {
		case "m":
			m = n
		case "t":
			t = n
		case "p":
			th = n
		default:
			return p, nil, nil, errBadHash
		}
	}
	// Bounds on what a stored string may ask of us.
	if m < 8 || m > 1<<20 || t < 1 || t > 16 || th < 1 || th > 16 {
		return p, nil, nil, errBadHash
	}
	b64 := base64.RawStdEncoding
	if salt, err = b64.DecodeString(parts[4]); err != nil || len(salt) < 8 {
		return p, nil, nil, errBadHash
	}
	if tag, err = b64.DecodeString(parts[5]); err != nil || len(tag) < 16 {
		return p, nil, nil, errBadHash
	}
	return params{uint32(m), uint32(t), uint8(th)}, salt, tag, nil
}
