package config

import (
	"errors"
	"os"
)

const JWTSecret = "JWT_SECRET"

type JWTConfig struct {
	JWTSecret string
}

func NewJWTConfig() (*JWTConfig, error) {
	secret := os.Getenv(JWTSecret)
	if len(secret) == 0 {
		return nil, errors.New("jwt secret не найден")
	}

	return &JWTConfig{
		JWTSecret: secret,
	}, nil
}

func (c *JWTConfig) GetJWTSecret() string {
	return c.JWTSecret
}
