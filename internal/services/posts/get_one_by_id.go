package posts

import (
	"context"
	"log"
	"microblog/internal/models"
)

func (s *Service) GetOneByID(ctx context.Context, userID, postID uint64) (*models.Post, error) {
	post, err := s.repository.GetOneByID(ctx, userID, postID)
	if err != nil {
		log.Printf("Ошибка при получении поста пользователя по id: %v", err)
		return nil, err
	}

	return post, nil
}
