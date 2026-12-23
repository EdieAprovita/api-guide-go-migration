package httpapi

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
)

func TestNewSMTPResetMailerRejectsNonLoopback(t *testing.T) {
	if _, err := NewSMTPResetMailer("mail.example.test:1025", "no-reply@localhost"); err == nil {
		t.Fatal("expected non-loopback SMTP to be rejected")
	}
}

func TestSMTPResetMailerSendsTokenToLoopbackSMTP(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	message := make(chan string, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		fmt.Fprint(conn, "220 localhost ESMTP\r\n")
		inData := false
		var data strings.Builder
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					message <- data.String()
					fmt.Fprint(conn, "250 queued\r\n")
					inData = false
					continue
				}
				data.WriteString(line)
				continue
			}
			switch {
			case strings.HasPrefix(line, "EHLO "), strings.HasPrefix(line, "HELO "):
				fmt.Fprint(conn, "250 localhost\r\n")
			case strings.HasPrefix(line, "MAIL FROM:"), strings.HasPrefix(line, "RCPT TO:"):
				fmt.Fprint(conn, "250 ok\r\n")
			case strings.HasPrefix(line, "DATA"):
				fmt.Fprint(conn, "354 end with dot\r\n")
				inData = true
			case strings.HasPrefix(line, "QUIT"):
				fmt.Fprint(conn, "221 bye\r\n")
				return
			default:
				fmt.Fprint(conn, "250 ok\r\n")
			}
		}
	}()

	mailer, err := NewSMTPResetMailer(listener.Addr().String(), "no-reply@localhost")
	if err != nil {
		t.Fatal(err)
	}
	if err := mailer.SendPasswordReset(context.Background(), "user@example.test", "single-use-reset-token"); err != nil {
		t.Fatal(err)
	}
	got := <-message
	if !strings.Contains(got, "To: user@example.test") || !strings.Contains(got, "single-use-reset-token") {
		t.Fatalf("SMTP message missing recipient or token: %q", got)
	}
}
