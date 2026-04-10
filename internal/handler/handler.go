package handler

import (
	"context"
	"net/http"
	"shortlink/internal/model"
	"shortlink/internal/repository"
	"shortlink/pkg/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	repo *repository.Repository
}

func NewHandler(repo *repository.Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Shorten(c *gin.Context) {
	var req model.ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		req.URL = "https://" + req.URL
	}

	code := utils.GenerateShortCode(6)

	link := &model.ShortLink{
		Code:          code,
		OriginalURL:   req.URL,
		CreatedAt:     time.Now(),
		ExpiresAt:     req.ExpiresAt,
		MaxVisits:     req.MaxVisits,
		CurrentVisits: 0,
		CreatedIP:     c.ClientIP(),
	}

	ctx := context.Background()
	if err := h.repo.CreateShortLink(ctx, link); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create short link"})
		return
	}

	shortURL := "http://" + c.Request.Host + "/" + code

	c.JSON(http.StatusOK, model.ShortenResponse{
		ShortURL:    shortURL,
		Code:        code,
		OriginalURL: req.URL,
		ExpiresAt:   req.ExpiresAt,
	})
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")
	if code == "" || len(code) != 6 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Invalid short code"})
		return
	}

	ctx := context.Background()
	link, err := h.repo.GetShortLink(ctx, code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Short link not found"})
		return
	}

	if link.ExpiresAt != nil && time.Now().After(*link.ExpiresAt) {
		c.JSON(http.StatusGone, gin.H{"error": "Short link has expired"})
		return
	}

	if link.MaxVisits > 0 && link.CurrentVisits >= link.MaxVisits {
		c.JSON(http.StatusGone, gin.H{"error": "Short link has reached maximum visits"})
		return
	}

	log := &model.AccessLog{
		Code:       code,
		AccessedAt: time.Now(),
		IP:         c.ClientIP(),
		Referer:    c.Request.Referer(),
		UserAgent:  c.Request.UserAgent(),
	}
	h.repo.CreateAccessLog(ctx, log)
	h.repo.IncrementVisits(ctx, code)

	c.Redirect(http.StatusFound, link.OriginalURL)
}

func (h *Handler) GetStats(c *gin.Context) {
	code := c.Param("code")
	ctx := context.Background()

	totalClicks, _ := h.repo.GetTotalClicks(ctx, code)
	dailyTrends, _ := h.repo.GetDailyTrends(ctx, code)
	topReferers, _ := h.repo.GetTopReferers(ctx, code)
	geoDistribution, _ := h.repo.GetGeoDistribution(ctx, code)

	c.JSON(http.StatusOK, model.StatsResponse{
		TotalClicks:     totalClicks,
		DailyTrends:     dailyTrends,
		TopReferers:     topReferers,
		GeoDistribution: geoDistribution,
	})
}

func (h *Handler) GetAllLinks(c *gin.Context) {
	ctx := context.Background()
	links, err := h.repo.GetAllShortLinks(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get short links: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, links)
}

type DeleteRequest struct {
	Codes []string `json:"codes" binding:"required"`
}

func (h *Handler) DeleteLinks(c *gin.Context) {
	var req DeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx := context.Background()
	if err := h.repo.DeleteShortLinks(ctx, req.Codes); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete short links"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Short links deleted successfully"})
}
