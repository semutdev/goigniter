package email

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/semutdev/goigniter/system/core"
)

// SMTPConfig holds connection and authentication parameters for SMTPMailer.
type SMTPConfig struct {
	Host               string
	Port               int
	Username           string
	Password           string
	From               string
	FromName           string
	Timeout            time.Duration
	ImplicitTLS        bool // true for port 465 SMTPS; otherwise STARTTLS is negotiated when advertised
	InsecureSkipVerify bool
}

// SMTPMailer delivers email messages over SMTP / SMTPS.
type SMTPMailer struct {
	cfg SMTPConfig
}

// NewSMTP creates a new SMTPMailer from cfg.
func NewSMTP(cfg SMTPConfig) *SMTPMailer {
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.Port <= 0 {
		cfg.Port = 587
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	if cfg.Port == 465 {
		cfg.ImplicitTLS = true
	}
	return &SMTPMailer{cfg: cfg}
}

// NewSMTPFromConfig creates an SMTPMailer configured from core.Config environment keys:
// MAIL_HOST, MAIL_PORT, MAIL_USERNAME, MAIL_PASSWORD, MAIL_FROM, MAIL_FROM_NAME, MAIL_TLS, MAIL_TIMEOUT.
func NewSMTPFromConfig(appCfg *core.Config) *SMTPMailer {
	if appCfg == nil {
		appCfg = core.DefaultConfig()
	}
	port := appCfg.Int("MAIL_PORT", 587)
	return NewSMTP(SMTPConfig{
		Host:        appCfg.String("MAIL_HOST", "127.0.0.1"),
		Port:        port,
		Username:    appCfg.String("MAIL_USERNAME"),
		Password:    appCfg.String("MAIL_PASSWORD"),
		From:        appCfg.String("MAIL_FROM"),
		FromName:    appCfg.String("MAIL_FROM_NAME"),
		Timeout:     appCfg.Duration("MAIL_TIMEOUT", 15*time.Second),
		ImplicitTLS: appCfg.Bool("MAIL_TLS", port == 465),
	})
}

func (s *SMTPMailer) defaultFromHeader() string {
	addr := strings.TrimSpace(s.cfg.From)
	if addr == "" {
		return ""
	}
	if strings.TrimSpace(s.cfg.FromName) != "" && !strings.Contains(addr, "<") {
		ma := mail.Address{Name: strings.TrimSpace(s.cfg.FromName), Address: addr}
		return ma.String()
	}
	return addr
}

// Send delivers msg via the configured SMTP server.
func (s *SMTPMailer) Send(msg Message) error {
	envFrom, rcpts, raw, err := BuildMIME(msg, s.defaultFromHeader())
	if err != nil {
		return err
	}

	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	tlsCfg := &tls.Config{
		ServerName:         s.cfg.Host,
		InsecureSkipVerify: s.cfg.InsecureSkipVerify,
	}

	var conn net.Conn
	dialer := &net.Dialer{Timeout: s.cfg.Timeout}
	if s.cfg.ImplicitTLS {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, tlsCfg)
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("email: connect %s: %w", addr, err)
	}
	_ = conn.SetDeadline(time.Now().Add(s.cfg.Timeout))

	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("email: smtp client %s: %w", addr, err)
	}
	defer client.Close()

	if !s.cfg.ImplicitTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(tlsCfg); err != nil {
				return fmt.Errorf("email: starttls: %w", err)
			}
		}
	}

	if s.cfg.Username != "" {
		if ok, _ := client.Extension("AUTH"); ok {
			auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)
			if err := client.Auth(auth); err != nil {
				return fmt.Errorf("email: smtp auth: %w", err)
			}
		}
	}

	if err := client.Mail(envFrom); err != nil {
		return fmt.Errorf("email: MAIL FROM: %w", err)
	}
	for _, rcpt := range rcpts {
		if err := client.Rcpt(rcpt); err != nil {
			return fmt.Errorf("email: RCPT TO %s: %w", rcpt, err)
		}
	}

	wc, err := client.Data()
	if err != nil {
		return fmt.Errorf("email: DATA: %w", err)
	}
	if _, err := wc.Write(raw); err != nil {
		_ = wc.Close()
		return fmt.Errorf("email: write body: %w", err)
	}
	if err := wc.Close(); err != nil {
		return fmt.Errorf("email: finalize DATA: %w", err)
	}

	return client.Quit()
}
