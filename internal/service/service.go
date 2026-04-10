package service

import (
	"database/sql"
	"fmt"
	"net/url"
	"strings"
	"time"

	"shortlink/internal/config"
	"shortlink/internal/models"
	"shortlink/internal/repository"
	"shortlink/internal/utils"
)

type Service struct {
	repo   *repository.Repository
	config *config.Config
}

func New(repo *repository.Repository, cfg *config.Config) *Service {
	return &Service{
		repo:   repo,
		config: cfg,
	}
}

func (s *Service) ShortenURL(req *models.CreateShortLinkRequest, clientIP string) (*models.ShortenResponse, error) {
	originalURL := req.URL
	if !strings.HasPrefix(originalURL, "http://") && !strings.HasPrefix(originalURL, "https://") {
		originalURL = "https://" + originalURL
	}

	if _, err := url.Parse(originalURL); err != nil {
		return nil, fmt.Errorf("invalid URL")
	}

	code := utils.GenerateCode()

	link := &models.ShortLink{
		Code:        code,
		OriginalURL: originalURL,
		CreatedByIP: clientIP,
	}

	if req.ExpiresAt != nil {
		link.ExpiresAt = sql.NullTime{Time: *req.ExpiresAt, Valid: true}
	}

	if req.MaxClicks > 0 {
		link.MaxClicks = req.MaxClicks
	}

	if err := s.repo.CreateShortLink(link); err != nil {
		return nil, fmt.Errorf("failed to create short link: %w", err)
	}

	resp := &models.ShortenResponse{
		Code:        link.Code,
		ShortURL:    fmt.Sprintf("%s/%s", s.config.BaseURL, link.Code),
		OriginalURL: link.OriginalURL,
		CreatedAt:   link.CreatedAt,
		MaxClicks:   link.MaxClicks,
	}

	if link.ExpiresAt.Valid {
		resp.ExpiresAt = &link.ExpiresAt.Time
	}

	return resp, nil
}

func (s *Service) GetOriginalURL(code string, referer, userAgent, ip, country string) (string, error) {
	link, err := s.repo.GetShortLinkByCode(code)
	if err != nil {
		return "", err
	}

	if link == nil {
		return "", fmt.Errorf("short link not found")
	}

	if !link.IsActive {
		return "", fmt.Errorf("short link is inactive")
	}

	if link.ExpiresAt.Valid && time.Now().After(link.ExpiresAt.Time) {
		s.repo.DeactivateShortLink(link.ID)
		return "", fmt.Errorf("short link has expired")
	}

	if link.MaxClicks > 0 && link.ClickCount >= link.MaxClicks {
		s.repo.DeactivateShortLink(link.ID)
		return "", fmt.Errorf("maximum clicks reached")
	}

	if err := s.repo.IncrementClickCount(link.ID); err != nil {
		return "", err
	}

	clickLog := &models.ClickLog{
		ShortLinkID: link.ID,
		Referer:     referer,
		UserAgent:   userAgent,
		IPAddress:   ip,
		Country:     country,
	}

	go s.repo.CreateClickLog(clickLog)

	return link.OriginalURL, nil
}

func (s *Service) GetStats(code string) (*models.StatsResponse, error) {
	return s.repo.GetStatsByCode(code)
}

func (s *Service) GetAllShortLinks(page, pageSize int) ([]models.ShortLinkListItem, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	links, err := s.repo.GetAllShortLinks(pageSize, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountShortLinks()
	if err != nil {
		return nil, 0, err
	}

	return links, total, nil
}

func (s *Service) DeleteShortLinks(ids []int) error {
	return s.repo.DeleteShortLinks(ids)
}

func (s *Service) CheckRateLimit(ip string) (bool, error) {
	oneMinuteAgo := time.Now().Add(-1 * time.Minute)
	count, err := s.repo.CountLinksByIP(ip, oneMinuteAgo)
	if err != nil {
		return false, err
	}
	return count < 10, nil
}
