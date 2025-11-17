package domain

import "time"

type ApiErrorLog struct {
	ID         int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	Route      string    `gorm:"type:text;not null" json:"route"`
	Method     string    `gorm:"type:varchar(10);not null" json:"method"`
	StatusCode int       `gorm:"not null" json:"status_code"`
	Message    string    `gorm:"type:text;not null" json:"message"`
	Stack      string    `gorm:"type:text" json:"stack"`
	RequestID  string    `gorm:"type:varchar(64)" json:"request_id"`
	CreatedAt  time.Time `json:"created_at"`
}
