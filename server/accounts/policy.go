package accounts

import (
	_ "embed"
	"net/mail"
	"regexp"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Problem names why an input was refused. Clients translate it.
type Problem string

const (
	ProblemTooShort         Problem = "TOO_SHORT"
	ProblemTooLong          Problem = "TOO_LONG"
	ProblemInvalidFormat    Problem = "INVALID_FORMAT"
	ProblemCommonPassword   Problem = "COMMON_PASSWORD"
	ProblemContainsUsername Problem = "CONTAINS_USERNAME"
)

const (
	MinPasswordLen = 15
	MaxPasswordLen = 128
)

// blocklist.txt holds the entries of SecLists' Pwdb_top-1000000.txt (MIT
// licence, github.com/danielmiessler/SecLists) that are at least
// MinPasswordLen characters long: a shorter one is refused by the length rule
// already. Lower case, one per line.
//
//go:embed blocklist.txt
var blocklistFile string

var (
	blocklistOnce sync.Once
	blocklist     map[string]struct{}
)

func isCommon(lower string) bool {
	blocklistOnce.Do(func() {
		lines := strings.Split(blocklistFile, "\n")
		blocklist = make(map[string]struct{}, len(lines))
		for _, l := range lines {
			if l = strings.TrimSpace(l); l != "" {
				blocklist[l] = struct{}{}
			}
		}
	})
	_, found := blocklist[lower]
	return found
}

// CheckPassword normalises password to NFC and applies the rules: 15 to 128
// characters, no composition rules, not on the blocklist, not containing the
// username. It returns the normalised password, the one to hash and to check.
func CheckPassword(password, username string) (string, Problem) {
	pw := norm.NFC.String(password)
	n := utf8.RuneCountInString(pw)
	switch {
	case !utf8.ValidString(password):
		return "", ProblemInvalidFormat
	case n < MinPasswordLen:
		return "", ProblemTooShort
	case n > MaxPasswordLen:
		return "", ProblemTooLong
	}
	lower := strings.ToLower(pw)
	if isCommon(lower) {
		return "", ProblemCommonPassword
	}
	if u := strings.ToLower(username); u != "" && strings.Contains(lower, u) {
		return "", ProblemContainsUsername
	}
	return pw, ""
}

var usernameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{2,31}$`)

// CheckUsername accepts 3 to 32 letters, digits, '_', '.' and '-', starting
// with a letter or a digit. No '@', so that a username is never mistaken for an
// address at sign-in.
func CheckUsername(username string) Problem {
	switch n := len(username); {
	case n < 3:
		return ProblemTooShort
	case n > 32:
		return ProblemTooLong
	case !usernameRE.MatchString(username):
		return ProblemInvalidFormat
	}
	return ""
}

// CheckEmail accepts a bare address of at most 254 bytes, with a dotted domain.
// It is a typo check, not proof: the confirmation code is the proof.
func CheckEmail(email string) Problem {
	if len(email) > 254 {
		return ProblemTooLong
	}
	if strings.ContainsAny(email, "\r\n\x00 <>,;\"") {
		return ProblemInvalidFormat
	}
	a, err := mail.ParseAddress(email)
	if err != nil || a.Address != email {
		return ProblemInvalidFormat
	}
	_, domain, _ := strings.Cut(email, "@")
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") || strings.Contains(domain, "..") {
		return ProblemInvalidFormat
	}
	return ""
}
