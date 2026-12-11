package reminder

import (
	"context"
	"log/slog"
	"time"

	"github.com/go-telegram/bot"
	tg "github.com/xixona38/MemoriesBot.git/internal/telegram"
)

type Reminder struct {
	bot    *bot.Bot
	sender *tg.Sender
	repo   *tg.UsersRepository
	logger *slog.Logger
}

func NewReminder(bot *bot.Bot, sender *tg.Sender, repo *tg.UsersRepository, logger *slog.Logger) *Reminder {
	return &Reminder{
		bot:    bot,
		sender: sender,
		repo:   repo,
		logger: logger,
	}
}

func (r *Reminder) Check(ctx context.Context) {
	ticker := time.NewTicker(time.Minute * 5)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			users, err := r.repo.Check(ctx)
			if err != nil {
				r.logger.Error(
					"failed to check database",
					"error", err,
				)
				continue
			}
			if len(users) == 0 {
				continue
			}

			for _, user := range users {
				if err := r.sender.SendReminder(ctx, r.bot, user.ID, user.Name); err != nil {
					r.logger.Error(
						"failed to send message",
						"error", err,
					)
				}
			}

		case <-ctx.Done():
			r.logger.Error(
				"context done",
				"error", ctx.Err(),
			)
			return
		}
	}
}
