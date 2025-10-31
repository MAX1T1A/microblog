package posts

import (
	"context"
	"log"
	"microblog/internal/models"
	"time"
)

func (r *Repository) UpdateOne(ctx context.Context, userID, postID uint64, content string) (*models.Post, error) {
	row := r.db.DB().QueryRow(ctx,
		`
		UPDATE posts
		SET content = $3, updated_at = $4
		WHERE user_id = $1
			AND id = $2
			AND deleted = FALSE
		RETURNING id, content;
		`, userID, postID, content, time.Now())

	var newPost models.Post
	if err := row.Scan(&newPost.ID, &newPost.Content); err != nil {
		log.Printf("ошибка обновления поста пользователя: %v", err)
		return nil, err
	}

	return &newPost, nil
}
