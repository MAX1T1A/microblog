package posts

import (
	"context"
	"log"
)

func (s *Service) DeleteOne(ctx context.Context, userID, postID uint64) error {
	if err := s.repository.DeleteOne(ctx, userID, postID); err != nil {
		log.Printf("ошибка удаления поста пользователя: %v", err)
		return err
	}

	return nil
}
