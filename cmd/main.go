package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"github.com/joho/godotenv"
)

func main() {
	// Logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	
	// Load env
	var err error = godotenv.Load() 
	if err != nil {
		logger.Error("Warning: .env file not found, using environment variables")
	}

	// Setup app
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	app := NewApp(logger)

	if err := app.Start(ctx); err != nil {
		logger.Error("failed to start server error: " + err.Error())
	}

}



// using sqlc or ent ORM (atlas )
// desc := pgtype.Text{Valid: false}