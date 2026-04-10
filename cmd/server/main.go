package main

import (
	"context"
	"shortlink/internal/config"
	"shortlink/internal/handler"
	"shortlink/internal/middleware"
	"shortlink/internal/repository"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()

	dbpool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer dbpool.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	repo := repository.NewRepository(dbpool)
	h := handler.NewHandler(repo)

	r := gin.Default()

	r.Static("/admin", "./web/static")

	api := r.Group("/api")
	{
		api.POST("/shorten", middleware.RateLimiter(rdb, 10, time.Minute), h.Shorten)
		api.GET("/stats/:code", h.GetStats)
		api.GET("/links", h.GetAllLinks)
		api.DELETE("/links", h.DeleteLinks)
	}

	r.GET("/:code", h.Redirect)

	r.Run(cfg.ServerAddress)
}
