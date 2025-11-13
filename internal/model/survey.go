package model

import "time"

type SurveyAnswer struct {
	ID        uint `gorm:"primaryKey"`
	ClientID  uint
	Question  string
	Answer    string
	CreatedAt time.Time
}
