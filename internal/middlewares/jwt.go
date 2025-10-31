package middlewares

import (
	"errors"
	"microblog/internal/config"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var cookieAuth = []string{}
var noHeaderAuthTrie = []string{"/api/v1/user/register", "/api/v1/user/login"}

func JwtMiddleware(cfg *config.JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, prefix := range noHeaderAuthTrie {
			if strings.HasPrefix(c.Request.URL.Path, prefix) {
				c.Set("user_id", 0)
				c.Next()
				return
			}
		}

		var tokenString string

		for _, path := range cookieAuth {
			if strings.HasPrefix(c.Request.URL.Path, path) {
				if cookie, err := c.Cookie("jwt"); err == nil {
					tokenString = cookie
				} else {
					c.String(http.StatusUnauthorized, "JWT не указан в файлах cookie")
					c.Abort()
					return
				}
				break
			}
		}

		if tokenString == "" {
			authHeader := c.GetHeader("Authorization")
			if after, ok := strings.CutPrefix(authHeader, "Bearer "); ok {
				tokenString = after
			} else {
				c.String(http.StatusUnauthorized, "Заголовок авторизации не найден или не начинается с Bearer")
				c.Abort()
				return
			}
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("некорректный метод подписи")
			}
			return []byte(cfg.GetJWTSecret()), nil
		})

		if err != nil {
			var errMsg string
			if errors.Is(err, jwt.ErrTokenExpired) {
				errMsg = "Просроченная подпись"
			} else if errors.Is(err, jwt.ErrSignatureInvalid) {
				errMsg = "Ошибка проверки подписи"
			} else {
				errMsg = "Недействительный JWT"
			}
			c.String(http.StatusUnauthorized, errMsg)
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			c.String(http.StatusUnauthorized, "Недействительный JWT")
			c.Abort()
			return
		}

		userID, exists := claims["user_id"].(float64)
		if !exists {
			c.String(http.StatusUnauthorized, "Отсутствует user_id в токене")
			c.Abort()
			return
		}

		c.Set("user_id", uint64(userID))
		c.Next()
	}
}
