package models

import "time"

type URL struct {
	ID          uint   `gorm:"primaryKey"`
	OriginalUrl string `gorm:"not null"`
	ShortCode   string `gorm:"uniqueIndex;not null"`
	ClickCount  int    `gorm:"default:0"`
	CreatedAt   time.Time
	ExpireAt    *time.Time
}
// we store ExpiresAt as a pointer to time.Time to allow for null values, indicating that the URL does not expire.