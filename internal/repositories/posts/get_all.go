package posts

import (
	"context"
	"log"
	"microblog/internal/models"
)

func (r *Repository) GetAll(ctx context.Context, userID uint64) ([]*models.Post, error) {
	rows, err := r.db.DB().Query(ctx,
		`
		SELECT p.id, p.content
		FROM posts p
		WHERE p.user_id = $1
			AND p.deleted = FALSE;
		`, userID)
	if err != nil {
		log.Printf("Ошибка при получении постов пользователя: %v", err)
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		var post models.Post
		if err := rows.Scan(&post.ID, &post.Content); err != nil {
			log.Printf("ошибка при чтении строки: %v", err)
			return nil, err
		}
		posts = append(posts, &post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}
