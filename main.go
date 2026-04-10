package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"shortlink/config"
	"shortlink/handlers"
	"shortlink/models"
)

func main() {
	config.ConnectDatabase()

	// Migrate tables
	err := config.DB.AutoMigrate(&models.ShortURL{}, &models.Visit{}, &models.IPRateLimit{})
	if err != nil {
		log.Fatal("Failed to migrate tables: ", err)
	}

	r := gin.Default()

	// Static files for admin
	r.StaticFile("/admin", "./static/index.html")
	r.StaticFile("/admin.html", "./static/index.html")

	// API Routes
	api := r.Group("/api")
	{
		api.POST("/shorten", handlers.ShortenURL)
		api.GET("/stats/:code", handlers.GetStats)
		
		// Admin API
		admin := api.Group("/admin")
		{
			admin.GET("/list", handlers.ListShortURLs)
			admin.POST("/delete", handlers.BatchDelete)
		}
	}

	// Redirect route - must come last
	r.GET("/:code", handlers.RedirectURL)

	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
