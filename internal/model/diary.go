package model

import "time"

type DiaryEntry struct {
	ID        uint `gorm:"primaryKey"`
	ClientID  uint
	Type      string // "text" или "photo"
	Content   string // текст или FileID
	CreatedAt time.Time
}
