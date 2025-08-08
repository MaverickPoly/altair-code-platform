package models

import "gorm.io/gorm"

type Course struct {
	gorm.Model

	Title       string `json:"title" gorm:"type:varchar(150);not null"`
	Description string `json:"description" gorm:"type:text;not null"`
	Slug        string `json:"slug" gorm:"type:varchar(150);not null;uniqueIndex"`
	Image       string `json:"image" gorm:"type:varchar(255);not null"`
	Field       string `json:"field" gorm:"type:varchar(50);not null"`

	LanguageID uint     `json:"language_id" gorm:"not null"`
	Language   Language `json:"language" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	Lessons  []Lesson  `json:"lessons"`
	Comments []Comment `json:"comments"`
}
