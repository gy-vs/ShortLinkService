package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"shortlink/config"
	"shortlink/models"
)

type DeleteRequest struct {
	Codes []string `json:"codes" binding:"required"`
}

func ListShortURLs(c *gin.Context) {
	var shortURLs []models.ShortURL
	config.DB.Order("created_at DESC").Find(&shortURLs)

	var response []gin.H
	for _, su := range shortURLs {
		item := gin.H{
			"code":         su.Code,
			"original_url": su.OriginalURL,
			"visit_count":  su.VisitCount,
			"max_visits":   su.MaxVisits,
			"created_at":   su.CreatedAt,
		}
		if su.ExpiresAt != nil {
			item["expires_at"] = *su.ExpiresAt
		}
		response = append(response, item)
	}

	c.JSON(http.StatusOK, response)
}

func BatchDelete(c *gin.Context) {
	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Where("code IN ?", req.Codes).Delete(&models.ShortURL{})
	c.JSON(http.StatusOK, gin.H{"message": "Deleted successfully", "count": len(req.Codes)})
}
