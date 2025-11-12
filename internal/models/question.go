package models

import "time"

type Question struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`

	// Answers - связь один-ко-многим
	Answers []Answer `json:"answers,omitempty" gorm:"constraint:OnDelete:CASCADE;"`
}
