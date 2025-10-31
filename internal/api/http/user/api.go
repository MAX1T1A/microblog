package api

import (
	"microblog/internal/services/user"

	"github.com/gin-gonic/gin"
)

func NewRouter(r *gin.Engine, service *user.Service) {
	api := r.Group("/api/v1/user")
	{
		api.POST("/register", func(ctx *gin.Context) {
			Register(ctx, service)
		})
		api.POST("/login", func(ctx *gin.Context) {
			Login(ctx, service)
		})
	}

}
