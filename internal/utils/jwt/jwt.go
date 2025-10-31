package jwt

import (
	"microblog/internal/config"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

type JwtService struct {
	jwtConfig *config.JWTConfig
}

func (js *JwtService) GenerateWebToken(userID uint64) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(js.jwtConfig.GetJWTSecret()))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func NewJWTService(jwtConfig *config.JWTConfig) *JwtService {
	return &JwtService{
		jwtConfig: jwtConfig,
	}
}
