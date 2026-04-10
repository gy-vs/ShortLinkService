package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"shortlink/config"
	"shortlink/models"
)

func RedirectURL(c *gin.Context) {
	code := c.Param("code")
	
	var shortURL models.ShortURL
	if config.DB.Where("code = ?", code).First(&shortURL).RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
		return
	}

	// Check if expired
	if shortURL.ExpiresAt != nil && time.Now().After(*shortURL.ExpiresAt) {
		c.JSON(http.StatusGone, gin.H{"error": "Short URL has expired"})
		return
	}

	// Check max visits
	if shortURL.MaxVisits > 0 && shortURL.VisitCount >= shortURL.MaxVisits {
		c.JSON(http.StatusForbidden, gin.H{"error": "Short URL has reached maximum visits"})
		return
	}

	// Record visit
	visit := models.Visit{
		ShortURLID: shortURL.ID,
		IP:         c.ClientIP(),
		Referer:    c.Request.Referer(),
		UserAgent:  c.Request.UserAgent(),
		Country:    "Unknown", // Could be enhanced with GeoIP
		City:       "Unknown", // Could be enhanced with GeoIP
	}
	config.DB.Create(&visit)

	// Update visit count
	shortURL.VisitCount++
	config.DB.Save(&shortURL)

	c.Redirect(http.StatusFound, shortURL.OriginalURL)
}
