package repository

import (
	"context"
	"shortlink/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateShortLink(ctx context.Context, link *model.ShortLink) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO short_links (code, original_url, expires_at, max_visits, current_visits, created_ip)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		link.Code, link.OriginalURL, link.ExpiresAt, link.MaxVisits, link.CurrentVisits, link.CreatedIP,
	)
	return err
}

func (r *Repository) GetShortLink(ctx context.Context, code string) (*model.ShortLink, error) {
	var link model.ShortLink
	err := r.db.QueryRow(ctx,
		`SELECT code, original_url, created_at, expires_at, max_visits, current_visits, host(created_ip) as created_ip
		 FROM short_links WHERE code = $1`,
		code,
	).Scan(
		&link.Code, &link.OriginalURL, &link.CreatedAt, &link.ExpiresAt,
		&link.MaxVisits, &link.CurrentVisits, &link.CreatedIP,
	)
	if err != nil {
		return nil, err
	}
	return &link, nil
}

func (r *Repository) IncrementVisits(ctx context.Context, code string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE short_links SET current_visits = current_visits + 1 WHERE code = $1`,
		code,
	)
	return err
}

func (r *Repository) CreateAccessLog(ctx context.Context, log *model.AccessLog) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO access_logs (code, accessed_at, ip, referer, user_agent, country, region, city)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		log.Code, log.AccessedAt, log.IP, log.Referer, log.UserAgent, log.Country, log.Region, log.City,
	)
	return err
}

func (r *Repository) GetTotalClicks(ctx context.Context, code string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(*) FROM access_logs WHERE code = $1`,
		code,
	).Scan(&count)
	return count, err
}

func (r *Repository) GetDailyTrends(ctx context.Context, code string) (map[string]int, error) {
	rows, err := r.db.Query(ctx,
		`SELECT DATE(accessed_at) as day, COUNT(*) as count
		 FROM access_logs WHERE code = $1
		 GROUP BY day ORDER BY day DESC LIMIT 30`,
		code,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	trends := make(map[string]int)
	for rows.Next() {
		var day string
		var count int
		if err := rows.Scan(&day, &count); err != nil {
			return nil, err
		}
		trends[day] = count
	}
	return trends, nil
}

func (r *Repository) GetTopReferers(ctx context.Context, code string) ([]model.RefererCount, error) {
	rows, err := r.db.Query(ctx,
		`SELECT referer, COUNT(*) as count
		 FROM access_logs WHERE code = $1 AND referer IS NOT NULL AND referer != ''
		 GROUP BY referer ORDER BY count DESC LIMIT 5`,
		code,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var referers []model.RefererCount
	for rows.Next() {
		var r model.RefererCount
		if err := rows.Scan(&r.Referer, &r.Count); err != nil {
			return nil, err
		}
		referers = append(referers, r)
	}
	return referers, nil
}

func (r *Repository) GetGeoDistribution(ctx context.Context, code string) (map[string]model.GeoCount, error) {
	rows, err := r.db.Query(ctx,
		`SELECT country, COUNT(*) as count
		 FROM access_logs WHERE code = $1 AND country IS NOT NULL AND country != ''
		 GROUP BY country ORDER BY count DESC`,
		code,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	geo := make(map[string]model.GeoCount)
	for rows.Next() {
		var country string
		var count int
		if err := rows.Scan(&country, &count); err != nil {
			return nil, err
		}
		geo[country] = model.GeoCount{Country: country, Count: count}
	}
	return geo, nil
}

func (r *Repository) GetAllShortLinks(ctx context.Context) ([]model.ShortLink, error) {
	rows, err := r.db.Query(ctx,
		`SELECT code, original_url, created_at, expires_at, max_visits, current_visits, host(created_ip) as created_ip
		 FROM short_links ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []model.ShortLink
	for rows.Next() {
		var link model.ShortLink
		if err := rows.Scan(
			&link.Code, &link.OriginalURL, &link.CreatedAt, &link.ExpiresAt,
			&link.MaxVisits, &link.CurrentVisits, &link.CreatedIP,
		); err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, nil
}

func (r *Repository) DeleteShortLinks(ctx context.Context, codes []string) error {
	for _, code := range codes {
		_, err := r.db.Exec(ctx, `DELETE FROM short_links WHERE code = $1`, code)
		if err != nil {
			return err
		}
	}
	return nil
}
