package accounts

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"sync"
	"time"
)

// Mailer sends one plain-text message.
type Mailer interface {
	Send(ctx context.Context, to, subject, body string) error
}

// SMTPMailer sends over plain SMTP, configured by the environment: no provider
// SDK. net/smtp upgrades the connection with STARTTLS when the server offers
// it, and PlainAuth refuses to send a password over an unencrypted connection
// to anything but localhost, which is where Mailpit listens in development.
type SMTPMailer struct {
	Host     string
	Port     string
	Username string // empty: no authentication
	Password string
	From     string
	Timeout  time.Duration // default 15 s
}

func (m *SMTPMailer) Send(ctx context.Context, to, subject, body string) error {
	if strings.ContainsAny(to+subject+m.From, "\r\n") {
		return errors.New("accounts: line break in a mail header")
	}
	var auth smtp.Auth
	if m.Username != "" {
		auth = smtp.PlainAuth("", m.Username, m.Password, m.Host)
	}
	var id [8]byte
	if _, err := rand.Read(id[:]); err != nil {
		return err
	}
	msg := strings.Join([]string{
		"From: " + m.From,
		"To: " + to,
		"Subject: " + subject,
		"Date: " + time.Now().UTC().Format(time.RFC1123Z),
		"Message-ID: <" + hex.EncodeToString(id[:]) + "@" + m.Host + ">",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"",
		body,
	}, "\r\n")

	timeout := m.Timeout
	if timeout == 0 {
		timeout = 15 * time.Second
	}
	done := make(chan error, 1)
	go func() {
		done <- smtp.SendMail(net.JoinHostPort(m.Host, m.Port), auth, m.From, []string{to}, []byte(msg))
	}()
	select {
	case err := <-done:
		return err
	case <-time.After(timeout):
		return errors.New("accounts: sending mail timed out")
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Message is a mail recorded by a MemoryMailer.
type Message struct{ To, Subject, Body string }

// MemoryMailer keeps what it is asked to send, for tests.
type MemoryMailer struct {
	mu   sync.Mutex
	sent []Message
	Fail error // returned by Send when set
}

func (m *MemoryMailer) Send(_ context.Context, to, subject, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Fail != nil {
		return m.Fail
	}
	m.sent = append(m.sent, Message{to, subject, body})
	return nil
}

// Sent returns a copy of the recorded messages.
func (m *MemoryMailer) Sent() []Message {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Message(nil), m.sent...)
}

func confirmationMail(username, code string, ttl time.Duration) (subject, body string) {
	return "Your AREA confirmation code",
		fmt.Sprintf("Hello %s,\n\nYour AREA confirmation code is %s.\n"+
			"It is valid for %d minutes and can be used once.\n\n"+
			"If you did not create an AREA account, ignore this message.\n",
			username, code, int(ttl.Minutes()))
}

func alreadyRegisteredMail() (subject, body string) {
	return "Your AREA account",
		"Someone, probably you, tried to create an AREA account with this address.\n\n" +
			"An account already uses it, so nothing was created. Sign in instead.\n\n" +
			"If it was not you, ignore this message.\n"
}
