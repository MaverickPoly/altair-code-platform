package models

import "gorm.io/gorm"

type Lesson struct {
	gorm.Model

	Title        string `json:"title" gorm:"type:varchar(150);not null"`
	Slug         string `json:"slug" gorm:"type:varchar(150);not null;uniqueIndex"`
	Content      string `json:"content" gorm:"type:text;not null"`
	LessonNumber uint   `json:"lesson_number" gorm:"not null"`
	VideoUrl     string `json:"video_url" gorm:"type:varchar(255);not null"`

	CourseID uint   `json:"course_id" gorm:"not null"`
	Course   Course `json:"course" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	Completes []CompletedLesson `json:"completed_lessons"`
}
