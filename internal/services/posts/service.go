package posts

import "microblog/internal/repositories/posts"

type Service struct {
	repository *posts.Repository
}

func NewService(repository *posts.Repository) *Service {
	return &Service{
		repository: repository,
	}
}
