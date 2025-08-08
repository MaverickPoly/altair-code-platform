package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `json:"username" gorm:"type:varchar(20);not null;uniqueIndex"`
	Email    string `json:"email" gorm:"type:varchar(40);not null;uniqueIndex"`
	Password string `json:"password" gorm:"type:varchar(300);not null"`
	Bio      string `json:"bio" gorm:"type:text;not null"`
	Location string `json:"location" gorm:"type:varchar(50);not null"`
	XP       int    `json:"xp" gorm:"not null;default:0"`

	Comments         []Comment         `json:"comments"`
	CompletedLessons []CompletedLesson `json:"completed_lessons"`
}
