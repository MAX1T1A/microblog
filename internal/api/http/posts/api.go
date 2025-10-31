package posts

import (
	"microblog/internal/services/posts"

	"github.com/gin-gonic/gin"
)

func NewRouter(r *gin.Engine, service *posts.Service) {
	api := r.Group("/api/v1/posts")
	{
		api.POST("", func(ctx *gin.Context) {
			CreateOne(ctx, service)
		})
		api.DELETE("/:id", func(ctx *gin.Context) {
			DeleteOne(ctx, service)
		})
		api.GET("", func(ctx *gin.Context) {
			GetAll(ctx, service)
		})
		api.GET("/:id", func(ctx *gin.Context) {
			GetOneByID(ctx, service)
		})

		api.PUT("/:id", func(ctx *gin.Context) {
			UpdateOne(ctx, service)
		})
	}
}
