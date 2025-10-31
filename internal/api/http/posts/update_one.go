package posts

import (
	"microblog/internal/models"
	"microblog/internal/services/posts"
	utils "microblog/internal/utils/context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func UpdateOne(ctx *gin.Context, service *posts.Service) {
	userID, err := utils.GetUserID(ctx)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	postID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req models.PostPayload
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newPost, err := service.UpdateOne(ctx, userID, postID, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, newPost)

}
