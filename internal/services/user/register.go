package user

import (
	"context"
	"log"
	"microblog/internal/models"
	"microblog/internal/utils/hasher"
)

func (s *Service) Register(ctx context.Context, req models.Register) error {
	passwordHash, err := hasher.HashPassword(req.Password)
	if err != nil {
		log.Printf("ошибка хеширования пароля: %v", err)
		return err
	}

	if err := s.repository.CreateOne(ctx, req.Username, passwordHash); err != nil {
		log.Printf("ошибка cоздания пользователя: %v", err)
		return err
	}

	return nil
}
