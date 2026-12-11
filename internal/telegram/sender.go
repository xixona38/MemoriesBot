package telegram

import (
	"context"
	"fmt"

	"github.com/go-telegram/bot"
)

type Sender struct {
	handler *Handler
}

func NewSender(handler *Handler) *Sender {
	return &Sender{
		handler: handler,
	}
}

func (s *Sender) SendReminder(ctx context.Context, b *bot.Bot, chatID int64, name string) error {
	text := fmt.Sprintf("Hi, %s! Text the most memorable event of today. You can attach just a photo/text or both.", name)
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: chatID,
		Text:   text,
	})
	if err != nil {
		return fmt.Errorf("failed to send a reminder: %w", err)
	}

	return nil
}
