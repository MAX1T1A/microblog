package servers

import (
	"context"
	"log"
	apiPosts "microblog/internal/api/http/posts"
	apiUser "microblog/internal/api/http/user"
	"microblog/internal/config"
	"microblog/internal/database"
	"microblog/internal/services/posts"
	"microblog/internal/services/user"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func RunHTTPServer(
	ctx context.Context,
	db database.PostgresClient,
	jwtMiddleware gin.HandlerFunc,
	userSerice *user.Service,
	postsService *posts.Service,
) error {

	httpConfig, err := config.NewHTTPConfig()
	if err != nil {
		return err
	}

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	r.Use(jwtMiddleware)
	apiUser.NewRouter(r, userSerice)
	apiPosts.NewRouter(r, postsService)

	srv := &http.Server{
		Addr:    httpConfig.Address(),
		Handler: r,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("HTTP server started on %s", srv.Addr)
	return srv.ListenAndServe()
}
