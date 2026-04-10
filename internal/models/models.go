package models

import (
	"database/sql"
	"time"
)

type ShortLink struct {
	ID           int          `json:"id" db:"id"`
	Code         string       `json:"code" db:"code"`
	OriginalURL  string       `json:"original_url" db:"original_url"`
	CreatedAt    time.Time    `json:"created_at" db:"created_at"`
	ExpiresAt    sql.NullTime `json:"expires_at" db:"expires_at"`
	MaxClicks    int          `json:"max_clicks" db:"max_clicks"`
	ClickCount   int          `json:"click_count" db:"click_count"`
	IsActive     bool         `json:"is_active" db:"is_active"`
	CreatedByIP  string       `json:"created_by_ip" db:"created_by_ip"`
}

type ClickLog struct {
	ID           int       `json:"id" db:"id"`
	ShortLinkID  int       `json:"short_link_id" db:"short_link_id"`
	ClickedAt    time.Time `json:"clicked_at" db:"clicked_at"`
	Referer      string    `json:"referer" db:"referer"`
	UserAgent    string    `json:"user_agent" db:"user_agent"`
	IPAddress    string    `json:"ip_address" db:"ip_address"`
	Country      string    `json:"country" db:"country"`
}

type CreateShortLinkRequest struct {
	URL         string     `json:"url" binding:"required,url"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	MaxClicks   int        `json:"max_clicks,omitempty"`
}

type ShortenResponse struct {
	Code        string    `json:"code"`
	ShortURL    string    `json:"short_url"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	MaxClicks   int       `json:"max_clicks,omitempty"`
}

type StatsResponse struct {
	Code           string            `json:"code"`
	OriginalURL    string            `json:"original_url"`
	TotalClicks    int               `json:"total_clicks"`
	CreatedAt      time.Time         `json:"created_at"`
	ExpiresAt      *time.Time        `json:"expires_at,omitempty"`
	MaxClicks      int               `json:"max_clicks,omitempty"`
	IsActive       bool              `json:"is_active"`
	DailyTrend     []DailyStat       `json:"daily_trend"`
	TopReferers    []RefererStat     `json:"top_referers"`
	GeoDistribution []GeoStat        `json:"geo_distribution"`
}

type DailyStat struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

type RefererStat struct {
	Referer string `json:"referer"`
	Count   int    `json:"count"`
}

type GeoStat struct {
	Country string `json:"country"`
	Count   int    `json:"count"`
}

type ShortLinkListItem struct {
	ID          int        `json:"id" db:"id"`
	Code        string     `json:"code" db:"code"`
	OriginalURL string     `json:"original_url" db:"original_url"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	ClickCount  int        `json:"click_count" db:"click_count"`
	IsActive    bool       `json:"is_active" db:"is_active"`
}
