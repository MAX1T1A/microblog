package posts

import (
	"context"
	"log"
	"microblog/internal/models"
)

func (s *Service) UpdateOne(ctx context.Context, userID, postID uint64, req models.PostPayload) (*models.Post, error) {
	newPost, err := s.repository.UpdateOne(ctx, userID, postID, req.Content)
	if err != nil {
		log.Printf("ошибка обновления поста пользователя: %v", err)
		return nil, err
	}

	return newPost, nil
}
