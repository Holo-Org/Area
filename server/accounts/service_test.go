package accounts_test

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"area/server/accounts"
	"area/server/internal/dbtest"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	strong = "correct horse battery staple"
	ip     = "203.0.113.7"
)

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

type env struct {
	svc   *accounts.Service
	pool  *pgxpool.Pool
	mail  *accounts.MemoryMailer
	clock *clock
	ctx   context.Context
}

func newEnv(t *testing.T, tweak ...func(*accounts.Config)) *env {
	t.Helper()
	e := &env{
		pool:  dbtest.New(t),
		mail:  &accounts.MemoryMailer{},
		clock: &clock{t: time.Now()},
		ctx:   context.Background(),
	}
	cfg := accounts.Config{Mailer: e.mail, Now: e.clock.Now, Limits: accounts.DefaultLimits()}
	for _, f := range tweak {
		f(&cfg)
	}
	svc, err := accounts.New(e.pool, cfg)
	if err != nil {
		t.Fatal(err)
	}
	e.svc = svc
	return e
}

var codeRE = regexp.MustCompile(`\b(\d{6})\b`)

// lastCode is the code in the latest mail to address.
func (e *env) lastCode(t *testing.T, address string) string {
	t.Helper()
	sent := e.mail.Sent()
	for i := len(sent) - 1; i >= 0; i-- {
		if sent[i].To == address {
			if m := codeRE.FindString(sent[i].Body); m != "" {
				return m
			}
		}
	}
	t.Fatalf("no mail with a code for %s in %+v", address, sent)
	return ""
}

func (e *env) register(t *testing.T, username, address string) accounts.RegisterResult {
	t.Helper()
	res, err := e.svc.Register(e.ctx, ip, accounts.RegisterInput{Username: username, Email: address, Password: strong})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func (e *env) signIn(t *testing.T, login, password string) accounts.SignInResult {
	t.Helper()
	res, err := e.svc.SignIn(e.ctx, ip, login, password)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// account registers, signs in and returns the principal.
func (e *env) account(t *testing.T, username, address string) accounts.Principal {
	t.Helper()
	if r := e.register(t, username, address); r.Status != accounts.Registered {
		t.Fatalf("register: %+v", r)
	}
	res := e.signIn(t, username, strong)
	if res.Status != accounts.SignedIn {
		t.Fatalf("sign in: %+v", res)
	}
	p, err := e.svc.Authenticate(e.ctx, res.Token)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (e *env) confirmed(t *testing.T, username, address string) accounts.Principal {
	t.Helper()
	p := e.account(t, username, address)
	res, err := e.svc.ConfirmEmail(e.ctx, p, e.lastCode(t, address))
	if err != nil || res.Status != accounts.Confirmed {
		t.Fatalf("confirm: %+v %v", res, err)
	}
	p.Account = res.Account
	return p
}

func (e *env) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.pool.QueryRow(e.ctx, query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// ---------------------------------------------------------------- register

func TestRegisterCreatesAnUnconfirmedAccountAndMailsACode(t *testing.T) {
	e := newEnv(t)
	if r := e.register(t, "alice", "alice@example.com"); r.Status != accounts.Registered {
		t.Fatalf("%+v", r)
	}
	var confirmed bool
	var hash string
	if err := e.pool.QueryRow(e.ctx,
		`SELECT email_confirmed_at IS NOT NULL, password_hash FROM accounts WHERE username = 'alice'`).Scan(&confirmed, &hash); err != nil {
		t.Fatal(err)
	}
	if confirmed {
		t.Fatal("a new account is confirmed")
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") || strings.Contains(hash, strong) {
		t.Fatalf("password stored as %q", hash)
	}
	code := e.lastCode(t, "alice@example.com")
	if len(code) != 6 {
		t.Fatalf("code %q", code)
	}
	// The code is stored hashed, never in clear.
	if n := e.count(t, `SELECT count(*) FROM email_codes WHERE encode(code_hash, 'escape') LIKE '%' || $1 || '%'`, code); n != 0 {
		t.Fatal("the code is stored in clear")
	}
}

func TestRegisterRefusesInvalidInput(t *testing.T) {
	e := newEnv(t)
	for name, c := range map[string]struct {
		in      accounts.RegisterInput
		field   string
		problem accounts.Problem
	}{
		"short password":  {accounts.RegisterInput{"alice", "a@example.com", "short"}, "password", accounts.ProblemTooShort},
		"common password": {accounts.RegisterInput{"alice", "a@example.com", "1234567890123456"}, "password", accounts.ProblemCommonPassword},
		"username inside": {accounts.RegisterInput{"alice", "a@example.com", "my-name-is-alice-here"}, "password", accounts.ProblemContainsUsername},
		"bad address":     {accounts.RegisterInput{"alice", "not-an-address", strong}, "email", accounts.ProblemInvalidFormat},
		"bad username":    {accounts.RegisterInput{"a b", "a@example.com", strong}, "username", accounts.ProblemInvalidFormat},
	} {
		t.Run(name, func(t *testing.T) {
			res, err := e.svc.Register(e.ctx, ip, c.in)
			if err != nil {
				t.Fatal(err)
			}
			if res.Status != accounts.Invalid || res.Field != c.field || res.Problem != c.problem {
				t.Fatalf("%+v", res)
			}
		})
	}
	if n := e.count(t, `SELECT count(*) FROM accounts`); n != 0 {
		t.Fatalf("%d accounts were created", n)
	}
}

func TestRegisterRefusesATakenUsernameExplicitly(t *testing.T) {
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")
	if r := e.register(t, "ALICE", "other@example.com"); r.Status != accounts.UsernameTaken {
		t.Fatalf("%+v", r)
	}
}

func TestSigningUpWithAKnownAddressGetsTheSameAnswer(t *testing.T) {
	e := newEnv(t)
	e.confirmed(t, "alice", "alice@example.com")
	accountsBefore := e.count(t, `SELECT count(*) FROM accounts`)
	mailsBefore := len(e.mail.Sent())

	fresh := e.register(t, "bob", "bob@example.com")
	known := e.register(t, "mallory", "ALICE@example.com")
	if fresh != known {
		t.Fatalf("the answer tells them apart: %+v vs %+v", fresh, known)
	}
	if n := e.count(t, `SELECT count(*) FROM accounts`); n != accountsBefore+1 {
		t.Fatalf("%d accounts, want %d: a known address must not create one", n, accountsBefore+1)
	}
	sent := e.mail.Sent()[mailsBefore:]
	if len(sent) != 2 {
		t.Fatalf("want one mail each, got %+v", sent)
	}
	if !strings.Contains(sent[1].Body, "already") || codeRE.MatchString(sent[1].Body) {
		t.Fatalf("the owner's mail should say the account exists, with no code: %q", sent[1].Body)
	}
}

func TestSeveralUnconfirmedSignUpsMaySharePendingAddress_FirstToConfirmWins(t *testing.T) {
	e := newEnv(t)
	e.register(t, "squatter", "victim@example.com")
	e.register(t, "owner", "victim@example.com")
	ownerCode := e.lastCode(t, "victim@example.com")

	owner := e.signIn(t, "owner", strong)
	p, err := e.svc.Authenticate(e.ctx, owner.Token)
	if err != nil {
		t.Fatal(err)
	}
	if res, _ := e.svc.ConfirmEmail(e.ctx, p, ownerCode); res.Status != accounts.Confirmed {
		t.Fatalf("%+v", res)
	}
	if n := e.count(t, `SELECT count(*) FROM accounts WHERE username = 'squatter'`); n != 0 {
		t.Fatal("the other sign-up survived")
	}
	if res := e.signIn(t, "squatter", strong); res.Status != accounts.InvalidCredentials {
		t.Fatalf("the voided account can sign in: %+v", res)
	}
}

func TestSignUpsAreLimitedPerIP(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 20; i++ {
		res, err := e.svc.Register(e.ctx, ip, accounts.RegisterInput{
			Username: "user" + string(rune('a'+i)) + "xx", Email: "u" + string(rune('a'+i)) + "@example.com", Password: strong,
		})
		if err != nil || res.Status != accounts.Registered {
			t.Fatalf("sign-up %d: %+v %v", i+1, res, err)
		}
	}
	res, _ := e.svc.Register(e.ctx, ip, accounts.RegisterInput{Username: "oneMore", Email: "x@example.com", Password: strong})
	if res.Status != accounts.TooManyRequests || res.RetryAfter <= 0 {
		t.Fatalf("%+v", res)
	}
	res, _ = e.svc.Register(e.ctx, "198.51.100.1", accounts.RegisterInput{Username: "oneMore", Email: "x@example.com", Password: strong})
	if res.Status != accounts.Registered {
		t.Fatalf("another IP was limited: %+v", res)
	}
	e.clock.Advance(time.Hour + time.Second)
	res, _ = e.svc.Register(e.ctx, ip, accounts.RegisterInput{Username: "later", Email: "later@example.com", Password: strong})
	if res.Status != accounts.Registered {
		t.Fatalf("still limited an hour later: %+v", res)
	}
}

func TestAMailRelayOutageDoesNotChangeTheAnswer(t *testing.T) {
	e := newEnv(t)
	e.mail.Fail = context.DeadlineExceeded
	if r := e.register(t, "alice", "alice@example.com"); r.Status != accounts.Registered {
		t.Fatalf("%+v", r)
	}
}

// ---------------------------------------------------------------- confirm

func TestConfirmEmail(t *testing.T) {
	e := newEnv(t)
	p := e.account(t, "alice", "alice@example.com")
	if p.Account.EmailConfirmed {
		t.Fatal("confirmed before the code")
	}
	code := e.lastCode(t, "alice@example.com")
	res, err := e.svc.ConfirmEmail(e.ctx, p, code)
	if err != nil || res.Status != accounts.Confirmed || !res.Account.EmailConfirmed {
		t.Fatalf("%+v %v", res, err)
	}
	if n := e.count(t, `SELECT count(*) FROM email_codes`); n != 0 {
		t.Fatal("a used code is still there: it must be single use")
	}
	// The address can now be used to sign in.
	if r := e.signIn(t, "alice@example.com", strong); r.Status != accounts.SignedIn {
		t.Fatalf("%+v", r)
	}
}

func TestAWrongCodeCostsAnAttemptAndFiveKillTheCode(t *testing.T) {
	e := newEnv(t)
	p := e.account(t, "alice", "alice@example.com")
	right := e.lastCode(t, "alice@example.com")
	wrong := "000000"
	if right == wrong {
		wrong = "000001"
	}
	for left := 4; left >= 1; left-- {
		res, err := e.svc.ConfirmEmail(e.ctx, p, wrong)
		if err != nil || res.Status != accounts.WrongCode || res.AttemptsLeft != left {
			t.Fatalf("want %d attempts left, got %+v %v", left, res, err)
		}
	}
	if res, _ := e.svc.ConfirmEmail(e.ctx, p, wrong); res.Status != accounts.CodeExpired {
		t.Fatalf("the fifth wrong code should kill it: %+v", res)
	}
	if res, _ := e.svc.ConfirmEmail(e.ctx, p, right); res.Status != accounts.CodeExpired {
		t.Fatalf("a dead code still works: %+v", res)
	}
}

func TestAMalformedCodeIsNotAGuess(t *testing.T) {
	e := newEnv(t)
	p := e.account(t, "alice", "alice@example.com")
	for i := 0; i < 10; i++ {
		res, _ := e.svc.ConfirmEmail(e.ctx, p, "12 34")
		if res.Status != accounts.WrongCode || res.AttemptsLeft != 5 {
			t.Fatalf("%+v", res)
		}
	}
	if res, _ := e.svc.ConfirmEmail(e.ctx, p, e.lastCode(t, "alice@example.com")); res.Status != accounts.Confirmed {
		t.Fatalf("%+v", res)
	}
}

func TestACodeExpiresAfterFifteenMinutes(t *testing.T) {
	for _, c := range []struct {
		after time.Duration
		want  accounts.ConfirmStatus
	}{
		{14*time.Minute + 59*time.Second, accounts.Confirmed},
		{15*time.Minute + time.Second, accounts.CodeExpired},
	} {
		t.Run(c.after.String(), func(t *testing.T) {
			e := newEnv(t)
			p := e.account(t, "alice", "alice@example.com")
			code := e.lastCode(t, "alice@example.com")
			e.clock.Advance(c.after)
			if res, err := e.svc.ConfirmEmail(e.ctx, p, code); err != nil || res.Status != c.want {
				t.Fatalf("%+v %v", res, err)
			}
		})
	}
}

func TestResendReplacesTheCodeAndIsLimited(t *testing.T) {
	e := newEnv(t)
	p := e.account(t, "alice", "alice@example.com")
	first := e.lastCode(t, "alice@example.com")

	res, err := e.svc.ResendConfirmation(e.ctx, p)
	if err != nil || res.Status != accounts.ResendLimited || res.RetryAfter <= 0 || res.RetryAfter > time.Minute {
		t.Fatalf("a resend right away must wait for the minute: %+v %v", res, err)
	}

	e.clock.Advance(61 * time.Second)
	res, err = e.svc.ResendConfirmation(e.ctx, p)
	if err != nil || res.Status != accounts.Sent {
		t.Fatalf("%+v %v", res, err)
	}
	second := e.lastCode(t, "alice@example.com")
	if first != second {
		if r, _ := e.svc.ConfirmEmail(e.ctx, p, first); r.Status != accounts.WrongCode {
			t.Fatalf("the replaced code still works: %+v", r)
		}
	}

	// 5 sends per address per hour: the sign-up and 4 resends.
	for i := 0; i < 3; i++ {
		e.clock.Advance(61 * time.Second)
		if res, _ = e.svc.ResendConfirmation(e.ctx, p); res.Status != accounts.Sent {
			t.Fatalf("resend %d: %+v", i+2, res)
		}
	}
	e.clock.Advance(61 * time.Second)
	if res, _ = e.svc.ResendConfirmation(e.ctx, p); res.Status != accounts.ResendLimited {
		t.Fatalf("a sixth mail within the hour: %+v", res)
	}
}

func TestResendOnAConfirmedAccount(t *testing.T) {
	e := newEnv(t)
	p := e.confirmed(t, "alice", "alice@example.com")
	before := len(e.mail.Sent())
	if res, _ := e.svc.ResendConfirmation(e.ctx, p); res.Status != accounts.AlreadyConfirmed {
		t.Fatalf("%+v", res)
	}
	if len(e.mail.Sent()) != before {
		t.Fatal("a mail was sent to a confirmed account")
	}
}

// ---------------------------------------------------------------- sign-in

func TestAnUnconfirmedAccountCanSignInButIsNotConfirmed(t *testing.T) {
	e := newEnv(t)
	p := e.account(t, "alice", "alice@example.com")
	if err := accounts.RequireConfirmed(p); err != accounts.ErrUnconfirmed {
		t.Fatalf("got %v, want ErrUnconfirmed", err)
	}
	p = e.confirmed(t, "bob", "bob@example.com")
	if err := accounts.RequireConfirmed(p); err != nil {
		t.Fatal(err)
	}
}

func TestSignInAnswersTheSameForAnUnknownAccountAndAWrongPassword(t *testing.T) {
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")
	wrong := e.signIn(t, "alice", "not the password at all")
	unknown := e.signIn(t, "nobody", "not the password at all")
	byAddress := e.signIn(t, "alice@example.com", strong) // unconfirmed: the address does not log in yet
	if wrong != unknown || wrong.Status != accounts.InvalidCredentials {
		t.Fatalf("%+v vs %+v", wrong, unknown)
	}
	if byAddress.Status != accounts.InvalidCredentials {
		t.Fatalf("an unconfirmed address signed in: %+v", byAddress)
	}
}

func TestSignInIsThrottledPerAccountAndTheWaitDoubles(t *testing.T) {
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")
	for i := 0; i < 5; i++ { // 4 free failures, and the fifth starts the wait
		if r := e.signIn(t, "alice", "wrong wrong wrong"); r.Status != accounts.InvalidCredentials {
			t.Fatalf("attempt %d: %+v", i+1, r)
		}
	}
	// The right password, inside the wait: refused unchecked, so no session.
	r := e.signIn(t, "alice", strong)
	if r.Status != accounts.SignInThrottled || r.RetryAfter != time.Second || r.Token != "" {
		t.Fatalf("want throttled for 1s without a token: %+v", r)
	}
	e.clock.Advance(time.Second)
	if r := e.signIn(t, "alice", "wrong wrong wrong"); r.Status != accounts.InvalidCredentials {
		t.Fatalf("%+v", r)
	}
	if r := e.signIn(t, "alice", strong); r.Status != accounts.SignInThrottled || r.RetryAfter != 2*time.Second {
		t.Fatalf("the wait should have doubled to 2s: %+v", r)
	}
	e.clock.Advance(2 * time.Second)
	if r := e.signIn(t, "alice", strong); r.Status != accounts.SignedIn {
		t.Fatalf("after the wait: %+v", r)
	}
	// A success forgets the failures: four more are free again.
	for i := 0; i < 4; i++ {
		if r := e.signIn(t, "alice", "wrong wrong wrong"); r.Status != accounts.InvalidCredentials {
			t.Fatalf("attempt %d after a success: %+v", i+1, r)
		}
	}
	if r := e.signIn(t, "alice", strong); r.Status != accounts.SignedIn {
		t.Fatalf("four failures are free: %+v", r)
	}
}

func TestSignInIsThrottledPerIP(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 30; i++ {
		res, err := e.svc.SignIn(e.ctx, ip, "nobody"+string(rune('a'+i%26))+string(rune('a'+i/26)), "wrong wrong wrong")
		if err != nil || res.Status != accounts.InvalidCredentials {
			t.Fatalf("attempt %d: %+v %v", i+1, res, err)
		}
	}
	res, _ := e.svc.SignIn(e.ctx, ip, "someone-else", "wrong wrong wrong")
	if res.Status != accounts.SignInThrottled {
		t.Fatalf("%+v", res)
	}
	res, _ = e.svc.SignIn(e.ctx, "198.51.100.99", "someone-else", "wrong wrong wrong")
	if res.Status != accounts.InvalidCredentials {
		t.Fatalf("another IP was throttled: %+v", res)
	}
}

func TestSignInIsRefusedWhenEveryHashSlotIsTaken(t *testing.T) {
	e := newEnv(t, func(c *accounts.Config) {
		c.Limits.HashSlots = 1
		c.Limits.HashWait = 20 * time.Millisecond
	})
	e.register(t, "alice", "alice@example.com")
	var wg sync.WaitGroup
	results := make(chan accounts.SignInStatus, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, _ := e.svc.SignIn(e.ctx, "198.51.100."+string(rune('1'+i)), "alice", strong)
			results <- r.Status
		}()
	}
	wg.Wait()
	close(results)
	var busy int
	for s := range results {
		if s == accounts.SignInBusy {
			busy++
		}
	}
	if busy == 0 {
		t.Fatal("8 concurrent sign-ins on 1 slot, and none was told the server is busy")
	}
}

func TestAnOldHashIsUpgradedAfterASuccessfulSignIn(t *testing.T) {
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")
	old := accounts.OldHash(strong)
	if _, err := e.pool.Exec(e.ctx, `UPDATE accounts SET password_hash = $1`, old); err != nil {
		t.Fatal(err)
	}
	if r := e.signIn(t, "alice", "wrong wrong wrong"); r.Status != accounts.InvalidCredentials {
		t.Fatal("a wrong password matched the old hash")
	}
	var stored string
	if err := e.pool.QueryRow(e.ctx, `SELECT password_hash FROM accounts`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != old {
		t.Fatal("rehashed after a failure")
	}
	e.clock.Advance(time.Hour)
	if r := e.signIn(t, "alice", strong); r.Status != accounts.SignedIn {
		t.Fatalf("%+v", r)
	}
	if err := e.pool.QueryRow(e.ctx, `SELECT password_hash FROM accounts`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("not upgraded: %q", stored)
	}
}

func TestAnAccountWithoutAPasswordCannotSignIn(t *testing.T) {
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")
	if _, err := e.pool.Exec(e.ctx, `UPDATE accounts SET password_hash = NULL`); err != nil {
		t.Fatal(err)
	}
	if r := e.signIn(t, "alice", strong); r.Status != accounts.InvalidCredentials {
		t.Fatalf("%+v", r)
	}
}

// ---------------------------------------------------------------- sessions

func TestASessionTokenIsOpaqueAndStoredHashed(t *testing.T) {
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")
	a, b := e.signIn(t, "alice", strong), e.signIn(t, "alice", strong)
	if a.Token == b.Token {
		t.Fatal("two sessions share a token")
	}
	// 256 bits is 43 characters of unpadded base64url.
	if len(a.Token) < 43 {
		t.Fatalf("token of %d characters is under 256 bits", len(a.Token))
	}
	if n := e.count(t, `SELECT count(*) FROM sessions WHERE encode(verifier, 'escape') LIKE '%' || $1 || '%' OR encode(verifier, 'base64') LIKE '%' || $1 || '%'`, a.Token); n != 0 {
		t.Fatal("the token is stored")
	}
	if n := e.count(t, `SELECT count(*) FROM sessions WHERE length(verifier) = 32`); n != 2 {
		t.Fatalf("want two SHA-256 verifiers, got %d", n)
	}
}

func TestSignOutRevokesTheSession(t *testing.T) {
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")
	a, b := e.signIn(t, "alice", strong), e.signIn(t, "alice", strong)
	if err := e.svc.SignOut(e.ctx, a.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Authenticate(e.ctx, a.Token); err != accounts.ErrUnauthenticated {
		t.Fatalf("got %v", err)
	}
	if _, err := e.svc.Authenticate(e.ctx, b.Token); err != nil {
		t.Fatalf("signing out ended another session: %v", err)
	}
	if err := e.svc.SignOut(e.ctx, "no such token"); err != nil {
		t.Fatalf("an unknown token is not an error: %v", err)
	}
}

func TestAWebSessionEndsAfter30MinutesIdleAndTwoHoursInAll(t *testing.T) {
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")

	idle := e.signIn(t, "alice", strong)
	e.clock.Advance(29 * time.Minute)
	if _, err := e.svc.Authenticate(e.ctx, idle.Token); err != nil {
		t.Fatal(err)
	}
	e.clock.Advance(29 * time.Minute) // activity moved the idle limit
	if _, err := e.svc.Authenticate(e.ctx, idle.Token); err != nil {
		t.Fatalf("activity did not extend the session: %v", err)
	}
	e.clock.Advance(31 * time.Minute)
	if _, err := e.svc.Authenticate(e.ctx, idle.Token); err != accounts.ErrUnauthenticated {
		t.Fatalf("a session idle for 31 minutes: %v", err)
	}

	busy := e.signIn(t, "alice", strong)
	for i := 0; i < 5; i++ { // 5 × 25 minutes = 125 minutes, always active
		e.clock.Advance(25 * time.Minute)
		_, err := e.svc.Authenticate(e.ctx, busy.Token)
		if i < 4 && err != nil {
			t.Fatalf("at %d minutes: %v", (i+1)*25, err)
		}
		if i == 4 && err != accounts.ErrUnauthenticated {
			t.Fatalf("a session past 2 hours: %v", err)
		}
	}
}

func TestAnAndroidSessionHasTheLongLifetimes(t *testing.T) {
	e := newEnv(t, func(c *accounts.Config) {
		c.KindOf = func(context.Context) accounts.SessionKind { return accounts.Android }
	})
	e.register(t, "alice", "alice@example.com")
	s := e.signIn(t, "alice", strong)

	e.clock.Advance(29 * 24 * time.Hour)
	if p, err := e.svc.Authenticate(e.ctx, s.Token); err != nil || p.Kind != accounts.Android {
		t.Fatalf("%+v %v", p, err)
	}
	e.clock.Advance(29 * 24 * time.Hour)
	if _, err := e.svc.Authenticate(e.ctx, s.Token); err != nil {
		t.Fatalf("at 58 days: %v", err)
	}
	e.clock.Advance(29 * 24 * time.Hour) // 87 days, active throughout
	if _, err := e.svc.Authenticate(e.ctx, s.Token); err != nil {
		t.Fatalf("at 87 days: %v", err)
	}
	e.clock.Advance(4 * 24 * time.Hour) // 91 days: past the absolute limit
	if _, err := e.svc.Authenticate(e.ctx, s.Token); err != accounts.ErrUnauthenticated {
		t.Fatalf("at 91 days: %v", err)
	}
}

func TestTheClientCannotAskForALongSession(t *testing.T) {
	// Nothing in SignIn's signature takes a kind: only the server's KindOf does.
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")
	s := e.signIn(t, "alice", strong)
	p, _ := e.svc.Authenticate(e.ctx, s.Token)
	if p.Kind != accounts.Web {
		t.Fatalf("kind %q", p.Kind)
	}
}

func TestRevokeOthersKeepsTheCurrentSession(t *testing.T) {
	e := newEnv(t)
	e.register(t, "alice", "alice@example.com")
	a, b := e.signIn(t, "alice", strong), e.signIn(t, "alice", strong)
	pa, _ := e.svc.Authenticate(e.ctx, a.Token)
	if err := e.svc.RevokeOthers(e.ctx, pa); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Authenticate(e.ctx, a.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Authenticate(e.ctx, b.Token); err != accounts.ErrUnauthenticated {
		t.Fatalf("got %v", err)
	}
}

func TestAnEmptyOrUnknownTokenIsUnauthenticated(t *testing.T) {
	e := newEnv(t)
	for _, tok := range []string{"", "x", strings.Repeat("A", 43)} {
		if _, err := e.svc.Authenticate(e.ctx, tok); err != accounts.ErrUnauthenticated {
			t.Fatalf("%q: %v", tok, err)
		}
	}
}

// ---------------------------------------------------------------- upkeep

func TestSweepDeletesStaleUnconfirmedAccountsAndDeadSessions(t *testing.T) {
	e := newEnv(t)
	e.confirmed(t, "keeper", "keeper@example.com")
	e.register(t, "stale", "stale@example.com")
	e.clock.Advance(6 * 24 * time.Hour)
	if err := e.svc.Sweep(e.ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT count(*) FROM accounts WHERE username = 'stale'`); n != 1 {
		t.Fatal("deleted before 7 days")
	}
	e.clock.Advance(25 * time.Hour) // 7 days and an hour
	if err := e.svc.Sweep(e.ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT count(*) FROM accounts WHERE username = 'stale'`); n != 0 {
		t.Fatal("an unconfirmed account survived 7 days")
	}
	if n := e.count(t, `SELECT count(*) FROM accounts WHERE username = 'keeper'`); n != 1 {
		t.Fatal("a confirmed account was swept")
	}
	if n := e.count(t, `SELECT count(*) FROM sessions`); n != 0 {
		t.Fatalf("%d dead sessions left", n)
	}
}
