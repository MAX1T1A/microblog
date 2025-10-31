package main

import (
	"context"
	"log"
	"microblog/internal/config"
	"microblog/internal/database"
	"microblog/internal/middlewares"
	postsRepository "microblog/internal/repositories/posts"
	userRepository "microblog/internal/repositories/user"
	"microblog/internal/servers"
	postsService "microblog/internal/services/posts"
	userService "microblog/internal/services/user"
	"microblog/internal/utils/jwt"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	postgresConfig, err := config.GetPostgresConfig()
	if err != nil {
		log.Fatalf("не удалось получить конфигурацию Postgres: %s", err.Error())
	}

	db, err := database.NewPostgresClient(ctx, postgresConfig)
	if err != nil {
		log.Fatalf("не удалось подключиться к Postgres: %s", err.Error())
	}

	jwtConfig, err := config.NewJWTConfig()
	if err != nil {
		log.Fatalf("не удалось получить секрет для jwt: %s", err.Error())
	}

	jwtService := jwt.NewJWTService(jwtConfig)
	jwtMiddleware := middlewares.JwtMiddleware(jwtConfig)

	userRepository := userRepository.NewRepository(db)
	postsRepository := postsRepository.NewRepository(db)

	userService := userService.NewService(jwtService, userRepository)
	postsService := postsService.NewService(postsRepository)

	go func() {
		if err := servers.RunHTTPServer(ctx, db, jwtMiddleware, userService, postsService); err != nil {
			log.Printf("HTTP server stopped: %v", err)
			cancel()
		}
	}()

	<-ctx.Done()
}
