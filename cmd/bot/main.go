package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"github.com/go-telegram/bot"
	"github.com/xixona38/MemoriesBot.git/internal/config"
	"github.com/xixona38/MemoriesBot.git/internal/platfrom/database"
	"github.com/xixona38/MemoriesBot.git/internal/reminder"
	"github.com/xixona38/MemoriesBot.git/internal/telegram"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	config, err := config.Load()
	if err != nil {
		logger.Error(
			"failed to load config",
			"error", err,
		)
		os.Exit(1)
	}

	pool, err := database.NewPool(ctx, config.PgUrl)
	if err != nil {
		logger.Error(
			"failed to open connection pool",
			"error", err,
		)
		os.Exit(1)
	}
	defer pool.Close()
	userRepo := telegram.NewUsersRepositriy(pool)
	handler := telegram.NewHandler(userRepo, logger)
	sender := telegram.NewSender(handler)

	opts := []bot.Option{
		bot.WithMessageTextHandler("/start", bot.MatchTypeExact, handler.StartHandler),
	}

	b, err := bot.New(config.Token, opts...)
	if err != nil {
		logger.Error(
			"failed to start bot",
			"error", err,
		)
		os.Exit(1)
	}

	reminder := reminder.NewReminder(b, sender, userRepo, logger)
	go reminder.Check(ctx)

	b.Start(ctx)
}
