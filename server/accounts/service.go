// Package accounts holds local accounts: sign-up, confirmation of the address by
// a code sent by e-mail, sign-in with a throttled password check, and sessions.
//
// The rules come from the decisions "How does a user confirm a new local
// account?" (#27), "How are local account passwords hashed, and how is sign-in
// limited?" (#74), "Where does the web client keep its session token?" (#39) and
// "How long does a session last in the Android app?" (#46).
package accounts

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"area/server/db/store"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Account is what a client may know about an account.
type Account struct {
	ID             int64
	Username       string
	Email          string
	EmailConfirmed bool
}

// SessionKind decides which lifetime a session gets. The server picks it, never
// the client.
type SessionKind string

const (
	Web     SessionKind = "web"
	Android SessionKind = "android"
)

// Config holds what a Service needs beyond its database.
type Config struct {
	Mailer Mailer
	Log    *slog.Logger
	Limits Limits
	// Now is the clock. Tests replace it; nil is time.Now.
	Now func() time.Time
	// KindOf says which lifetime a new session gets. nil gives every session the
	// web lifetime, because a local sign-in carries no redirect URI to tell the
	// Android app's flow from the web one (#46): the Android client has no
	// distinct path yet.
	KindOf func(ctx context.Context) SessionKind
}

// Service is the accounts of the server.
type Service struct {
	pool    *pgxpool.Pool
	q       *store.Queries
	cfg     Config
	hash    *hasher
	signIns *throttle
	signUps *window // per client IP
	sends   *window // per address
}

func New(pool *pgxpool.Pool, cfg Config) (*Service, error) {
	if cfg.Mailer == nil {
		return nil, errors.New("accounts: a Mailer is required")
	}
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Limits == (Limits{}) {
		cfg.Limits = DefaultLimits()
	}
	h, err := newHasher(cfg.Limits.HashSlots, cfg.Limits.HashWait)
	if err != nil {
		return nil, err
	}
	l := cfg.Limits
	return &Service{
		pool:    pool,
		q:       store.New(pool),
		cfg:     cfg,
		hash:    h,
		signIns: newThrottle(l, cfg.Now),
		signUps: newWindow(l.SignUpsPerIP, l.SignUpsWindow, cfg.Now),
		sends:   newWindow(l.SendsPerAddress, l.SendsWindow, cfg.Now),
	}, nil
}

func toAccount(a store.Account) Account {
	return Account{ID: a.ID, Username: a.Username.String, Email: a.Email, EmailConfirmed: a.EmailConfirmedAt.Valid}
}

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func isUnique(err error, constraint string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == constraint
}

// ---------------------------------------------------------------- sign-up

type RegisterInput struct{ Username, Email, Password string }

type RegisterStatus int

const (
	// Registered is the one answer for a new address and a known one alike.
	Registered RegisterStatus = iota
	UsernameTaken
	Invalid
	TooManyRequests
	Busy
)

type RegisterResult struct {
	Status     RegisterStatus
	Field      string  // Invalid: "username", "email" or "password"
	Problem    Problem // Invalid
	RetryAfter time.Duration
}

// Register creates an unconfirmed account and mails it a code. Whether the
// address was already in use by a confirmed account does not show in the
// answer: in that case the mail says so, and nothing is created. The username
// stays unique, with an explicit refusal.
func (s *Service) Register(ctx context.Context, ip string, in RegisterInput) (RegisterResult, error) {
	if d, ok := s.signUps.take(ip); !ok {
		return RegisterResult{Status: TooManyRequests, RetryAfter: d}, nil
	}
	in.Username = strings.TrimSpace(in.Username)
	in.Email = strings.TrimSpace(in.Email)
	if p := CheckUsername(in.Username); p != "" {
		return RegisterResult{Status: Invalid, Field: "username", Problem: p}, nil
	}
	if p := CheckEmail(in.Email); p != "" {
		return RegisterResult{Status: Invalid, Field: "email", Problem: p}, nil
	}
	password, p := CheckPassword(in.Password, in.Username)
	if p != "" {
		return RegisterResult{Status: Invalid, Field: "password", Problem: p}, nil
	}
	if d, ok := s.sends.take(strings.ToLower(in.Email)); !ok {
		return RegisterResult{Status: TooManyRequests, RetryAfter: d}, nil
	}

	// Hash before looking at the database, so that the known and the unknown
	// address cost the same.
	phc, err := s.hash.Hash(ctx, password)
	if err != nil {
		return s.registerFailure(err)
	}

	if _, err := s.q.GetConfirmedAccountByEmail(ctx, in.Email); err == nil {
		subject, body := alreadyRegisteredMail()
		s.mail(ctx, in.Email, subject, body)
		return RegisterResult{Status: Registered}, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return s.registerFailure(err)
	}

	code, err := s.createAccountWithCode(ctx, in, phc)
	switch {
	case isUnique(err, "accounts_username_key"):
		return RegisterResult{Status: UsernameTaken}, nil
	case err != nil:
		return s.registerFailure(err)
	}
	subject, body := confirmationMail(in.Username, code, s.cfg.Limits.CodeTTL)
	s.mail(ctx, in.Email, subject, body)
	return RegisterResult{Status: Registered}, nil
}

func (s *Service) registerFailure(err error) (RegisterResult, error) {
	if errors.Is(err, ErrBusy) {
		return RegisterResult{Status: Busy, RetryAfter: time.Second}, nil
	}
	return RegisterResult{}, fmt.Errorf("accounts: register: %w", err)
}

func (s *Service) createAccountWithCode(ctx context.Context, in RegisterInput, phc string) (string, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	acc, err := q.CreateAccount(ctx, store.CreateAccountParams{
		Username:         pgtype.Text{String: in.Username, Valid: true},
		Email:            in.Email,
		PasswordHash:     pgtype.Text{String: phc, Valid: true},
		PasswordPepperID: currentPepperID,
	})
	if err != nil {
		return "", err
	}
	code, err := s.issueCode(ctx, q, acc.ID)
	if err != nil {
		return "", err
	}
	return code, tx.Commit(ctx)
}

// mail sends and logs a failure without telling the caller: the answer to a
// sign-up must not depend on whether the mail relay is up.
func (s *Service) mail(ctx context.Context, to, subject, body string) {
	if err := s.cfg.Mailer.Send(ctx, to, subject, body); err != nil {
		s.cfg.Log.Error("sending mail failed", "error", err)
	}
}

// ---------------------------------------------------------------- codes

// issueCode replaces the account's code with a new one and returns it in clear,
// to be mailed. Only a salted hash is stored.
func (s *Service) issueCode(ctx context.Context, q *store.Queries, accountID int64) (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	now := s.cfg.Now()
	err = q.UpsertEmailCode(ctx, store.UpsertEmailCodeParams{
		AccountID: accountID,
		Salt:      salt,
		CodeHash:  hashCode(salt, accountID, code),
		ExpiresAt: ts(now.Add(s.cfg.Limits.CodeTTL)),
		Now:       ts(now),
	})
	return code, err
}

func hashCode(salt []byte, accountID int64, code string) []byte {
	h := sha256.New()
	h.Write(salt)
	_, _ = fmt.Fprintf(h, ":%d:%s", accountID, code)
	return h.Sum(nil)
}

type ConfirmStatus int

const (
	Confirmed ConfirmStatus = iota
	WrongCode
	CodeExpired // no live code, expired, or out of attempts: ask for a new one
)

type ConfirmResult struct {
	Status       ConfirmStatus
	Account      Account // Confirmed
	AttemptsLeft int     // WrongCode
}

// ConfirmEmail checks code for the signed-in account. A right code confirms the
// address, is spent, and voids the other unconfirmed sign-ups for the same
// address. A wrong one costs an attempt; at the limit the code is dead.
func (s *Service) ConfirmEmail(ctx context.Context, p Principal, code string) (ConfirmResult, error) {
	code = strings.TrimSpace(code)
	lim := s.cfg.Limits
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return ConfirmResult{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	acc, err := q.GetAccount(ctx, p.Account.ID)
	if err != nil {
		return ConfirmResult{}, err
	}
	if acc.EmailConfirmedAt.Valid {
		return ConfirmResult{Status: Confirmed, Account: toAccount(acc)}, nil // idempotent
	}
	row, err := q.LockEmailCode(ctx, p.Account.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ConfirmResult{Status: CodeExpired}, nil
	} else if err != nil {
		return ConfirmResult{}, err
	}
	if !s.cfg.Now().Before(row.ExpiresAt.Time) || int(row.Attempts) >= lim.CodeAttempts {
		if err := q.DeleteEmailCode(ctx, p.Account.ID); err != nil {
			return ConfirmResult{}, err
		}
		return ConfirmResult{Status: CodeExpired}, tx.Commit(ctx)
	}

	wellFormed := len(code) == 6 && strings.Trim(code, "0123456789") == ""
	if !wellFormed || subtle.ConstantTimeCompare(hashCode(row.Salt, p.Account.ID, code), row.CodeHash) != 1 {
		left := lim.CodeAttempts - int(row.Attempts)
		if wellFormed { // a malformed code cannot be a guess
			left--
			if left <= 0 {
				err = q.DeleteEmailCode(ctx, p.Account.ID)
			} else {
				err = q.CountEmailCodeAttempt(ctx, p.Account.ID)
			}
			if err != nil {
				return ConfirmResult{}, err
			}
		}
		if left <= 0 {
			return ConfirmResult{Status: CodeExpired}, tx.Commit(ctx)
		}
		return ConfirmResult{Status: WrongCode, AttemptsLeft: left}, tx.Commit(ctx)
	}

	acc, err = q.ConfirmAccountEmail(ctx, p.Account.ID)
	if isUnique(err, "accounts_confirmed_email_key") {
		// Another sign-up confirmed this address first: this one is void.
		return ConfirmResult{Status: CodeExpired}, nil
	} else if err != nil {
		return ConfirmResult{}, err
	}
	if err := q.DeleteEmailCode(ctx, p.Account.ID); err != nil {
		return ConfirmResult{}, err
	}
	if _, err := q.DeleteOtherUnconfirmedByEmail(ctx, store.DeleteOtherUnconfirmedByEmailParams{Email: acc.Email, ID: acc.ID}); err != nil {
		return ConfirmResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return ConfirmResult{}, err
	}
	return ConfirmResult{Status: Confirmed, Account: toAccount(acc)}, nil
}

type ResendStatus int

const (
	Sent ResendStatus = iota
	AlreadyConfirmed
	ResendLimited
)

type ResendResult struct {
	Status     ResendStatus
	Email      string
	RetryAfter time.Duration
}

// ResendConfirmation replaces the account's code with a new one and mails it,
// at most once a minute and five times an hour per address.
func (s *Service) ResendConfirmation(ctx context.Context, p Principal) (ResendResult, error) {
	acc, err := s.q.GetAccount(ctx, p.Account.ID)
	if err != nil {
		return ResendResult{}, err
	}
	if acc.EmailConfirmedAt.Valid {
		return ResendResult{Status: AlreadyConfirmed}, nil
	}
	now := s.cfg.Now()
	if row, err := s.q.GetEmailCode(ctx, acc.ID); err == nil {
		if next := row.CreatedAt.Time.Add(s.cfg.Limits.ResendAfter); now.Before(next) {
			return ResendResult{Status: ResendLimited, RetryAfter: next.Sub(now)}, nil
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return ResendResult{}, err
	}
	if d, ok := s.sends.take(strings.ToLower(acc.Email)); !ok {
		return ResendResult{Status: ResendLimited, RetryAfter: d}, nil
	}
	code, err := s.issueCode(ctx, s.q, acc.ID)
	if err != nil {
		return ResendResult{}, err
	}
	subject, body := confirmationMail(acc.Username.String, code, s.cfg.Limits.CodeTTL)
	s.mail(ctx, acc.Email, subject, body)
	return ResendResult{Status: Sent, Email: acc.Email}, nil
}

// ---------------------------------------------------------------- sign-in

type SignInStatus int

const (
	SignedIn SignInStatus = iota
	InvalidCredentials
	SignInThrottled
	SignInBusy
)

type SignInResult struct {
	Status     SignInStatus
	Token      string
	Account    Account
	RetryAfter time.Duration
}

// SignIn checks a password and opens a session. login is a username, or the
// confirmed address of the account when it contains an '@'. Unknown logins, wrong
// passwords and accounts without a password all answer the same, count the same
// and cost one hash.
func (s *Service) SignIn(ctx context.Context, ip, login, password string) (SignInResult, error) {
	login = strings.TrimSpace(login)
	key := strings.ToLower(login)
	if d, ok := s.signIns.allow(key, ip); !ok {
		return SignInResult{Status: SignInThrottled, RetryAfter: d}, nil
	}
	password = normalisePassword(password)

	var (
		acc   store.Account
		found bool
		err   error
	)
	if strings.Contains(login, "@") {
		acc, err = s.q.GetConfirmedAccountByEmail(ctx, login)
	} else {
		acc, err = s.q.GetAccountByUsername(ctx, login)
	}
	switch {
	case err == nil:
		found = true
	case !errors.Is(err, pgx.ErrNoRows):
		return SignInResult{}, err
	}

	stored := ""
	if found {
		stored = acc.PasswordHash.String
	}
	ok, rehash, err := s.hash.Verify(ctx, stored, password)
	switch {
	case errors.Is(err, ErrBusy):
		return SignInResult{Status: SignInBusy, RetryAfter: time.Second}, nil
	case err != nil:
		return SignInResult{}, err
	case !ok:
		s.signIns.failure(key, ip)
		return SignInResult{Status: InvalidCredentials}, nil
	}
	s.signIns.success(key)
	if rehash || acc.PasswordPepperID != currentPepperID {
		s.rehash(ctx, acc, password)
	}

	token, err := s.openSession(ctx, acc.ID, s.kind(ctx))
	if err != nil {
		return SignInResult{}, err
	}
	return SignInResult{Status: SignedIn, Token: token, Account: toAccount(acc)}, nil
}

// rehash upgrades a stored hash after a successful check. Best effort: the
// update applies only if the hash is still the one that was checked.
func (s *Service) rehash(ctx context.Context, acc store.Account, password string) {
	phc, err := s.hash.Hash(ctx, password)
	if err == nil {
		_, err = s.q.RehashPassword(ctx, store.RehashPasswordParams{
			ID: acc.ID, OldHash: acc.PasswordHash, NewHash: pgtype.Text{String: phc, Valid: true}, NewPepperID: currentPepperID,
		})
	}
	if err != nil {
		s.cfg.Log.Warn("rehash skipped", "error", err)
	}
}

func (s *Service) kind(ctx context.Context) SessionKind {
	if s.cfg.KindOf != nil {
		if k := s.cfg.KindOf(ctx); k == Android {
			return Android
		}
	}
	return Web
}

// ---------------------------------------------------------------- sessions

// Principal is who a request acts as.
type Principal struct {
	Account         Account
	SessionID       int64
	Kind            SessionKind
	AuthenticatedAt time.Time
}

// ErrUnauthenticated: no session, or one that expired or was revoked.
var ErrUnauthenticated = errors.New("accounts: not signed in")

// ErrUnconfirmed: the account has not confirmed its address yet.
var ErrUnconfirmed = errors.New("accounts: address not confirmed")

func verifier(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s *Service) openSession(ctx context.Context, accountID int64, kind SessionKind) (string, error) {
	var raw [32]byte // 256 random bits
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])
	now := s.cfg.Now()
	max := s.cfg.Limits.WebMax
	if kind == Android {
		max = s.cfg.Limits.AppMax
	}
	_, err := s.q.CreateSession(ctx, store.CreateSessionParams{
		AccountID: accountID, Verifier: verifier(token), Kind: string(kind), Now: ts(now), ExpiresAt: ts(now.Add(max)),
	})
	return token, err
}

func (s *Service) idle(kind string) time.Duration {
	if SessionKind(kind) == Android {
		return s.cfg.Limits.AppIdle
	}
	return s.cfg.Limits.WebIdle
}

// Authenticate finds the session of token and counts the request as activity.
// It returns ErrUnauthenticated for anything else: no token, an unknown one, or
// one past its idle or absolute limit.
func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	if token == "" {
		return Principal{}, ErrUnauthenticated
	}
	sess, err := s.q.GetSessionByVerifier(ctx, verifier(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUnauthenticated
	} else if err != nil {
		return Principal{}, err
	}
	now := s.cfg.Now()
	if !now.Before(sess.ExpiresAt.Time) || !now.Before(sess.LastSeenAt.Time.Add(s.idle(sess.Kind))) {
		_ = s.q.DeleteSession(ctx, sess.ID)
		return Principal{}, ErrUnauthenticated
	}
	acc, err := s.q.GetAccount(ctx, sess.AccountID)
	if err != nil {
		return Principal{}, err
	}
	if err := s.q.TouchSession(ctx, store.TouchSessionParams{ID: sess.ID, Now: ts(now)}); err != nil {
		return Principal{}, err
	}
	return Principal{
		Account: toAccount(acc), SessionID: sess.ID, Kind: SessionKind(sess.Kind), AuthenticatedAt: sess.AuthenticatedAt.Time,
	}, nil
}

// RequireConfirmed is the guard for what an unconfirmed account may not do:
// create or enable a workflow, connect a service.
func RequireConfirmed(p Principal) error {
	if !p.Account.EmailConfirmed {
		return ErrUnconfirmed
	}
	return nil
}

// SignOut revokes the session of token. An unknown token is not an error.
func (s *Service) SignOut(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	sess, err := s.q.GetSessionByVerifier(ctx, verifier(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	return s.q.DeleteSession(ctx, sess.ID)
}

// RevokeOthers ends every session of the account but the current one. A
// password change and an unlinked identity call it.
func (s *Service) RevokeOthers(ctx context.Context, p Principal) error {
	_, err := s.q.DeleteSessionsOfAccountExcept(ctx, store.DeleteSessionsOfAccountExceptParams{AccountID: p.Account.ID, KeepID: p.SessionID})
	return err
}

// ---------------------------------------------------------------- upkeep

// Sweep deletes the accounts left unconfirmed for too long and the sessions
// that can no longer be used.
func (s *Service) Sweep(ctx context.Context) error {
	now := s.cfg.Now()
	l := s.cfg.Limits
	if _, err := s.q.DeleteStaleUnconfirmedAccounts(ctx, ts(now.Add(-l.UnconfirmedTTL))); err != nil {
		return err
	}
	_, err := s.q.DeleteDeadSessions(ctx, store.DeleteDeadSessionsParams{
		Now: ts(now), WebIdleCutoff: ts(now.Add(-l.WebIdle)), AndroidIdleCutoff: ts(now.Add(-l.AppIdle)),
	})
	return err
}

// RunUpkeep calls Sweep every interval until ctx ends.
func (s *Service) RunUpkeep(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if err := s.Sweep(ctx); err != nil {
				s.cfg.Log.Error("upkeep failed", "error", err)
			}
		}
	}
}
