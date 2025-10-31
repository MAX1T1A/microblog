package posts

import (
	"microblog/internal/services/posts"
	utils "microblog/internal/utils/context"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAll(ctx *gin.Context, service *posts.Service) {
	userID, err := utils.GetUserID(ctx)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	posts, err := service.GetAll(ctx, userID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, posts)
}
