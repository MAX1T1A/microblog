package posts

import (
	"context"
	"log"
	"microblog/internal/models"
)

func (r *Repository) GetOneByID(ctx context.Context, userID, postID uint64) (*models.Post, error) {
	row := r.db.DB().QueryRow(ctx,
		`
		SELECT p.id, p.content
		FROM posts p
		WHERE p.user_id = $1
			AND p.id = $2
			AND p.deleted = FALSE;
		`, userID, postID)

	var post models.Post
	if err := row.Scan(&post.ID, &post.Content); err != nil {
		log.Printf("Ошибка при чтении строки: %v", err)
		return nil, err
	}

	return &post, nil
}
