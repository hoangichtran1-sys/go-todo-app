package cron

import (
	"context"
	"log/slog"
	"time"

	"github.com/hoangichtran1-sys/go-todo-app/internal/repository"
)

func CleanUpUserGuest(ctx context.Context, repo *repository.Queries) {
	slog.Info("Setup cron job!")
	ticket := time.NewTicker(time.Hour * 3 * 24)
	defer ticket.Stop()

	for {
		select {
		case <-ticket.C:
			slog.Info("Running scheduled job: cleaning user guest...")
			err := repo.DeleteUserGuest(ctx, repository.UserTypeGuest)
			if err != nil {
				slog.Error("Failed to cleanup user guest data with error: " + err.Error())
				return
			}
			slog.Info("Cleaning data successful!")
		case <-ctx.Done():
			slog.Info("Cleanup data worker stopped gracefully")
			return
		}
		
	}
}