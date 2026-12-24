package service

import (
	"context"
	"errors"
	"io"
	"time"
)

var (
	ErrCodeNotFound           = errors.New("verification code not found")
	ErrCodeMismatch           = errors.New("verification code mismatch")
	ErrPasswordResetQueueFull = errors.New("password reset queue is full")
)

type CheckedCode struct {
	Metadata map[string]string
	TTL      time.Duration
}

// CodeStore keeps one short-lived code per key; a successful check consumes it atomically.
type CodeStore interface {
	Save(ctx context.Context, key, code string, metadata map[string]string, ttl time.Duration) error
	Check(ctx context.Context, key, code string, maxAttempts int) (CheckedCode, error)
	Restore(ctx context.Context, key, code string, metadata map[string]string, ttl time.Duration) error
	Delete(ctx context.Context, key, code string) error
}

// RateLimiter allows at most limit calls for a key in each fixed window; Check does not consume quota.
type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
	Check(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

// Claims is a RateLimiter whose claim on a key can be given back.
type Claims interface {
	RateLimiter
	Release(ctx context.Context, key string) error
}

// LoginRateLimiter reserves e-mail/IP and IP-independent e-mail budgets in one atomic operation.
type LoginRateLimiter interface {
	Claims
	AllowLogin(ctx context.Context, email, clientIP string, pairLimit, emailLimit int, window time.Duration) (bool, error)
	ReleaseLogin(ctx context.Context, email, clientIP string) error
}

type PasswordResetDelivery struct {
	ID       string
	Email    string
	Attempts int
	Token    string
}

// PasswordResetQueue keeps Auth-owned forgot-password jobs durable until acknowledged.
type PasswordResetQueue interface {
	Enqueue(ctx context.Context, email string) error
	Dequeue(ctx context.Context) (*PasswordResetDelivery, error)
	Acknowledge(ctx context.Context, delivery PasswordResetDelivery) error
	Release(ctx context.Context, delivery PasswordResetDelivery, failed bool) error
}

type EmailMessage struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type Mailer interface {
	Send(ctx context.Context, message EmailMessage) error
}

type EmailDelivery struct {
	Message  EmailMessage
	Attempts int
	Token    string
}

// EmailQueue keeps processing entries durable until acknowledged; RateLimiter is fleet-wide in Redis.
type EmailQueue interface {
	RateLimiter
	Enqueue(ctx context.Context, messages ...EmailMessage) error
	Dequeue(ctx context.Context, max int) ([]EmailDelivery, error)
	Acknowledge(ctx context.Context, delivery EmailDelivery) error
	Release(ctx context.Context, delivery EmailDelivery, failed bool) error
}

type Publisher interface {
	Publish(ctx context.Context, channel string, payload []byte) error
}

type Subscriber interface {
	Subscribe(ctx context.Context, channel string) (<-chan []byte, error)
}

type ObjectStore interface {
	Put(ctx context.Context, key, contentType string, body io.Reader, size int64) error
	Delete(ctx context.Context, key string) error
}
