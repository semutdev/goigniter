// Package email provides an interface-driven email library with a pure-Go SMTP driver,
// MIME multipart/attachment builder, HTML template rendering, and an in-memory mock mailer for testing.
package email

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	htmlTemplate "html/template"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/http"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Common validation errors returned before sending an email.
var (
	ErrMissingFrom       = errors.New("email: sender (From) address is required")
	ErrMissingRecipients = errors.New("email: at least one recipient (To, CC, or BCC) is required")
	ErrEmptyBody         = errors.New("email: message must contain Text, HTML, or Attachments")
	ErrHeaderInjection   = errors.New("email: CR/LF characters are not allowed in headers or addresses")
)

// Mailer sends email messages.
type Mailer interface {
	Send(msg Message) error
}

// Attachment represents a file attached to an email Message.
type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

// Message describes an outgoing email.
type Message struct {
	From        string
	ReplyTo     string
	To          []string
	CC          []string
	BCC         []string
	Subject     string
	Text        string
	HTML        string
	Headers     map[string]string
	Attachments []Attachment
}

// AttachBytes appends an in-memory attachment to m.
func (m *Message) AttachBytes(filename, contentType string, data []byte) {
	if contentType == "" {
		contentType = detectMIME(filename, data)
	}
	m.Attachments = append(m.Attachments, Attachment{
		Filename:    filepath.Base(filename),
		ContentType: contentType,
		Data:        data,
	})
}

// AttachFile reads filePath from disk and attaches it to m.
func (m *Message) AttachFile(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("email: read attachment %s: %w", filePath, err)
	}
	name := filepath.Base(filePath)
	m.AttachBytes(name, detectMIME(name, data), data)
	return nil
}

// SetHTMLTemplate renders the named Go html/template with data into m.HTML.
func (m *Message) SetHTMLTemplate(tpl *htmlTemplate.Template, name string, data any) error {
	if tpl == nil {
		return errors.New("email: template is nil")
	}
	var buf bytes.Buffer
	var err error
	if name == "" {
		err = tpl.Execute(&buf, data)
	} else {
		err = tpl.ExecuteTemplate(&buf, name, data)
	}
	if err != nil {
		return fmt.Errorf("email: execute template %q: %w", name, err)
	}
	m.HTML = buf.String()
	return nil
}

// BuildMIME validates msg and builds the SMTP envelope sender, deduplicated envelope
// recipient list (including BCC), and RFC 5322 / MIME message payload (excluding BCC headers).
func BuildMIME(msg Message, defaultFrom string) (envelopeFrom string, recipients []string, raw []byte, err error) {
	fromRaw := strings.TrimSpace(msg.From)
	if fromRaw == "" {
		fromRaw = strings.TrimSpace(defaultFrom)
	}
	if fromRaw == "" {
		return "", nil, nil, ErrMissingFrom
	}
	if hasCRLF(fromRaw) || hasCRLF(msg.ReplyTo) || hasCRLF(msg.Subject) {
		return "", nil, nil, ErrHeaderInjection
	}

	fromAddr, err := mail.ParseAddress(fromRaw)
	if err != nil {
		return "", nil, nil, fmt.Errorf("email: invalid From %q: %w", fromRaw, err)
	}
	envelopeFrom = fromAddr.Address

	seenRcpt := make(map[string]bool)
	addAddrList := func(list []string) ([]string, error) {
		formatted := make([]string, 0, len(list))
		for _, item := range list {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			if hasCRLF(item) {
				return nil, ErrHeaderInjection
			}
			parsed, err := mail.ParseAddress(item)
			if err != nil {
				return nil, fmt.Errorf("email: invalid recipient %q: %w", item, err)
			}
			formatted = append(formatted, parsed.String())
			lowerAddr := strings.ToLower(parsed.Address)
			if !seenRcpt[lowerAddr] {
				seenRcpt[lowerAddr] = true
				recipients = append(recipients, parsed.Address)
			}
		}
		return formatted, nil
	}

	toHeaders, err := addAddrList(msg.To)
	if err != nil {
		return "", nil, nil, err
	}
	ccHeaders, err := addAddrList(msg.CC)
	if err != nil {
		return "", nil, nil, err
	}
	if _, err := addAddrList(msg.BCC); err != nil {
		return "", nil, nil, err
	}
	if len(recipients) == 0 {
		return "", nil, nil, ErrMissingRecipients
	}
	if msg.Text == "" && msg.HTML == "" && len(msg.Attachments) == 0 {
		return "", nil, nil, ErrEmptyBody
	}

	var buf bytes.Buffer
	writeHeader := func(k, v string) {
		buf.WriteString(k)
		buf.WriteString(": ")
		buf.WriteString(v)
		buf.WriteString("\r\n")
	}

	writeHeader("From", fromAddr.String())
	if len(toHeaders) > 0 {
		writeHeader("To", strings.Join(toHeaders, ", "))
	}
	if len(ccHeaders) > 0 {
		writeHeader("Cc", strings.Join(ccHeaders, ", "))
	}
	if strings.TrimSpace(msg.ReplyTo) != "" {
		rt, err := mail.ParseAddress(strings.TrimSpace(msg.ReplyTo))
		if err != nil {
			return "", nil, nil, fmt.Errorf("email: invalid ReplyTo %q: %w", msg.ReplyTo, err)
		}
		writeHeader("Reply-To", rt.String())
	}
	writeHeader("Subject", mime.QEncoding.Encode("utf-8", msg.Subject))
	writeHeader("Date", time.Now().UTC().Format(time.RFC1123Z))
	writeHeader("MIME-Version", "1.0")

	for k, v := range msg.Headers {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		if hasCRLF(k) || hasCRLF(v) {
			return "", nil, nil, ErrHeaderInjection
		}
		// Prevent overriding critical envelope headers via custom map
		switch strings.ToLower(k) {
		case "from", "to", "cc", "bcc", "subject", "mime-version", "content-type":
			continue
		}
		writeHeader(k, v)
	}

	hasAttachments := len(msg.Attachments) > 0
	mixedBoundary := randomBoundary("mixed")
	altBoundary := randomBoundary("alt")

	if hasAttachments {
		writeHeader("Content-Type", fmt.Sprintf(`multipart/mixed; boundary="%s"`, mixedBoundary))
		buf.WriteString("\r\n")
		buf.WriteString("--" + mixedBoundary + "\r\n")
		writeBodyEntity(&buf, msg.Text, msg.HTML, altBoundary, true)

		for _, att := range msg.Attachments {
			if hasCRLF(att.Filename) || hasCRLF(att.ContentType) {
				return "", nil, nil, ErrHeaderInjection
			}
			ct := att.ContentType
			if ct == "" {
				ct = "application/octet-stream"
			}
			safeName := mime.QEncoding.Encode("utf-8", filepath.Base(att.Filename))
			buf.WriteString("--" + mixedBoundary + "\r\n")
			buf.WriteString(fmt.Sprintf("Content-Type: %s; name=%q\r\n", ct, safeName))
			buf.WriteString("Content-Transfer-Encoding: base64\r\n")
			buf.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=%q\r\n\r\n", safeName))
			writeBase64Lines(&buf, att.Data)
		}
		buf.WriteString("--" + mixedBoundary + "--\r\n")
	} else {
		writeBodyEntity(&buf, msg.Text, msg.HTML, altBoundary, false)
	}

	return envelopeFrom, recipients, buf.Bytes(), nil
}

func writeBodyEntity(w *bytes.Buffer, textBody, htmlBody, altBoundary string, asPart bool) {
	switch {
	case textBody != "" && htmlBody != "":
		w.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=%q\r\n\r\n", altBoundary))

		w.WriteString("--" + altBoundary + "\r\n")
		w.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
		w.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
		writeQuotedPrintable(w, textBody)
		w.WriteString("\r\n")

		w.WriteString("--" + altBoundary + "\r\n")
		w.WriteString("Content-Type: text/html; charset=\"utf-8\"\r\n")
		w.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
		writeQuotedPrintable(w, htmlBody)
		w.WriteString("\r\n")

		w.WriteString("--" + altBoundary + "--\r\n")

	case htmlBody != "":
		w.WriteString("Content-Type: text/html; charset=\"utf-8\"\r\n")
		w.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
		writeQuotedPrintable(w, htmlBody)
		if asPart {
			w.WriteString("\r\n")
		}

	default:
		w.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
		w.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
		writeQuotedPrintable(w, textBody)
		if asPart {
			w.WriteString("\r\n")
		}
	}
}

func writeQuotedPrintable(w io.Writer, s string) {
	qp := quotedprintable.NewWriter(w)
	_, _ = qp.Write([]byte(s))
	_ = qp.Close()
}

func writeBase64Lines(w *bytes.Buffer, data []byte) {
	encoded := base64.StdEncoding.EncodeToString(data)
	const lineLen = 76
	for i := 0; i < len(encoded); i += lineLen {
		end := i + lineLen
		if end > len(encoded) {
			end = len(encoded)
		}
		w.WriteString(encoded[i:end])
		w.WriteString("\r\n")
	}
}

func randomBoundary(prefix string) string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "goigniter_" + prefix + "_" + hex.EncodeToString(b)
}

func detectMIME(filename string, data []byte) string {
	if ext := filepath.Ext(filename); ext != "" {
		if t := mime.TypeByExtension(ext); t != "" {
			return t
		}
	}
	if len(data) > 0 {
		return http.DetectContentType(data)
	}
	return "application/octet-stream"
}

func hasCRLF(s string) bool {
	return strings.ContainsAny(s, "\r\n")
}
