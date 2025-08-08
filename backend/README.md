```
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
```

```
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
```

```
package models

import "gorm.io/gorm"

type CompletedLesson struct {
	gorm.Model
	UserID uint `json:"user_id" gorm:"not null"`
	User   User `json:"user" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	LessonID uint   `json:"lesson_id" gorm:"not null"`
	Lesson   Lesson `json:"lesson" gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
}
```

```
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
```