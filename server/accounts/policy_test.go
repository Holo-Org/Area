package accounts

import (
	"strings"
	"testing"
)

func TestCheckPassword(t *testing.T) {
	long := "correct horse battery staple"
	cases := []struct {
		name, password, username string
		want                     Problem
	}{
		{"fine", long, "alice", ""},
		{"no composition rules", "aaaaaaaaaaaaaaab", "alice", ""},
		{"14 characters", strings.Repeat("a", 13) + "b", "alice", ProblemTooShort},
		{"15 characters", strings.Repeat("a", 14) + "b", "alice", ""},
		{"128 characters", strings.Repeat("a", 127) + "b", "alice", ""},
		{"129 characters", strings.Repeat("a", 128) + "b", "alice", ProblemTooLong},
		{"counted in characters, not bytes", strings.Repeat("é", 15), "alice", ""},
		{"on the blocklist", "1234567890123456", "alice", ProblemCommonPassword},
		{"blocklist ignores case", "DDDDDDDDDDDDDDDD", "alice", ProblemCommonPassword},
		{"contains the username", "my-name-is-Alice-and-I-am-here", "alice", ProblemContainsUsername},
		{"invalid UTF-8", "abcdefghijklmno\xff", "alice", ProblemInvalidFormat},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, got := CheckPassword(c.password, c.username)
			if got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestCheckPasswordNormalisesToNFC(t *testing.T) {
	// 8 characters once composed, 16 runes as written: too short.
	if _, p := CheckPassword(strings.Repeat("e\u0301", 8), "alice"); p != ProblemTooShort {
		t.Fatalf("got %q, want %q", p, ProblemTooShort)
	}
	got, p := CheckPassword(strings.Repeat("e\u0301", 15), "alice")
	if p != "" {
		t.Fatal(p)
	}
	if want := strings.Repeat("é", 15); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCheckUsername(t *testing.T) {
	for u, want := range map[string]Problem{
		"alice":                 "",
		"a.b_c-d":               "",
		"ab":                    ProblemTooShort,
		strings.Repeat("a", 33): ProblemTooLong,
		"has space":             ProblemInvalidFormat,
		"al@ice":                ProblemInvalidFormat,
		"_alice":                ProblemInvalidFormat,
		"alice\n":               ProblemInvalidFormat,
		"héloïse":               ProblemInvalidFormat,
		strings.Repeat("a", 32): "",
	} {
		if got := CheckUsername(u); got != want {
			t.Errorf("%q: got %q, want %q", u, got, want)
		}
	}
}

func TestCheckEmail(t *testing.T) {
	for e, want := range map[string]Problem{
		"alice@example.com":                "",
		"a.b+tag@mail.example.org":         "",
		"alice":                            ProblemInvalidFormat,
		"alice@localhost":                  ProblemInvalidFormat,
		"alice@example..com":               ProblemInvalidFormat,
		"Alice <a@example.com>":            ProblemInvalidFormat,
		"a@example.com\r\nBcc: x@y.z":      ProblemInvalidFormat,
		"a@b.c, d@e.f":                     ProblemInvalidFormat,
		"":                                 ProblemInvalidFormat,
		strings.Repeat("a", 250) + "@b.cc": ProblemTooLong,
	} {
		if got := CheckEmail(e); got != want {
			t.Errorf("%q: got %q, want %q", e, got, want)
		}
	}
}
