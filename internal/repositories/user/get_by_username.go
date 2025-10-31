package user

import (
	"context"
	"microblog/internal/models"
)

func (r *Repository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	row := r.db.DB().QueryRow(ctx,
		`
		SELECT u.id, u.password_hash
		FROM users u
		WHERE u.username = $1;
		`,
		username)

	var user models.User
	if err := row.Scan(&user.ID, &user.PasswordHash); err != nil {
		return nil, err
	}

	return &user, nil
}
