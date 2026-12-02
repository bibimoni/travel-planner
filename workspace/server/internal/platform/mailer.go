package platform

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/bibimoni/travel-planner/workspace/server/internal/service"
)

type SMTPConfig struct {
	Host        string
	Port        int
	From        string
	DialTimeout time.Duration
	IOTimeout   time.Duration
	Username    string
	Password    string
}

type smtpMailer struct{ config SMTPConfig }

func NewSMTPMailer(config SMTPConfig) service.Mailer {
	return &smtpMailer{config: config}
}

func (m *smtpMailer) Send(ctx context.Context, message service.EmailMessage) error {
	from, err := mail.ParseAddress(m.config.From)
	if err != nil {
		return fmt.Errorf("parse sender: %w", err)
	}
	to, err := mail.ParseAddress(message.To)
	if err != nil {
		return fmt.Errorf("parse recipient: %w", err)
	}
	if strings.ContainsAny(message.Subject, "\r\n") {
		return fmt.Errorf("email subject contains a newline")
	}

	addr := net.JoinHostPort(m.config.Host, fmt.Sprint(m.config.Port))
	conn, err := (&net.Dialer{Timeout: m.config.DialTimeout}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("connect SMTP: %w", err)
	}
	deadline := time.Now().Add(m.config.IOTimeout)
	if at, ok := ctx.Deadline(); ok && at.Before(deadline) {
		deadline = at
	}
	if err := conn.SetDeadline(deadline); err != nil {
		_ = conn.Close()
		return fmt.Errorf("set SMTP deadline: %w", err)
	}
	client, err := smtp.NewClient(conn, m.config.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("start SMTP: %w", err)
	}
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		if err := client.StartTLS(&tls.Config{ServerName: m.config.Host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("start SMTP TLS: %w", err)
		}
	}
	if m.config.Username != "" {
		if ok, _ := client.Extension("AUTH"); !ok {
			return fmt.Errorf("SMTP server does not support authentication")
		}
		if err := client.Auth(smtp.PlainAuth("", m.config.Username, m.config.Password, m.config.Host)); err != nil {
			return fmt.Errorf("authenticate SMTP: %w", err)
		}
	}
	if err := client.Mail(from.Address); err != nil {
		return fmt.Errorf("SMTP sender: %w", err)
	}
	if err := client.Rcpt(to.Address); err != nil {
		return fmt.Errorf("SMTP recipient: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("start SMTP message: %w", err)
	}
	body := strings.ReplaceAll(message.Body, "\r\n", "\n")
	body = strings.ReplaceAll(body, "\r", "\n")
	body = strings.ReplaceAll(body, "\n", "\r\n")
	headers := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n",
		from.String(), (&mail.Address{Address: to.Address}).String(), mime.QEncoding.Encode("utf-8", message.Subject))
	if _, err := io.WriteString(writer, headers+body); err != nil {
		_ = writer.Close()
		return fmt.Errorf("write SMTP message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("finish SMTP message: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("quit SMTP: %w", err)
	}
	return nil
}

// MemoryMailer captures messages for assertions in tests.
type MemoryMailer struct {
	mu          sync.Mutex
	messages    []service.EmailMessage
	err         error
	sendStarted chan<- struct{}
	sendRelease <-chan struct{}
}

func NewMemoryMailer() *MemoryMailer {
	return &MemoryMailer{}
}

func (m *MemoryMailer) Send(ctx context.Context, message service.EmailMessage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	err, started, release := m.err, m.sendStarted, m.sendRelease
	m.mu.Unlock()
	if err != nil {
		return err
	}
	if started != nil {
		select {
		case started <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if release != nil {
		select {
		case <-release:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, message)
	return nil
}

func (m *MemoryMailer) SetSendBarrier(started chan<- struct{}, release <-chan struct{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sendStarted, m.sendRelease = started, release
}

func (m *MemoryMailer) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.err = err
}

func (m *MemoryMailer) Messages() []service.EmailMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]service.EmailMessage(nil), m.messages...)
}
