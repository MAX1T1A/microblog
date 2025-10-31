package api

import (
	"microblog/internal/models"
	"microblog/internal/services/user"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Login(ctx *gin.Context, service *user.Service) {
	var req models.Login
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := service.Login(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, token)
}
