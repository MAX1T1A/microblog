package user

import (
	"context"
	"errors"
	"log"
	"microblog/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func (s *Service) Login(ctx context.Context, req models.Login) (string, error) {
	user, err := s.repository.GetByUsername(ctx, req.Username)
	if err != nil {
		log.Printf("пользователь с таким username не найден: %v", req.Username)
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		log.Printf("неверный пароль: %v", err)
		return "", errors.New("invalid credentials")
	}

	token, err := s.jwtService.GenerateWebToken(user.ID)
	return token, err
}
