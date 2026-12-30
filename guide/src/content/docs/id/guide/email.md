---
title: Email (SMTP)
description: Mengirim email teks, template HTML, dan lampiran lewat SMTP serta pengujian dengan MemoryMailer di Goigniter.
sidebar:
  badge:
    text: Baru
    variant: tip
---

Goigniter menyertakan library email tanpa dependency eksternal (`system/libraries/email`) dengan interface `Mailer`, driver `SMTPMailer` pure-Go (mendukung STARTTLS & implicit TLS port 465, `CC`/`BCC`, template HTML, lampiran file, dan proteksi header injection), serta `MemoryMailer` untuk unit testing cepat.

## Konfigurasi lewat `.env`

Atur variabel `MAIL_*` di `.env` lalu buat instance mailer menggunakan `email.NewSMTPFromConfig(cfg)`:

```bash
MAIL_HOST=smtp.example.com
MAIL_PORT=587
MAIL_USERNAME=apikey
MAIL_PASSWORD=rahasia
MAIL_FROM=noreply@example.com
MAIL_FROM_NAME="Aplikasi GoIgniter"
MAIL_TLS=false      # true untuk port 465 implicit TLS; port 587 otomatis negosiasi STARTTLS
MAIL_TIMEOUT=15s
```

```go
import "github.com/semutdev/goigniter/system/libraries/email"

mailer := email.NewSMTPFromConfig(cfg)
```

## Mengirim Teks, HTML & Lampiran File

```go
msg := email.Message{
	To:      []string{"Jane Doe <jane@example.com>"},
	CC:      []string{"team@example.com"},
	BCC:     []string{"audit@example.com"},
	ReplyTo: "support@example.com",
	Subject: "Bukti Pesanan #1084",
	Text:    "Terima kasih atas pesanan #1084!",
	HTML:    "<h1>Terima kasih!</h1><p>Pesanan <strong>#1084</strong> sudah dikonfirmasi.</p>",
}

// Lampiran opsional (dari file di disk atau byte di memori)
if err := msg.AttachFile("./storage/invoices/inv-1084.pdf"); err != nil {
	return err
}
msg.AttachBytes("ringkasan.csv", "text/csv", []byte("item,qty\nKopi,2\n"))

if err := mailer.Send(msg); err != nil {
	return err
}
```

### Merender Body dari `html/template` Go

Gunakan `msg.SetHTMLTemplate(tpl, name, data)` untuk merender template HTML Go langsung ke `msg.HTML`:

```go
tpl := template.Must(template.ParseFiles("./application/views/emails/reset_password.html"))

msg := email.Message{
	To:      []string{user.Email},
	Subject: "Reset Password Akun Kamu",
	Text:    "Link reset: " + resetURL,
}
if err := msg.SetHTMLTemplate(tpl, "reset_password.html", core.Map{
	"Name":     user.FullName(),
	"ResetURL": resetURL,
}); err != nil {
	return err
}
```

## Unit Testing dengan `MemoryMailer`

Gunakan interface `email.Mailer` pada service aplikasimu dan suntikkan `email.NewMemory()` saat testing — seluruh validasi alamat & struktur MIME tetap dijalankan tanpa perlu server SMTP:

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

Lanjut ke [Agentic Migration](/id/guide/11-agentic) untuk migrasi aplikasi CodeIgniter 3 ke Goigniter dengan bantuan AI.
