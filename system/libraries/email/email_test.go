package email

import (
	"bufio"
	"errors"
	htmlTemplate "html/template"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestBuildMIMETemplateAttachmentsAndSecurity(t *testing.T) {
	tpl := htmlTemplate.Must(htmlTemplate.New("welcome").Parse(`<h1>Hello {{.Name}}</h1>`))

	attPath := filepath.Join(t.TempDir(), "invoice.txt")
	if err := os.WriteFile(attPath, []byte("Invoice #42"), 0o644); err != nil {
		t.Fatal(err)
	}

	msg := Message{
		To:      []string{"Alice <alice@example.com>"},
		CC:      []string{"cc@example.com"},
		BCC:     []string{"audit@example.com"},
		Subject: "Selamat Datang 🚀",
		Text:    "Hello Alice",
	}
	if err := msg.SetHTMLTemplate(tpl, "welcome", map[string]string{"Name": "Alice"}); err != nil {
		t.Fatalf("SetHTMLTemplate failed: %v", err)
	}
	if err := msg.AttachFile(attPath); err != nil {
		t.Fatalf("AttachFile failed: %v", err)
	}

	mock := NewMemory("GoIgniter <noreply@example.com>")
	if err := mock.Send(msg); err != nil {
		t.Fatalf("MemoryMailer.Send failed: %v", err)
	}

	if mock.Count() != 1 {
		t.Fatalf("Count = %d, want 1", mock.Count())
	}
	raw := string(mock.LastRaw())
	if strings.Contains(strings.ToLower(raw), "audit@example.com") {
		t.Errorf("BCC address must NOT appear in MIME headers:\n%s", raw)
	}
	if !strings.Contains(raw, "multipart/mixed") || !strings.Contains(raw, "multipart/alternative") {
		t.Errorf("expected multipart/mixed + multipart/alternative in:\n%s", raw)
	}
	if !strings.Contains(raw, "<h1>Hello Alice</h1>") || !strings.Contains(raw, "invoice.txt") {
		t.Errorf("expected rendered template & attachment in:\n%s", raw)
	}

	// Verify envelope includes BCC recipient
	envFrom, rcpts, _, err := BuildMIME(msg, "noreply@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if envFrom != "noreply@example.com" || len(rcpts) != 3 {
		t.Errorf("envFrom=%q rcpts=%v", envFrom, rcpts)
	}

	// Header injection protection
	injected := Message{
		From:    "noreply@example.com",
		To:      []string{"victim@example.com\r\nBcc: attacker@evil.com"},
		Subject: "Test",
		Text:    "Hi",
	}
	if err := mock.Send(injected); !errors.Is(err, ErrHeaderInjection) {
		t.Errorf("expected ErrHeaderInjection, got %v", err)
	}
}

func TestSMTPMailerAgainstLocalMockServer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	receivedCh := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		reader := bufio.NewReader(conn)
		writeLine := func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }

		writeLine("220 localhost ESMTP mock")
		var dataBuf strings.Builder
		inData := false

		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			trimmed := strings.TrimRight(line, "\r\n")
			if inData {
				if trimmed == "." {
					inData = false
					writeLine("250 OK queued")
					continue
				}
				dataBuf.WriteString(line)
				continue
			}

			upper := strings.ToUpper(trimmed)
			switch {
			case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
				writeLine("250-localhost")
				writeLine("250 SIZE 10240000")
			case strings.HasPrefix(upper, "MAIL FROM:"):
				writeLine("250 OK")
			case strings.HasPrefix(upper, "RCPT TO:"):
				writeLine("250 OK")
			case upper == "DATA":
				inData = true
				writeLine("354 End data with <CR><LF>.<CR><LF>")
			case upper == "QUIT":
				writeLine("221 Bye")
				receivedCh <- dataBuf.String()
				return
			default:
				writeLine("250 OK")
			}
		}
	}()

	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)

	mailer := NewSMTP(SMTPConfig{
		Host:     host,
		Port:     port,
		From:     "noreply@goigniter.test",
		FromName: "GoIgniter Bot",
		Timeout:  5 * time.Second,
	})

	err = mailer.Send(Message{
		To:      []string{"user@goigniter.test"},
		Subject: "Password Reset",
		Text:    "Reset code: 123456",
	})
	if err != nil {
		t.Fatalf("SMTPMailer.Send failed: %v", err)
	}

	gotData := <-receivedCh
	if !strings.Contains(gotData, "Reset code: 123456") || !strings.Contains(gotData, "GoIgniter Bot") {
		t.Errorf("unexpected SMTP DATA payload:\n%s", gotData)
	}
}
