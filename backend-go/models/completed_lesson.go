package models

import "gorm.io/gorm"

type CompletedLesson struct {
	gorm.Model
	UserID uint `json:"user_id" gorm:"not null"`
	User   User `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	LessonID uint   `json:"lesson_id" gorm:"not null"`
	Lesson   Lesson `json:"lesson" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
