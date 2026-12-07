package passwordhash

import (
	"strings"
	"testing"
)

var testPeppers = map[uint8][]byte{
	1: []byte("0123456789abcdef0123456789abcdef"),
	2: []byte("fedcba9876543210fedcba9876543210"),
}

// Low cost so the tests are fast; the format and rules are what is tested.
var fast = Params{MemoryKiB: 64, Time: 1, Threads: 1}

func TestRoundTripAndWrongPassword(t *testing.T) {
	h := Hasher{Params: fast, Peppers: testPeppers, PepperID: 1}
	enc, id, err := h.Hash("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(enc, "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Fatalf("unexpected PHC string %q", enc)
	}
	ok, rehash, err := h.Verify("correct horse battery staple", enc, id)
	if err != nil || !ok || rehash {
		t.Fatalf("right password: ok=%v rehash=%v err=%v", ok, rehash, err)
	}
	ok, _, err = h.Verify("correct horse battery stapl", enc, id)
	if err != nil || ok {
		t.Fatalf("wrong password accepted: ok=%v err=%v", ok, err)
	}
}

func TestSaltIsPerHash(t *testing.T) {
	h := Hasher{Params: fast}
	a, _, _ := h.Hash("same password, twice")
	b, _, _ := h.Hash("same password, twice")
	if a == b {
		t.Fatal("two hashes of one password are identical: the salt is not random")
	}
}

func TestRehashWhenParametersChange(t *testing.T) {
	old := Hasher{Params: fast}
	enc, id, _ := old.Hash("a password long enough")
	now := Hasher{Params: Params{MemoryKiB: 128, Time: 2, Threads: 1}}
	ok, rehash, err := now.Verify("a password long enough", enc, id)
	if err != nil || !ok || !rehash {
		t.Fatalf("ok=%v rehash=%v err=%v", ok, rehash, err)
	}
}

func TestRehashWhenPepperRotates(t *testing.T) {
	old := Hasher{Params: fast, Peppers: testPeppers, PepperID: 1}
	enc, id, _ := old.Hash("a password long enough")
	now := Hasher{Params: fast, Peppers: testPeppers, PepperID: 2}
	ok, rehash, err := now.Verify("a password long enough", enc, id)
	if err != nil || !ok || !rehash {
		t.Fatalf("ok=%v rehash=%v err=%v", ok, rehash, err)
	}
	// The old row must not verify under the new pepper id.
	if ok, _, _ := now.Verify("a password long enough", enc, 2); ok {
		t.Fatal("a hash made with pepper 1 verified with pepper 2")
	}
}

func TestUnicodeNormalisation(t *testing.T) {
	h := Hasher{Params: fast}
	composed := "café au lait, s'il vous plait"
	decomposed := "café au lait, s'il vous plait"
	enc, id, _ := h.Hash(composed)
	if ok, _, _ := h.Verify(decomposed, enc, id); !ok {
		t.Fatal("NFC and NFD forms of the same password must verify")
	}
}

func TestRejectsMalformedAndOversizedStrings(t *testing.T) {
	h := Hasher{Params: fast}
	for _, s := range []string{
		"",
		"plain text",
		"$argon2i$v=19$m=64,t=1,p=1$c29tZXNhbHQ$AAAAAAAAAAAAAAAAAAAAAA",
		"$argon2id$v=16$m=64,t=1,p=1$c29tZXNhbHQ$AAAAAAAAAAAAAAAAAAAAAA",
		"$argon2id$v=19$m=4294967295,t=1,p=1$c29tZXNhbHQ$AAAAAAAAAAAAAAAAAAAAAA", // would allocate 4 TiB
		"$argon2id$v=19$m=64,t=4000000000,p=1$c29tZXNhbHQ$AAAAAAAAAAAAAAAAAAAAAA",
		"$argon2id$v=19$m=64,t=1,p=0$c29tZXNhbHQ$AAAAAAAAAAAAAAAAAAAAAA",
		"$argon2id$v=19$t=1,m=64,p=1$c29tZXNhbHQ$AAAAAAAAAAAAAAAAAAAAAA", // PHC fixes the order m,t,p
	} {
		if _, _, err := h.Verify("whatever", s, 0); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func TestCheckRules(t *testing.T) {
	blocked := func(l string) bool { return l == "password1234567890" }
	cases := []struct {
		name, pw string
		ok       bool
	}{
		{"fourteen characters", "abcdefghijklmn", false},
		{"fifteen characters", "abcdefghijklmno", true},
		{"no composition rule", "aaaaaaaaaaaaaaaa", true},
		{"spaces and unicode", "pass phrase éè中文 ok", true},
		{"128 code points", strings.Repeat("é", 128), true},
		{"129 code points", strings.Repeat("é", 129), false},
		{"blocklisted", "Password1234567890", false},
		{"is the username", "student-account-name", false},
	}
	for _, c := range cases {
		err := Check(c.pw, blocked, "student-account-name")
		if (err == nil) != c.ok {
			t.Errorf("%s: err=%v, want ok=%v", c.name, err, c.ok)
		}
	}
}
