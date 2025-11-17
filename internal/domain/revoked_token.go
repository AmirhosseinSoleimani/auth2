package domain

import "time"

type RevokedToken struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	JIT       string    `gorm:"uniqueIndex;type:varchar(64);not null" json:"jti"`
	ExpiresAt time.Time `gorm:"index;not null" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}
