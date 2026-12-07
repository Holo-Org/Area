// Package passwordhash is the smallest code that stores and checks a password
// the way docs/research/password-hashing.md recommends: Argon2id from
// golang.org/x/crypto/argon2, a PHC string, an optional HMAC pepper and a
// rehash flag. Throwaway: the server will write its own.
//
// golang.org/x/crypto/argon2 only derives a key. It has no encoded format,
// no verify function and no way to pass Argon2's native secret input, so the
// string handling, the constant-time compare and the pepper are written here.
package passwordhash

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"golang.org/x/text/unicode/norm"
)

// Params are the Argon2id cost parameters, in the units of argon2.IDKey.
type Params struct {
	MemoryKiB uint32
	Time      uint32
	Threads   uint8
}

// Recommended is the OWASP minimum configuration m=19456 (19 MiB), t=2, p=1.
var Recommended = Params{MemoryKiB: 19456, Time: 2, Threads: 1}

const (
	saltLen = 16 // RFC 9106: 128 bits
	tagLen  = 32 // RFC 9106: 256 bits

	// Ceilings applied when parsing a stored string, so that a corrupted or
	// tampered row cannot make one sign-in allocate gigabytes.
	maxMemoryKiB = 256 * 1024
	maxTime      = 10
	maxThreads   = 8
)

// Hasher hashes with Params and a pepper, and flags older hashes for rehash.
type Hasher struct {
	Params Params
	// Peppers maps a pepper id (1..255) to its 32-byte secret. Id 0 means no
	// pepper. The secret must not come from the database.
	Peppers map[uint8][]byte
	// PepperID is the id used for new hashes.
	PepperID uint8
}

// Hash returns the PHC string and the pepper id to store beside it.
func (h Hasher) Hash(password string) (encoded string, pepperID uint8, err error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", 0, err
	}
	p := h.Params
	tag := argon2.IDKey(normalise(password), salt, p.Time, p.MemoryKiB, p.Threads, tagLen)
	tag, err = h.applyPepper(h.PepperID, tag)
	if err != nil {
		return "", 0, err
	}
	return encode(p, salt, tag), h.PepperID, nil
}

// Verify checks a password against a stored string. rehash is true when the
// hash uses other parameters or another pepper than the Hasher's current ones;
// the caller then stores a fresh Hash(password) in the same transaction.
func (h Hasher) Verify(password, encoded string, pepperID uint8) (ok, rehash bool, err error) {
	p, salt, want, err := decode(encoded)
	if err != nil {
		return false, false, err
	}
	got := argon2.IDKey(normalise(password), salt, p.Time, p.MemoryKiB, p.Threads, uint32(len(want)))
	got, err = h.applyPepper(pepperID, got)
	if err != nil {
		return false, false, err
	}
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return false, false, nil
	}
	return true, p != h.Params || pepperID != h.PepperID, nil
}

func (h Hasher) applyPepper(id uint8, tag []byte) ([]byte, error) {
	if id == 0 {
		return tag, nil
	}
	key, ok := h.Peppers[id]
	if !ok {
		return nil, fmt.Errorf("passwordhash: unknown pepper id %d", id)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write(tag)
	return mac.Sum(nil), nil
}

// normalise applies Unicode NFC, which NIST SP 800-63B-4 section 3.1.1.2
// says verifiers SHOULD do before hashing.
func normalise(password string) []byte { return norm.NFC.Bytes([]byte(password)) }

var b64 = base64.RawStdEncoding // PHC "B64": standard alphabet, no padding

func encode(p Params, salt, tag []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.MemoryKiB, p.Time, p.Threads, b64.EncodeToString(salt), b64.EncodeToString(tag))
}

var errFormat = errors.New("passwordhash: not a valid argon2id PHC string")

func decode(s string) (p Params, salt, tag []byte, err error) {
	f := strings.Split(s, "$")
	if len(f) != 6 || f[0] != "" || f[1] != "argon2id" || f[2] != "v="+strconv.Itoa(argon2.Version) {
		return p, nil, nil, errFormat
	}
	var m, t, th uint64
	kv := strings.Split(f[3], ",")
	if len(kv) != 3 {
		return p, nil, nil, errFormat
	}
	for i, want := range []string{"m=", "t=", "p="} {
		if !strings.HasPrefix(kv[i], want) {
			return p, nil, nil, errFormat
		}
		v, perr := strconv.ParseUint(kv[i][2:], 10, 32)
		if perr != nil {
			return p, nil, nil, errFormat
		}
		switch i {
		case 0:
			m = v
		case 1:
			t = v
		case 2:
			th = v
		}
	}
	if m < 8*th || m > maxMemoryKiB || t < 1 || t > maxTime || th < 1 || th > maxThreads {
		return p, nil, nil, errors.New("passwordhash: parameters outside the accepted range")
	}
	salt, err1 := b64.DecodeString(f[4])
	tag, err2 := b64.DecodeString(f[5])
	if err1 != nil || err2 != nil || len(salt) < 8 || len(salt) > 48 || len(tag) < 16 || len(tag) > 64 {
		return p, nil, nil, errFormat
	}
	return Params{uint32(m), uint32(t), uint8(th)}, salt, tag, nil
}

// Rules for a new or changed password, from NIST SP 800-63B-4 section 3.1.1.2
// and the OWASP Authentication Cheat Sheet.
const (
	MinLength = 15  // code points; the password is the only factor
	MaxLength = 128 // code points; NIST: SHOULD allow at least 64
)

// Check returns a reason when a prospective password must be refused. Length
// is counted in Unicode code points after NFC normalisation. blocked reports
// whether the whole password is on the blocklist (compared in lower case);
// context lists words to refuse as the whole password, such as the username.
func Check(password string, blocked func(lower string) bool, context ...string) error {
	if !utf8.ValidString(password) {
		return errors.New("password is not valid UTF-8")
	}
	n := utf8.RuneCount(normalise(password))
	switch {
	case n < MinLength:
		return fmt.Errorf("password must have at least %d characters", MinLength)
	case n > MaxLength:
		return fmt.Errorf("password must have at most %d characters", MaxLength)
	}
	lower := strings.ToLower(password)
	for _, w := range context {
		if w != "" && lower == strings.ToLower(w) {
			return errors.New("password must not be your username or the service name")
		}
	}
	if blocked != nil && blocked(lower) {
		return errors.New("password is on a list of commonly used or leaked passwords")
	}
	return nil
}
