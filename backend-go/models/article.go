package models

import "gorm.io/gorm"

type Article struct {
	gorm.Model
	Title     string   `json:"title" gorm:"type:varchar(255);not null"`
	Image     string   `json:"image" gorm:"type:varchar(255);not null"`
	Content   string   `json:"content" gorm:"type:text;not null"`
	Tags      []string `json:"tags" gorm:"type:text[]"`
	ReadCount uint     `json:"read_count" gorm:"not null;default:0"`
}
