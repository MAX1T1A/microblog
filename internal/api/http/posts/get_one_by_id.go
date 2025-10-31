package posts

import (
	"microblog/internal/services/posts"
	utils "microblog/internal/utils/context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetOneByID(ctx *gin.Context, service *posts.Service) {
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

	post, err := service.GetOneByID(ctx, userID, postID)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, post)
}
