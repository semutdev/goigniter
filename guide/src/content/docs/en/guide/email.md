---
title: Email (SMTP)
description: Send plain-text, HTML template, and attachment emails over SMTP and test with MemoryMailer in Goigniter.
sidebar:
  badge:
    text: New
    variant: tip
---

Goigniter includes a zero-dependency email library (`system/libraries/email`) featuring a `Mailer` interface, a pure-Go `SMTPMailer` (STARTTLS & implicit TLS/465, `CC`/`BCC`, HTML templates, file attachments, header-injection protection), and an in-memory `MemoryMailer` for fast unit tests.

## Configuration via `.env`

Configure `MAIL_*` variables in `.env` and construct the mailer with `email.NewSMTPFromConfig(cfg)`:

```bash
MAIL_HOST=smtp.example.com
MAIL_PORT=587
MAIL_USERNAME=apikey
MAIL_PASSWORD=secret
MAIL_FROM=noreply@example.com
MAIL_FROM_NAME="My GoIgniter App"
MAIL_TLS=false      # true for port 465 implicit TLS; port 587 negotiates STARTTLS automatically
MAIL_TIMEOUT=15s
```

```go
import "github.com/semutdev/goigniter/system/libraries/email"

mailer := email.NewSMTPFromConfig(cfg)
```

## Sending Plain Text, HTML & Attachments

```go
msg := email.Message{
	To:      []string{"Jane Doe <jane@example.com>"},
	CC:      []string{"team@example.com"},
	BCC:     []string{"audit@example.com"},
	ReplyTo: "support@example.com",
	Subject: "Your Order #1084 Receipt",
	Text:    "Thank you for your order #1084!",
	HTML:    "<h1>Thank you!</h1><p>Your order <strong>#1084</strong> is confirmed.</p>",
}

// Optional attachments (from disk or in-memory bytes)
if err := msg.AttachFile("./storage/invoices/inv-1084.pdf"); err != nil {
	return err
}
msg.AttachBytes("summary.csv", "text/csv", []byte("item,qty\nCoffee,2\n"))

if err := mailer.Send(msg); err != nil {
	return err
}
```

### Rendering Go `html/template` Bodies

Use `msg.SetHTMLTemplate(tpl, name, data)` to render a Go `html/template` directly into `msg.HTML`:

```go
tpl := template.Must(template.ParseFiles("./application/views/emails/reset_password.html"))

msg := email.Message{
	To:      []string{user.Email},
	Subject: "Reset Your Password",
	Text:    "Reset link: " + resetURL,
}
if err := msg.SetHTMLTemplate(tpl, "reset_password.html", core.Map{
	"Name":     user.FullName(),
	"ResetURL": resetURL,
}); err != nil {
	return err
}
```

## Unit Testing with `MemoryMailer`

Program against the `email.Mailer` interface and inject `email.NewMemory()` in tests — it runs full RFC/MIME validation without making network connections:

```go
func TestForgotPasswordSendsEmail(t *testing.T) {
	mockMailer := email.NewMemory("noreply@example.com")
	svc := NewAuthService(mockMailer)

	if err := svc.SendResetLink("alice@example.com"); err != nil {
		t.Fatal(err)
	}

	if mockMailer.Count() != 1 {
		t.Fatalf("expected 1 email, got %d", mockMailer.Count())
	}
	sent, _ := mockMailer.Last()
	if sent.To[0] != "alice@example.com" {
		t.Errorf("unexpected recipient: %v", sent.To)
	}
}
```

---

Next: [Agentic Migration](/en/guide/11-agentic) for migrating CodeIgniter 3 applications to Goigniter.
