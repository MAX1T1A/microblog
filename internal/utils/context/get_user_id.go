package utils

import (
	"errors"

	"github.com/gin-gonic/gin"
)

func GetUserID(ctx *gin.Context) (uint64, error) {
	val, exists := ctx.Get("user_id")
	if !exists {
		return 0, errors.New("user_id не передан в контексте")
	}

	userID, ok := val.(uint64)
	if !ok {
		return 0, errors.New("user_id имеет недопустимый тип")
	}

	return userID, nil
}
