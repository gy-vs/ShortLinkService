package handlers

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"shortlink/config"
	"shortlink/models"
	"shortlink/utils"
)

const (
	maxCreationsPerMinute = 10
	rateLimitWindow       = 60 // seconds
)

type ShortenRequest struct {
	URL         string `json:"url" binding:"required"`
	ExpiresAt   string `json:"expires_at,omitempty"`
	MaxVisits   int    `json:"max_visits,omitempty"`
}

type ShortenResponse struct {
	ShortURL    string    `json:"short_url"`
	Code        string    `json:"code"`
	OriginalURL string    `json:"original_url"`
	ExpiresAt   time.Time `json:"expires_at,omitempty"`
	MaxVisits   int       `json:"max_visits,omitempty"`
}

func ShortenURL(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate URL
	if _, err := url.ParseRequestURI(req.URL); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL"})
		return
	}

	// Rate limiting: check IP
	clientIP := c.ClientIP()
	if !checkRateLimit(clientIP) {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests. Please try again later."})
		return
	}

	// Generate unique code
	var code string
	for {
		code = utils.GenerateBase62Code()
		var existing models.ShortURL
		if config.DB.Where("code = ?", code).First(&existing).RowsAffected == 0 {
			break
		}
	}

	shortURL := models.ShortURL{
		Code:        code,
		OriginalURL: req.URL,
		MaxVisits:   req.MaxVisits,
	}

	// Parse expiration time if provided
	if req.ExpiresAt != "" {
		if expiresAt, err := time.Parse(time.RFC3339, req.ExpiresAt); err == nil {
			shortURL.ExpiresAt = &expiresAt
		}
	}

	config.DB.Create(&shortURL)

	baseURL := getBaseURL(c)
	response := ShortenResponse{
		ShortURL:    baseURL + "/" + code,
		Code:        code,
		OriginalURL: shortURL.OriginalURL,
		MaxVisits:   shortURL.MaxVisits,
	}
	if shortURL.ExpiresAt != nil {
		response.ExpiresAt = *shortURL.ExpiresAt
	}

	c.JSON(http.StatusOK, response)
}

func checkRateLimit(ip string) bool {
	now := time.Now()
	var rateLimit models.IPRateLimit

	result := config.DB.Where("ip = ?", ip).First(&rateLimit)

	if result.RowsAffected == 0 {
		// New IP - create new record
		rateLimit = models.IPRateLimit{
			IP:          ip,
			Count:       1,
			WindowStart: now,
		}
		config.DB.Create(&rateLimit)
		return true
	}

	// Check if window has expired
	if now.Sub(rateLimit.WindowStart) > time.Duration(rateLimitWindow)*time.Second {
		rateLimit.Count = 1
		rateLimit.WindowStart = now
		config.DB.Save(&rateLimit)
		return true
	}

	// Check if within limit
	if rateLimit.Count >= maxCreationsPerMinute {
		return false
	}

	rateLimit.Count++
	config.DB.Save(&rateLimit)
	return true
}

func getBaseURL(c *gin.Context) string {
	scheme := "http"
	if c.Request.TLS != nil || strings.Contains(c.Request.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	host := c.Request.Host
	return scheme + "://" + host
}
