package emailx

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/wneessen/go-mail"
	"github.com/zzzz417/acking/services/identity/internal/platform/config"
	"github.com/zzzz417/acking/services/pkg/platform/tracex"
	"go.uber.org/zap"
)

// tlsMode identifies how the SMTP transport establishes a TLS connection.
type tlsMode int

const (
	// ImplicitTLS establishes TLS immediately when connecting to the SMTP server.
	ImplicitTLS tlsMode = iota
	// StartTLS connects using SMTP and requires the server to upgrade the connection with STARTTLS.
	StartTLS
)

// contentType identifies the MIME type used for an email body.
type contentType string

const (
	// HTMLContentType identifies an HTML email body.
	HTMLContentType contentType = "text/html"
	// TextContentType identifies a plain-text email body.
	TextContentType contentType = "text/plain"
)

const (
	// EmailQueueName is the Asynq queue that carries email delivery tasks.
	EmailQueueName = "email"
	// SendEmailTaskType is the Asynq task type handled by the email delivery worker.
	SendEmailTaskType = "email:send"
)

// Mailer enqueues and consumes asynchronous email delivery tasks.
// It owns the Asynq worker and SMTP client but shares the Redis client supplied by its caller.
type Mailer struct {
	// fromName is the display name shown in the message's From header.
	fromName string
	// fromAddress is the sender address used in the message's From header.
	fromAddress string
	// replyToAddress is the address recipients should use when replying to a message.
	replyToAddress string

	// taskClient enqueues email delivery tasks in Redis.
	// It shares the caller-owned Redis connection and must not close it.
	taskClient *asynq.Client

	// workerServer consumes tasks from EmailQueueName and dispatches them to registered handlers.
	// Close shuts it down gracefully before the caller closes the shared Redis client.
	workerServer *asynq.Server

	// smtpClient establishes SMTP connections and delivers email messages.
	smtpClient *mail.Client

	// maxRetryCount is the maximum number of retries after the initial attempt.
	maxRetryCount int

	// taskTimeout limits how long a single email delivery task may run.
	taskTimeout time.Duration
}

// NewMailer creates a Mailer for the requested TLS mode and starts its Asynq worker.
// cfg and log must be non-nil, and redisClient must remain usable for the Mailer's lifetime.
// Configuration defaults and validation belong to the caller's configuration-loading step.
// The caller must call Close before closing redisClient, which remains caller-owned.
func NewMailer(
	cfg *config.Email,
	redisClient *redis.Client,
	mode tlsMode,
	log *zap.Logger,
) (*Mailer, error) {
	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
		ServerName: cfg.SMTPHost,
	}
	var mailClient *mail.Client
	var err error
	switch mode {
	case StartTLS:
		mailClient, err = mail.NewClient(
			cfg.SMTPHost,
			mail.WithPort(cfg.SMTPPort),
			mail.WithTimeout(cfg.Timeout),

			mail.WithTLSPolicy(mail.TLSMandatory),
			mail.WithTLSConfig(tlsConfig),

			mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(cfg.SMTPUserName),
			mail.WithPassword(cfg.SMTPUserPass),

			mail.WithHELO(cfg.HELO),
		)
	case ImplicitTLS:
		mailClient, err = mail.NewClient(
			cfg.SMTPHost,
			mail.WithPort(cfg.SMTPPort),
			mail.WithSSL(),
			mail.WithTimeout(cfg.Timeout),
			mail.WithTLSConfig(tlsConfig),

			mail.WithSMTPAuth(mail.SMTPAuthPlain),
			mail.WithUsername(cfg.SMTPUserName),
			mail.WithPassword(cfg.SMTPUserPass),

			mail.WithHELO(cfg.HELO),
		)
	default:
		return nil, fmt.Errorf("unsupported mail mode")
	}

	if err != nil {
		return nil, err
	}

	asyncClient := asynq.NewClientFromRedisClient(redisClient)

	workerLogger := log.Named("mailer.asynq")
	asyncServer := asynq.NewServerFromRedisClient(redisClient, asynq.Config{
		Queues: map[string]int{
			EmailQueueName: 1,
		},
		Concurrency:     cfg.WorkerConcurrency,
		ShutdownTimeout: cfg.WorkerShutdownTimeout,

		Logger:   workerLogger.Sugar(),
		LogLevel: asynq.DebugLevel,

		ErrorHandler: asynq.ErrorHandlerFunc(
			func(ctx context.Context, task *asynq.Task, err error) {
				taskID, _ := asynq.GetTaskID(ctx)
				retryCount, _ := asynq.GetRetryCount(ctx)
				maxRetry, _ := asynq.GetMaxRetry(ctx)

				workerLogger.Error("email task failed",
					zap.String("trace_id", task.Headers()["trace_id"]),
					zap.String("task_id", taskID),
					zap.String("task_type", task.Type()),
					zap.Int("retry_count", retryCount),
					zap.Int("max_retry", maxRetry),
					zap.Error(err),
				)
			},
		),
	})
	m := &Mailer{
		smtpClient:   mailClient,
		taskClient:   asyncClient,
		workerServer: asyncServer,

		fromName:       cfg.FromName,
		fromAddress:    cfg.FromAddress,
		replyToAddress: cfg.ReplyToAddress,

		maxRetryCount: cfg.MaxRetryCount,
		taskTimeout:   cfg.TaskTimeout,
	}
	mux := asynq.NewServeMux()
	mux.HandleFunc(SendEmailTaskType, m.ProcessTask)
	if err := asyncServer.Start(mux); err != nil {
		return nil, err
	}
	return m, nil
}

// NewMailerWithImplicitTLS creates a Mailer that establishes TLS immediately when connecting.
// It starts an Asynq worker and shares the caller-owned Redis client, as NewMailer does.
// The caller must call Close before closing redisClient.
func NewMailerWithImplicitTLS(
	cfg *config.Email,
	redisClient *redis.Client,
	log *zap.Logger,
) (*Mailer, error) {
	return NewMailer(cfg, redisClient, ImplicitTLS, log)
}

// NewMailerWithStartTLS creates a Mailer that requires the SMTP server to upgrade with STARTTLS.
// It starts an Asynq worker and shares the caller-owned Redis client, as NewMailer does.
// The caller must call Close before closing redisClient.
func NewMailerWithStartTLS(
	cfg *config.Email,
	redisClient *redis.Client,
	log *zap.Logger,
) (*Mailer, error) {
	return NewMailer(cfg, redisClient, StartTLS, log)
}

// Close gracefully stops the async worker and closes any active SMTP connection.
// It blocks until worker shutdown finishes; active tasks use the configured shutdown timeout.
// It does not close the shared Redis client.
func (m *Mailer) Close() error {
	m.workerServer.Shutdown()
	err := m.smtpClient.Close()
	if err != nil {
		return err
	}
	return nil
}

// EmailPayload is the serialized payload carried by SendEmailTaskType.
type EmailPayload struct {
	// To contains the primary recipient addresses.
	To []string `json:"to"`
	// Subject is the message subject line.
	Subject string `json:"subject"`
	// Body is the message body in the format identified by Type.
	Body string `json:"body"`
	// Type identifies the MIME content type of Body.
	Type contentType `json:"type"`
	// CC contains carbon-copy recipient addresses.
	CC []string `json:"cc"`
	// BCC contains blind-carbon-copy recipient addresses.
	BCC []string `json:"bcc"`
}

// EnqueueForSendEmail serializes email and enqueues it for asynchronous delivery.
// It propagates the trace ID and applies the configured retry count and per-attempt timeout.
// ctx controls enqueueing, not the lifetime of the later worker attempt.
// A nil error confirms queue submission, not SMTP acceptance or recipient delivery.
func (m *Mailer) EnqueueForSendEmail(ctx context.Context, email *EmailPayload) error {
	b, err := json.Marshal(email)
	if err != nil {
		return fmt.Errorf("encode email: %w", err)
	}

	task := asynq.NewTaskWithHeaders(SendEmailTaskType, b,
		map[string]string{
			"trace_id": tracex.TraceID(ctx),
		},
		asynq.MaxRetry(m.maxRetryCount),
		asynq.Timeout(m.taskTimeout),
		asynq.Queue(EmailQueueName),
	)
	_, err = m.taskClient.EnqueueContext(ctx, task)
	if err != nil {
		return fmt.Errorf("enqueue email: %w", err)
	}
	return nil
}

// ProcessTask decodes a SendEmailTaskType task and submits the resulting message over SMTP.
// Returning an error allows Asynq to apply the task's configured retry policy.
// A nil error confirms SMTP submission, not delivery to the recipient's inbox.
func (m *Mailer) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var p EmailPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("unmarshal payload err: %w", err)
	}
	msg := mail.NewMsg()
	if err := msg.FromFormat(m.fromName, m.fromAddress); err != nil {
		return fmt.Errorf("set From: %w", err)
	}
	if err := msg.To(p.To...); err != nil {
		return fmt.Errorf("set To: %w", err)
	}
	if err := msg.Cc(p.CC...); err != nil {
		return fmt.Errorf("set Cc: %w", err)
	}
	if err := msg.Bcc(p.BCC...); err != nil {
		return fmt.Errorf("set Bcc: %w", err)
	}
	if err := msg.ReplyTo(m.replyToAddress); err != nil {
		return fmt.Errorf("set Reply-To: %w", err)
	}
	msg.Subject(p.Subject)
	switch p.Type {
	case HTMLContentType:
		msg.SetBodyString(mail.TypeTextHTML, p.Body)
	case TextContentType:
		msg.SetBodyString(mail.TypeTextPlain, p.Body)
	default:
		msg.SetBodyString(mail.TypeTextPlain, p.Body)
	}
	if err := m.smtpClient.DialAndSendWithContext(ctx, msg); err != nil {
		return fmt.Errorf("SMTP send failed: %w", err)
	}
	return nil
}
