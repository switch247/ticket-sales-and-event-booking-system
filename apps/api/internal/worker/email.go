package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"net/smtp"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// EmailDispatcher defines the interface for asynchronous email tasks.
// Implementations can be in-memory (single instance) or Redis-backed
// (distributed, durable, with retry).
type EmailDispatcher interface {
	DispatchWelcomeEmail(ctx context.Context, email, name string) error
	DispatchPasswordResetEmail(ctx context.Context, email, resetToken string) error
	DispatchTicketSaleEmail(ctx context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, totalAmount string) error
	DispatchRefundEmail(ctx context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, refundAmount, platformFeeKept string) error
	DispatchEventCancelledEmail(ctx context.Context, email, name, eventTitle, eventVenue, eventDate, bookingReference, refundAmount string) error
	Close()
}

// EmailJob represents an asynchronous email delivery task.
type EmailJob struct {
	JobType    string
	Email      string
	Name       string
	ResetToken string
	Attempts   int
	MaxAttempts int

	// Ticket sale fields
	EventTitle       string
	EventVenue       string
	EventDate        string
	TicketNumber     string
	QRToken          string
	BookingReference string
	TotalAmount      string
	PlatformFeeKept  string

	// Refund fields
	RefundAmount string
}

// jobPayload is the JSON serialization of an EmailJob for Redis storage.
type jobPayload struct {
	JobType         string `json:"job_type"`
	Email           string `json:"email"`
	Name            string `json:"name"`
	ResetToken      string `json:"reset_token"`
	Attempts        int    `json:"attempts"`
	MaxAttempts     int    `json:"max_attempts"`
	EventTitle      string `json:"event_title"`
	EventVenue      string `json:"event_venue"`
	EventDate       string `json:"event_date"`
	TicketNumber    string `json:"ticket_number"`
	QRToken         string `json:"qr_token"`
	BookingReference string `json:"booking_reference"`
	TotalAmount     string `json:"total_amount"`
	PlatformFeeKept string `json:"platform_fee_kept"`
	RefundAmount    string `json:"refund_amount"`
}

// ---------------------------------------------------------------------------
// SMTP Dispatcher - sends email directly via SMTP
// ---------------------------------------------------------------------------

// SMTPConfig holds mailer settings.
type SMTPConfig struct {
	Host      string
	Port      int
	User      string
	Password  string
	FromEmail string
	FromName  string
}

// SmtpDispatcher delivers email through an SMTP server.
type SmtpDispatcher struct {
	cfg      SMTPConfig
	from     string
	fromName string
}

// NewSmtpDispatcher builds an SMTP-backed email dispatcher.
func NewSmtpDispatcher(cfg SMTPConfig) *SmtpDispatcher {
	return &SmtpDispatcher{
		cfg:      cfg,
		from:     cfg.FromEmail,
		fromName: cfg.FromName,
	}
}

func (d *SmtpDispatcher) auth() smtp.Auth {
	if d.cfg.User != "" && d.cfg.Password != "" {
		return smtp.PlainAuth("", d.cfg.User, d.cfg.Password, d.cfg.Host)
	}
	return nil
}

func (d *SmtpDispatcher) address() string {
	return fmt.Sprintf("%s:%d", d.cfg.Host, d.cfg.Port)
}

func (d *SmtpDispatcher) fromHeader() string {
	if d.fromName != "" {
		return fmt.Sprintf("%s <%s>", d.fromName, d.from)
	}
	return d.from
}

func (d *SmtpDispatcher) send(to, subject, body string) error {
	toAddr := strings.TrimSpace(to)
	if toAddr == "" {
		return fmt.Errorf("recipient email is required")
	}
	msg := fmt.Sprintf(
		"Subject: %s\r\nTo: %s\r\nFrom: %s\r\nMIME-version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		subject, toAddr, d.fromHeader(), body,
	)
	return smtp.SendMail(d.address(), d.auth(), d.from, []string{toAddr}, []byte(msg))
}

// DispatchWelcomeEmail sends a welcome email via SMTP.
func (d *SmtpDispatcher) DispatchWelcomeEmail(_ context.Context, email, name string) error {
	body := renderWelcomeEmail(name)
	return d.send(email, "Welcome to TicketFlow", body)
}

// DispatchPasswordResetEmail sends a password reset email via SMTP.
func (d *SmtpDispatcher) DispatchPasswordResetEmail(_ context.Context, email, resetToken string) error {
	body := renderPasswordResetEmail(resetToken)
	return d.send(email, "Reset your TicketFlow password", body)
}

// DispatchTicketSaleEmail sends a ticket sale confirmation email via SMTP.
func (d *SmtpDispatcher) DispatchTicketSaleEmail(_ context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, totalAmount string) error {
	body := renderTicketSaleEmail(name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, totalAmount)
	return d.send(email, fmt.Sprintf("Your tickets for %s", eventTitle), body)
}

// DispatchRefundEmail sends a refund confirmation email via SMTP.
func (d *SmtpDispatcher) DispatchRefundEmail(_ context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, refundAmount, platformFeeKept string) error {
	body := renderRefundEmail(name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, refundAmount, platformFeeKept)
	return d.send(email, fmt.Sprintf("Refund processed for %s", eventTitle), body)
}

// DispatchEventCancelledEmail sends an event cancellation and full refund notice via SMTP.
func (d *SmtpDispatcher) DispatchEventCancelledEmail(_ context.Context, email, name, eventTitle, eventVenue, eventDate, bookingReference, refundAmount string) error {
	body := renderEventCancelledEmail(name, eventTitle, eventVenue, eventDate, bookingReference, refundAmount)
	return d.send(email, fmt.Sprintf("Event cancelled: %s", eventTitle), body)
}

// Close is a no-op for SMTP (no persistent connection).
func (d *SmtpDispatcher) Close() {}

// ---------------------------------------------------------------------------
// Redis Queue Dispatcher - durable queue with retry
// ---------------------------------------------------------------------------

// RedisEmailDispatcher pushes email jobs to a Redis list and consumes them
// with BLPOP for reliable, distributed processing with automatic retry.
type RedisEmailDispatcher struct {
	rdb      *redis.Client
	queueKey string
	sender   EmailDispatcher // inner dispatcher that actually sends the email
}

// NewRedisEmailDispatcher creates a Redis-backed email dispatcher.
// Jobs are pushed to a Redis list and consumed with BLPOP.
// The sender parameter is the dispatcher that actually sends the email
// (typically an SmtpDispatcher).
func NewRedisEmailDispatcher(redisURL, queueKey string, sender EmailDispatcher) (*RedisEmailDispatcher, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("invalid redis URL: %w", err)
	}
	rdb := redis.NewClient(opts)

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	d := &RedisEmailDispatcher{
		rdb:      rdb,
		queueKey: queueKey,
		sender:   sender,
	}

	// Start the consumer goroutine
	go d.consume()

	return d, nil
}

func (d *RedisEmailDispatcher) consume() {
	ctx := context.Background()
	for {
		result, err := d.rdb.BLPop(ctx, 0*time.Second, d.queueKey).Result()
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		if len(result) < 2 {
			continue
		}

		var job EmailJob
		if err := json.Unmarshal([]byte(result[1]), &job); err != nil {
			continue
		}

		if d.sender != nil {
			if err := d.dispatchJob(ctx, job); err != nil {
				job.Attempts++
				if job.Attempts < job.MaxAttempts {
					time.AfterFunc(time.Duration(job.Attempts)*time.Second, func() {
						payload, _ := json.Marshal(job)
						_ = d.rdb.RPush(context.Background(), d.queueKey, string(payload)).Err()
					})
				}
			}
		}
	}
}

func (d *RedisEmailDispatcher) dispatchJob(ctx context.Context, job EmailJob) error {
	switch job.JobType {
	case "welcome":
		return d.sender.DispatchWelcomeEmail(ctx, job.Email, job.Name)
	case "password_reset":
		return d.sender.DispatchPasswordResetEmail(ctx, job.Email, job.ResetToken)
	case "ticket_sale":
		return d.sender.DispatchTicketSaleEmail(
			ctx, job.Email, job.Name,
			job.EventTitle, job.EventVenue, job.EventDate,
			job.TicketNumber, job.QRToken,
			job.BookingReference, job.TotalAmount,
		)
	case "refund":
		return d.sender.DispatchRefundEmail(
			ctx, job.Email, job.Name,
			job.EventTitle, job.EventVenue, job.EventDate,
			job.TicketNumber, job.QRToken,
			job.BookingReference, job.TotalAmount, job.PlatformFeeKept,
		)
	case "event_cancelled":
		return d.sender.DispatchEventCancelledEmail(
			ctx, job.Email, job.Name,
			job.EventTitle, job.EventVenue, job.EventDate,
			job.BookingReference, job.TotalAmount,
		)
	default:
		return fmt.Errorf("unknown job type: %s", job.JobType)
	}
}

// DispatchWelcomeEmail pushes a welcome email job to Redis.
func (d *RedisEmailDispatcher) DispatchWelcomeEmail(_ context.Context, email, name string) error {
	payload := jobPayload{
		JobType:      "welcome",
		Email:        email,
		Name:         name,
		MaxAttempts:  5,
	}
	data, _ := json.Marshal(payload)
	return d.rdb.RPush(context.Background(), d.queueKey, string(data)).Err()
}

// DispatchPasswordResetEmail pushes a password reset email job to Redis.
func (d *RedisEmailDispatcher) DispatchPasswordResetEmail(_ context.Context, email, resetToken string) error {
	payload := jobPayload{
		JobType:      "password_reset",
		Email:        email,
		ResetToken:   resetToken,
		MaxAttempts:  5,
	}
	data, _ := json.Marshal(payload)
	return d.rdb.RPush(context.Background(), d.queueKey, string(data)).Err()
}

// DispatchTicketSaleEmail pushes a ticket sale email job to Redis.
func (d *RedisEmailDispatcher) DispatchTicketSaleEmail(_ context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, totalAmount string) error {
	payload := jobPayload{
		JobType:           "ticket_sale",
		Email:             email,
		Name:              name,
		EventTitle:        eventTitle,
		EventVenue:        eventVenue,
		EventDate:         eventDate,
		TicketNumber:      ticketNumber,
		QRToken:           qrToken,
		BookingReference:  bookingReference,
		TotalAmount:       totalAmount,
		MaxAttempts:       5,
	}
	data, _ := json.Marshal(payload)
	return d.rdb.RPush(context.Background(), d.queueKey, string(data)).Err()
}

// DispatchRefundEmail pushes a refund email job to Redis.
func (d *RedisEmailDispatcher) DispatchRefundEmail(_ context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, refundAmount, platformFeeKept string) error {
	payload := jobPayload{
		JobType:           "refund",
		Email:             email,
		Name:              name,
		EventTitle:        eventTitle,
		EventVenue:        eventVenue,
		EventDate:         eventDate,
		TicketNumber:      ticketNumber,
		QRToken:           qrToken,
		BookingReference:  bookingReference,
		TotalAmount:       refundAmount,
		PlatformFeeKept:   platformFeeKept,
		MaxAttempts:       5,
	}
	data, _ := json.Marshal(payload)
	return d.rdb.RPush(context.Background(), d.queueKey, string(data)).Err()
}

// DispatchEventCancelledEmail pushes an event cancellation email job to Redis.
func (d *RedisEmailDispatcher) DispatchEventCancelledEmail(_ context.Context, email, name, eventTitle, eventVenue, eventDate, bookingReference, refundAmount string) error {
	payload := jobPayload{
		JobType:          "event_cancelled",
		Email:            email,
		Name:             name,
		EventTitle:       eventTitle,
		EventVenue:       eventVenue,
		EventDate:        eventDate,
		BookingReference: bookingReference,
		TotalAmount:      refundAmount,
		MaxAttempts:      5,
	}
	data, _ := json.Marshal(payload)
	return d.rdb.RPush(context.Background(), d.queueKey, string(data)).Err()
}

// Close closes the Redis connection.
func (d *RedisEmailDispatcher) Close() {
	if d.rdb != nil {
		_ = d.rdb.Close()
	}
}

// ---------------------------------------------------------------------------
// In-memory dispatcher (kept for testing / single-instance without Redis)
// ---------------------------------------------------------------------------

type asyncEmailDispatcher struct {
	jobs    chan EmailJob
	wg      sync.WaitGroup
	handler func(EmailJob) error
}

// NewInMemoryEmailDispatcher creates an in-memory email dispatcher for testing
// or single-instance deployments without Redis.
func NewInMemoryEmailDispatcher(bufferSize int, handler func(EmailJob) error) EmailDispatcher {
	return newAsyncEmailDispatcher(bufferSize, handler)
}

func newAsyncEmailDispatcher(bufferSize int, handler func(EmailJob) error) *asyncEmailDispatcher {
	if bufferSize <= 0 {
		bufferSize = 100
	}
	d := &asyncEmailDispatcher{
		jobs:    make(chan EmailJob, bufferSize),
		handler: handler,
	}
	d.wg.Add(1)
	go d.run()
	return d
}

func (d *asyncEmailDispatcher) run() {
	defer d.wg.Done()
	for job := range d.jobs {
		if d.handler != nil {
			if err := d.handler(job); err != nil {
				job.Attempts++
				if job.MaxAttempts == 0 {
					job.MaxAttempts = 5
				}
				if job.Attempts < job.MaxAttempts {
					time.AfterFunc(time.Duration(job.Attempts)*time.Second, func() {
						select {
						case d.jobs <- job:
						default:
						}
					})
				}
			}
		}
	}
}

func (d *asyncEmailDispatcher) DispatchWelcomeEmail(_ context.Context, email, name string) error {
	select {
	case d.jobs <- EmailJob{JobType: "welcome", Email: email, Name: name, MaxAttempts: 5}:
		return nil
	default:
		return fmt.Errorf("email queue full")
	}
}

func (d *asyncEmailDispatcher) DispatchPasswordResetEmail(_ context.Context, email, resetToken string) error {
	select {
	case d.jobs <- EmailJob{JobType: "password_reset", Email: email, ResetToken: resetToken, MaxAttempts: 5}:
		return nil
	default:
		return fmt.Errorf("email queue full")
	}
}

func (d *asyncEmailDispatcher) DispatchTicketSaleEmail(_ context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, totalAmount string) error {
	select {
	case d.jobs <- EmailJob{
		JobType:           "ticket_sale",
		Email:             email,
		Name:              name,
		EventTitle:        eventTitle,
		EventVenue:        eventVenue,
		EventDate:         eventDate,
		TicketNumber:      ticketNumber,
		QRToken:           qrToken,
		BookingReference:  bookingReference,
		TotalAmount:       totalAmount,
		MaxAttempts:       5,
	}:
		return nil
	default:
		return fmt.Errorf("email queue full")
	}
}

func (d *asyncEmailDispatcher) DispatchRefundEmail(_ context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, refundAmount, platformFeeKept string) error {
	select {
	case d.jobs <- EmailJob{
		JobType:           "refund",
		Email:             email,
		Name:              name,
		EventTitle:        eventTitle,
		EventVenue:        eventVenue,
		EventDate:         eventDate,
		TicketNumber:      ticketNumber,
		QRToken:           qrToken,
		BookingReference:  bookingReference,
		TotalAmount:       refundAmount,
		PlatformFeeKept:   platformFeeKept,
		MaxAttempts:       5,
	}:
		return nil
	default:
		return fmt.Errorf("email queue full")
	}
}

func (d *asyncEmailDispatcher) DispatchEventCancelledEmail(_ context.Context, email, name, eventTitle, eventVenue, eventDate, bookingReference, refundAmount string) error {
	select {
	case d.jobs <- EmailJob{
		JobType:          "event_cancelled",
		Email:            email,
		Name:             name,
		EventTitle:       eventTitle,
		EventVenue:       eventVenue,
		EventDate:        eventDate,
		BookingReference: bookingReference,
		TotalAmount:      refundAmount,
		MaxAttempts:      5,
	}:
		return nil
	default:
		return fmt.Errorf("email queue full")
	}
}

func (d *asyncEmailDispatcher) Close() {
	close(d.jobs)
	d.wg.Wait()
}

// ---------------------------------------------------------------------------
// Noop dispatcher (testing)
// ---------------------------------------------------------------------------

type NoopEmailDispatcher struct{}

func NewNoopEmailDispatcher() EmailDispatcher {
	return &NoopEmailDispatcher{}
}

func (d *NoopEmailDispatcher) DispatchWelcomeEmail(ctx context.Context, email, name string) error { return nil }
func (d *NoopEmailDispatcher) DispatchPasswordResetEmail(ctx context.Context, email, resetToken string) error { return nil }
func (d *NoopEmailDispatcher) DispatchTicketSaleEmail(ctx context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, totalAmount string) error { return nil }
func (d *NoopEmailDispatcher) DispatchRefundEmail(ctx context.Context, email, name, eventTitle, eventVenue, eventDate, ticketNumber, qrToken, bookingReference, refundAmount, platformFeeKept string) error { return nil }
func (d *NoopEmailDispatcher) DispatchEventCancelledEmail(ctx context.Context, email, name, eventTitle, eventVenue, eventDate, bookingReference, refundAmount string) error { return nil }
func (d *NoopEmailDispatcher) Close() {}

// ensure interfaces are satisfied
var _ EmailDispatcher = (*SmtpDispatcher)(nil)
var _ EmailDispatcher = (*RedisEmailDispatcher)(nil)
var _ EmailDispatcher = (*asyncEmailDispatcher)(nil)
var _ EmailDispatcher = (*NoopEmailDispatcher)(nil)
