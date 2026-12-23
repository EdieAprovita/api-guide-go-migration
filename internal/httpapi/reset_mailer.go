package httpapi

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"strings"
)

type PasswordResetMailer interface {
	SendPasswordReset(context.Context, string, string) error
}

type resetMailerContextKey struct{}

func WithPasswordResetMailer(next http.Handler, mailer PasswordResetMailer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), resetMailerContextKey{}, mailer)))
	})
}

type SMTPResetMailer struct {
	address string
	host    string
	from    string
}

// NewSMTPResetMailer permits password reset messages only to loopback SMTP.
func NewSMTPResetMailer(address, from string) (*SMTPResetMailer, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return nil, errors.New("reset SMTP address must be host:port")
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if !(strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback()) {
		return nil, errors.New("reset SMTP is restricted to loopback")
	}
	parsed, err := mail.ParseAddress(from)
	if err != nil || parsed.Address != from || strings.ContainsAny(from, "\r\n") {
		return nil, errors.New("reset SMTP sender must be a valid email address")
	}
	return &SMTPResetMailer{address: address, host: host, from: from}, nil
}

func (m *SMTPResetMailer) SendPasswordReset(ctx context.Context, to, token string) error {
	recipient, err := mail.ParseAddress(to)
	if err != nil || recipient.Address != to || strings.ContainsAny(to, "\r\n") || strings.TrimSpace(token) == "" {
		return errors.New("invalid password reset message")
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", m.address)
	if err != nil {
		return err
	}
	defer conn.Close()
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return err
		}
	}
	client, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Mail(m.from); err != nil {
		return err
	}
	if err := client.Rcpt(recipient.Address); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	_, writeErr := writer.Write([]byte("To: " + recipient.Address + "\r\nFrom: " + m.from + "\r\nSubject: Password reset\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nUse this one-time token with PUT /api/v1/users/reset-password: " + token + "\r\n"))
	closeErr := writer.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
