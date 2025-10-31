package api

import (
	"microblog/internal/models"
	"microblog/internal/services/user"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Register(ctx *gin.Context, service *user.Service) {
	var req models.Register
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := service.Register(ctx, req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.Status(http.StatusCreated)
}
