package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"shortlink/internal/models"
)

type Repository struct {
	db *sqlx.DB
}

func New(databaseURL string) (*Repository, error) {
	db, err := sqlx.Connect("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &Repository{db: db}, nil
}

func (r *Repository) Close() error {
	return r.db.Close()
}

func (r *Repository) CreateShortLink(link *models.ShortLink) error {
	query := `
		INSERT INTO short_links (code, original_url, expires_at, max_clicks, created_by_ip)
		VALUES (:code, :original_url, :expires_at, :max_clicks, :created_by_ip)
		RETURNING id, created_at, click_count, is_active
	`

	rows, err := r.db.NamedQuery(query, link)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		return rows.StructScan(link)
	}
	return fmt.Errorf("failed to create short link")
}

func (r *Repository) GetShortLinkByCode(code string) (*models.ShortLink, error) {
	var link models.ShortLink
	query := `SELECT * FROM short_links WHERE code = $1`
	err := r.db.Get(&link, query, code)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &link, nil
}

func (r *Repository) IncrementClickCount(id int) error {
	query := `UPDATE short_links SET click_count = click_count + 1 WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *Repository) DeactivateShortLink(id int) error {
	query := `UPDATE short_links SET is_active = false WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

func (r *Repository) CreateClickLog(log *models.ClickLog) error {
	query := `
		INSERT INTO click_logs (short_link_id, referer, user_agent, ip_address, country)
		VALUES (:short_link_id, :referer, :user_agent, :ip_address, :country)
		RETURNING id, clicked_at
	`

	rows, err := r.db.NamedQuery(query, log)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		return rows.StructScan(log)
	}
	return fmt.Errorf("failed to create click log")
}

func (r *Repository) GetStatsByCode(code string) (*models.StatsResponse, error) {
	var link models.ShortLink
	query := `SELECT * FROM short_links WHERE code = $1`
	err := r.db.Get(&link, query, code)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	stats := &models.StatsResponse{
		Code:        link.Code,
		OriginalURL: link.OriginalURL,
		TotalClicks: link.ClickCount,
		CreatedAt:   link.CreatedAt,
		MaxClicks:   link.MaxClicks,
		IsActive:    link.IsActive,
	}

	if link.ExpiresAt.Valid {
		stats.ExpiresAt = &link.ExpiresAt.Time
	}

	dailyQuery := `
		SELECT DATE(clicked_at) as date, COUNT(*) as count
		FROM click_logs
		WHERE short_link_id = $1 AND clicked_at >= NOW() - INTERVAL '30 days'
		GROUP BY DATE(clicked_at)
		ORDER BY date DESC
		LIMIT 30
	`
	var dailyStats []models.DailyStat
	err = r.db.Select(&dailyStats, dailyQuery, link.ID)
	if err != nil {
		return nil, err
	}
	stats.DailyTrend = dailyStats

	refererQuery := `
		SELECT COALESCE(NULLIF(referer, ''), 'Direct') as referer, COUNT(*) as count
		FROM click_logs
		WHERE short_link_id = $1
		GROUP BY COALESCE(NULLIF(referer, ''), 'Direct')
		ORDER BY count DESC
		LIMIT 5
	`
	var refererStats []models.RefererStat
	err = r.db.Select(&refererStats, refererQuery, link.ID)
	if err != nil {
		return nil, err
	}
	stats.TopReferers = refererStats

	geoQuery := `
		SELECT COALESCE(NULLIF(country, ''), 'Unknown') as country, COUNT(*) as count
		FROM click_logs
		WHERE short_link_id = $1
		GROUP BY COALESCE(NULLIF(country, ''), 'Unknown')
		ORDER BY count DESC
	`
	var geoStats []models.GeoStat
	err = r.db.Select(&geoStats, geoQuery, link.ID)
	if err != nil {
		return nil, err
	}
	stats.GeoDistribution = geoStats

	return stats, nil
}

func (r *Repository) GetAllShortLinks(limit, offset int) ([]models.ShortLinkListItem, error) {
	var links []models.ShortLinkListItem
	query := `
		SELECT id, code, original_url, created_at, click_count, is_active
		FROM short_links
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	err := r.db.Select(&links, query, limit, offset)
	return links, err
}

func (r *Repository) CountShortLinks() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM short_links`
	err := r.db.Get(&count, query)
	return count, err
}

func (r *Repository) DeleteShortLinks(ids []int) error {
	if len(ids) == 0 {
		return nil
	}

	query, args, err := sqlx.In(`DELETE FROM short_links WHERE id IN (?)`, ids)
	if err != nil {
		return err
	}

	query = r.db.Rebind(query)
	_, err = r.db.Exec(query, args...)
	return err
}

func (r *Repository) CountLinksByIP(ip string, since time.Time) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM short_links WHERE created_by_ip = $1 AND created_at > $2`
	err := r.db.Get(&count, query, ip, since)
	return count, err
}
