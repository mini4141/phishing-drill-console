// Package app builds the service graph from environment variables (shared by api, worker and seed).
package app

import (
	"context"
	"log/slog"
	"os"

	"phishdrill/internal/campaigns"
	"phishdrill/internal/jobs"
	"phishdrill/internal/mail"
	"phishdrill/internal/store"
)

func Getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// InitLogging switches slog to structured JSON on stdout.
func InitLogging(service string) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", service))
}

type App struct {
	Store   *store.Store
	Svc     *campaigns.Service
	Mailbox *mail.S3Sender
}

// New wires the store, queue, scheduler and mail sender. MAIL_MODE=smtp (local) or s3 (cloud simulated delivery).
func New(ctx context.Context) (*App, error) {
	st, err := store.New(ctx, Getenv("DDB_TABLE", "drill"))
	if err != nil {
		return nil, err
	}
	q, err := jobs.NewSQSQueue(ctx, os.Getenv("SQS_QUEUE_URL"))
	if err != nil {
		return nil, err
	}
	var sched jobs.Scheduler = jobs.LocalScheduler{Queue: q}
	if Getenv("SCHEDULER_MODE", "local") == "eventbridge" {
		sched, err = jobs.NewEventBridgeScheduler(ctx, os.Getenv("SCHEDULER_GROUP"), os.Getenv("SCHEDULER_ROLE_ARN"), os.Getenv("SQS_QUEUE_ARN"))
		if err != nil {
			return nil, err
		}
	}
	a := &App{Store: st}
	var sender mail.Sender = mail.SMTPSender{Addr: Getenv("SMTP_ADDR", "localhost:1025")}
	if Getenv("MAIL_MODE", "smtp") == "s3" {
		a.Mailbox, err = mail.NewS3Sender(ctx, os.Getenv("MAILBOX_BUCKET"))
		if err != nil {
			return nil, err
		}
		sender = a.Mailbox
	}
	a.Svc = &campaigns.Service{
		Store: st, Queue: q, Scheduler: sched, Sender: sender,
		Secret: []byte(Getenv("TOKEN_SECRET", "dev-token-secret-change-me")), BaseURL: Getenv("PUBLIC_BASE_URL", "http://localhost:5173"),
	}
	return a, nil
}
