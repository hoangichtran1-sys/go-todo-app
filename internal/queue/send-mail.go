package queue

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/hoangichtran1-sys/go-todo-app/internal/env"
	"github.com/wneessen/go-mail"
)

type EmailJob struct {
	From string
	To string
	Subject string
	Body string
}

type EmailConsumer struct {
	jobQueue chan EmailJob
}

func NewConsumer(queue chan EmailJob) *EmailConsumer {
	return &EmailConsumer{
		jobQueue: queue,
	}
}

func (ec *EmailConsumer) Start(ctx context.Context, workerID int, mc *mail.Client) {
	slog.Info("Email consumer worker started", slog.Int("worker_id", workerID))

	for {
		select {
		case job, ok := <-ec.jobQueue:
			if !ok {
				slog.Info("Email queue closed, worker exiting", slog.Int("worker_id", workerID))
				return
			}
			slog.Info("Processing email job", slog.Int("worker_id", workerID), slog.String("to", job.To))
			// send mail
			from := env.GetString("MAIL_FROM", "support@gmail.com")
			if job.From != "" {
				from = job.From
			}
			slog.Info(from)
			msg := mail.NewMsg()
			if err := msg.From(from); err != nil {
				slog.Error("failed to set From address: " + err.Error())
				continue
			}
			if err := msg.To(job.To); err != nil {
				slog.Error("failed to set To address: " + err.Error())
				continue
			}
			msg.Subject(job.Subject)
			msg.SetBodyString(mail.TypeTextPlain, job.Body)
			if err := mc.DialAndSend(msg); err != nil {
				slog.Error("failed to send mail: " + err.Error())
				continue
			}
			fmt.Printf("-> Đã gửi email thành công cho: %s\n", job.To)
		case <-ctx.Done():
			slog.Info("Email consumer worker shutting down", slog.Int("worker_id", workerID))
			return
		}
	}
}
