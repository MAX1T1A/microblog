package user

import (
	"microblog/internal/repositories/user"
	"microblog/internal/utils/jwt"
)

type Service struct {
	jwtService *jwt.JwtService
	repository *user.Repository
}

func NewService(jwtService *jwt.JwtService, repository *user.Repository) *Service {
	return &Service{
		jwtService: jwtService,
		repository: repository,
	}
}
