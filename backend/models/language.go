package models

import "gorm.io/gorm"

type Language struct {
	gorm.Model
	Title       string `json:"title" gorm:"type:varchar(100);not null;uniqueIndex"`
	Slug        string `json:"slug" gorm:"type:varchar(100);not null;uniqueIndex"`
	Image       string `json:"image" gorm:"type:varchar(255);not null"` // static path in frontend
	Description string `json:"description" gorm:"type:text;not null"`

	Courses []Course `json:"courses"`
}
