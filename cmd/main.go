package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"shortlink/internal/config"
	"shortlink/internal/handlers"
	"shortlink/internal/middleware"
	"shortlink/internal/repository"
	"shortlink/internal/service"
)

func main() {
	cfg := config.Load()

	repo, err := repository.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer repo.Close()

	svc := service.New(repo, cfg)
	h := handlers.New(svc)

	r := gin.Default()

	r.Static("/static", "./web/static")
	r.LoadHTMLGlob("web/templates/*")

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	r.GET("/admin", func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin.html", nil)
	})

	api := r.Group("/api")
	{
		api.POST("/shorten", middleware.RateLimitMiddleware(), h.ShortenURL)
		api.GET("/stats/:code", h.GetStats)
		api.GET("/links", h.GetAllShortLinks)
		api.POST("/links/delete", h.DeleteShortLinks)
	}

	r.GET("/:code", h.Redirect)

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
