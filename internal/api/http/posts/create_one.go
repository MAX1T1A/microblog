package posts

import (
	"microblog/internal/models"
	"microblog/internal/services/posts"
	utils "microblog/internal/utils/context"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateOne(ctx *gin.Context, service *posts.Service) {
	userID, err := utils.GetUserID(ctx)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var req models.PostPayload
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	post, err := service.CreateOne(ctx, userID, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, post)
}
