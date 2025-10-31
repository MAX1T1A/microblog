package database

import (
	"context"
	"microblog/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresClient interface {
	Close() error
	DB() *pgxpool.Pool
}

type client struct {
	db *pgxpool.Pool
}

func NewPostgresClient(ctx context.Context, config config.PGConfig) (PostgresClient, error) {
	poolConfig, err := pgxpool.ParseConfig(config.DSN())
	if err != nil {
		return nil, err
	}

	poolConfig.MaxConns = config.MaxConnections()
	poolConfig.MaxConnIdleTime = config.MaxConnectionIdleTime()

	db, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}

	return &client{
		db: db,
	}, nil
}

func (c *client) Close() error {
	if c.db != nil {
		c.db.Close()
	}

	return nil
}

func (c *client) DB() *pgxpool.Pool {
	return c.db
}
