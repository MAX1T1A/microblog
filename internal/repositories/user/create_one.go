package user

import (
	"context"
	"log"
)

func (r *Repository) CreateOne(ctx context.Context, username, passwordHash string) error {
	if _, err := r.db.DB().Exec(ctx,
		`
		INSERT INTO users (username, password_hash)
		VALUES ($1, $2);
		`,
		username, passwordHash); err != nil {
		log.Printf("ошибка при добавлении нового пользователя: %v", err)
		return err
	}

	return nil
}
