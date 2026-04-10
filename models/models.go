package models

import (
	"time"
	"gorm.io/gorm"
)

type ShortURL struct {
	ID             uint           `gorm:"primaryKey"`
	Code           string         `gorm:"uniqueIndex;size:10;not null"`
	OriginalURL    string         `gorm:"size:2048;not null"`
	ExpiresAt      *time.Time     `gorm:"index"`
	MaxVisits      int            `gorm:"default:0"` // 0 means unlimited
	VisitCount     int            `gorm:"default:0"`
	CreatedAt      time.Time      `gorm:"index"`
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

type Visit struct {
	ID         uint      `gorm:"primaryKey"`
	ShortURLID uint      `gorm:"index;not null"`
	ShortURL   ShortURL  `gorm:"foreignKey:ShortURLID"`
	IP         string    `gorm:"size:45;index"`
	Referer    string    `gorm:"size:2048"`
	UserAgent  string    `gorm:"size:1024"`
	Country    string    `gorm:"size:100"`
	City       string    `gorm:"size:100"`
	CreatedAt  time.Time `gorm:"index"`
}

type IPRateLimit struct {
	ID        uint      `gorm:"primaryKey"`
	IP        string    `gorm:"uniqueIndex;size:45;not null"`
	Count     int       `gorm:"default:0"`
	WindowStart time.Time `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
