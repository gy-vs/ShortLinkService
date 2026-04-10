package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"shortlink/internal/models"
	"shortlink/internal/service"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ShortenURL(c *gin.Context) {
	var req models.CreateShortLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	clientIP := c.ClientIP()

	allowed, err := h.service.CheckRateLimit(clientIP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to check rate limit"})
		return
	}

	if !allowed {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error":  "rate limit exceeded",
			"limit":  10,
			"period": "1 minute",
		})
		return
	}

	resp, err := h.service.ShortenURL(&req, clientIP)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")

	referer := c.GetHeader("Referer")
	userAgent := c.GetHeader("User-Agent")
	ip := c.ClientIP()

	country := extractCountry(c.GetHeader("Accept-Language"))

	originalURL, err := h.service.GetOriginalURL(code, referer, userAgent, ip, country)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			c.JSON(http.StatusNotFound, gin.H{"error": "short link not found"})
			return
		}
		if strings.Contains(err.Error(), "inactive") || strings.Contains(err.Error(), "expired") || strings.Contains(err.Error(), "maximum clicks") {
			c.JSON(http.StatusGone, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Redirect(http.StatusFound, originalURL)
}

func (h *Handler) GetStats(c *gin.Context) {
	code := c.Param("code")

	stats, err := h.service.GetStats(code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if stats == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "short link not found"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (h *Handler) GetAllShortLinks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	links, total, err := h.service.GetAllShortLinks(page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  links,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *Handler) DeleteShortLinks(c *gin.Context) {
	var req struct {
		IDs []int `json:"ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.DeleteShortLinks(req.IDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted successfully"})
}

func extractCountry(acceptLanguage string) string {
	if acceptLanguage == "" {
		return ""
	}

	parts := strings.Split(acceptLanguage, ",")
	if len(parts) == 0 {
		return ""
	}

	langPart := strings.Split(parts[0], ";")[0]
	langPart = strings.TrimSpace(langPart)

	if len(langPart) >= 2 {
		return strings.ToUpper(langPart[len(langPart)-2:])
	}

	return ""
}
