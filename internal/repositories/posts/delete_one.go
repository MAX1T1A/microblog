package posts

import (
	"context"
	"log"
	"time"
)

func (r *Repository) DeleteOne(ctx context.Context, userID, postID uint64) error {
	if _, err := r.db.DB().Exec(ctx,
		`
		UPDATE posts SET deleted = TRUE, updated_at = $3
		WHERE user_id = $1
			AND id = $2
			AND deleted = FALSE; 
		`, userID, postID, time.Now()); err != nil {
		log.Printf("ошибка удаления поста пользователя: %v", err)
		return err
	}

	return nil
}
