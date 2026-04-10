package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"shortlink/config"
	"shortlink/models"
)

type StatsResponse struct {
	Code          string         `json:"code"`
	OriginalURL   string         `json:"original_url"`
	TotalVisits   int64          `json:"total_visits"`
	DailyTrend    []DailyVisit   `json:"daily_trend"`
	TopReferers   []RefererEntry `json:"top_referers"`
	LocationStats []LocationData `json:"location_stats"`
}

type DailyVisit struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type RefererEntry struct {
	Referer string `json:"referer"`
	Count   int64  `json:"count"`
}

type LocationData struct {
	Country string `json:"country"`
	Count   int64  `json:"count"`
}

func GetStats(c *gin.Context) {
	code := c.Param("code")

	var shortURL models.ShortURL
	if config.DB.Where("code = ?", code).First(&shortURL).RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
		return
	}

	// Total visits
	var totalVisits int64
	config.DB.Model(&models.Visit{}).Where("short_url_id = ?", shortURL.ID).Count(&totalVisits)

	// Daily trend - last 7 days
	var dailyTrend []DailyVisit
	since := time.Now().AddDate(0, 0, -7)
	config.DB.Model(&models.Visit{}).
		Select("DATE(created_at) as date, COUNT(*) as count").
		Where("short_url_id = ? AND created_at >= ?", shortURL.ID, since).
		Group("DATE(created_at)").
		Order("date DESC").
		Scan(&dailyTrend)

	// Top 5 referers
	var topReferers []RefererEntry
	config.DB.Model(&models.Visit{}).
		Select("referer, COUNT(*) as count").
		Where("short_url_id = ? AND referer != ''", shortURL.ID).
		Group("referer").
		Order("count DESC").
		Limit(5).
		Scan(&topReferers)

	// Location stats by country
	var locationStats []LocationData
	config.DB.Model(&models.Visit{}).
		Select("country, COUNT(*) as count").
		Where("short_url_id = ?", shortURL.ID).
		Group("country").
		Order("count DESC").
		Scan(&locationStats)

	response := StatsResponse{
		Code:          code,
		OriginalURL:   shortURL.OriginalURL,
		TotalVisits:   totalVisits,
		DailyTrend:    dailyTrend,
		TopReferers:   topReferers,
		LocationStats: locationStats,
	}

	c.JSON(http.StatusOK, response)
}
