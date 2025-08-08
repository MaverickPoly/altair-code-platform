package models

import "gorm.io/gorm"

type Comment struct {
	gorm.Model

	CourseID uint   `json:"course_id" gorm:"not null"`
	Course   Course `json:"course" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	UserID uint `json:"user_id" gorm:"not null"`
	User   User `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	Content string `json:"content" gorm:"type:text;not null"`
}
