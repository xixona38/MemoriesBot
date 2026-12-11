package telegram

import "log/slog"

type Handler struct {
	repo   *UsersRepository
	logger *slog.Logger
}

func NewHandler(repo *UsersRepository, logger *slog.Logger) *Handler {
	return &Handler{
		repo:   repo,
		logger: logger,
	}
}
