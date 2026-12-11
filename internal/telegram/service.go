package telegram

type Service struct {
	repo *UsersRepository
}

func NewService(repo *UsersRepository) *Service {
	return &Service{
		repo: repo,
	}
}
