package telegram

import (
	"context"
	"log/slog"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (h *Handler) StartHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		h.logger.Error("no message found")
		return
	}

	userID := update.Message.From.ID
	name := update.Message.From.FirstName
	if err := h.svc.repo.AddUser(ctx, userID, name); err != nil {
		h.logger.Error(
			"Failed to save user id",
			"error", err,
		)
		return
	}

	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "Hello, this bot remembers important events of your life and sends them back to you as a reminder after one month / one year / n years. Thank you:)",
	})

	if err != nil {
		slog.Error(
			"failed to send message to user",
			"error", err,
		)
	}
}
