package posts

import (
	"context"
	"microblog/internal/models"
)

func (r *Repository) CreateOne(ctx context.Context, userID uint64, content string) (*models.Post, error) {
	row := r.db.DB().QueryRow(ctx,
		`
		INSERT INTO posts (user_id, content)
		VALUES ($1, $2)
		RETURNING id, content; 
		`,
		userID, content)

	var post models.Post
	if err := row.Scan(&post.ID, &post.Content); err != nil {
		return nil, err
	}

	return &post, nil
}
