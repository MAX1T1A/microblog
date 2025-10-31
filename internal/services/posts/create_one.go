package posts

import (
	"context"
	"log"
	"microblog/internal/models"
)

func (s *Service) CreateOne(ctx context.Context, userID uint64, req models.PostPayload) (*models.Post, error) {
	post, err := s.repository.CreateOne(ctx, userID, req.Content)
	if err != nil {
		log.Printf("ошибка создания поста: %v", err)
		return nil, err
	}

	return post, nil
}
