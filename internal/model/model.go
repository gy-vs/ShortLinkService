package model

import "time"

type ShortLink struct {
	Code         string     `json:"code"`
	OriginalURL  string     `json:"original_url"`
	CreatedAt    time.Time  `json:"created_at"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	MaxVisits    int        `json:"max_visits"`
	CurrentVisits int       `json:"current_visits"`
	CreatedIP    string     `json:"-"`
}

type AccessLog struct {
	ID         string    `json:"id"`
	Code       string    `json:"code"`
	AccessedAt time.Time `json:"accessed_at"`
	IP         string    `json:"ip,omitempty"`
	Referer    string    `json:"referer,omitempty"`
	UserAgent  string    `json:"user_agent,omitempty"`
	Country    string    `json:"country,omitempty"`
	Region     string    `json:"region,omitempty"`
	City       string    `json:"city,omitempty"`
}

type StatsResponse struct {
	TotalClicks    int                    `json:"total_clicks"`
	DailyTrends    map[string]int         `json:"daily_trends"`
	TopReferers    []RefererCount         `json:"top_referers"`
	GeoDistribution map[string]GeoCount   `json:"geo_distribution"`
}

type RefererCount struct {
	Referer string `json:"referer"`
	Count   int    `json:"count"`
}

type GeoCount struct {
	Country string `json:"country"`
	Count   int    `json:"count"`
}

type ShortenRequest struct {
	URL         string     `json:"url" binding:"required"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	MaxVisits   int        `json:"max_visits,omitempty"`
}

type ShortenResponse struct {
	ShortURL    string     `json:"short_url"`
	Code        string     `json:"code"`
	OriginalURL string     `json:"original_url"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}
