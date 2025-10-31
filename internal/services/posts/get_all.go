package posts

import (
	"context"
	"log"
	"microblog/internal/models"
)

func (s *Service) GetAll(ctx context.Context, userID uint64) ([]*models.Post, error) {
	posts, err := s.repository.GetAll(ctx, userID)
	if err != nil {
		log.Printf("ошибка при получении постов пользователя: %v", err)
		return nil, err
	}

	return posts, nil
}
