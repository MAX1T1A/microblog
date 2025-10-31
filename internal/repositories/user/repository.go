package user

import (
	"microblog/internal/database"
)

type Repository struct {
	db database.PostgresClient
}

func NewRepository(db database.PostgresClient) *Repository {
	return &Repository{
		db: db,
	}
}
