package controllers

import (
	"github.com/MaverickPoly/altair-code/config"
	"github.com/MaverickPoly/altair-code/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

func FetchAllLessons(c *gin.Context) {
	lessons := make([]models.Lesson, 0)

	if err := config.DB.
		Preload("Course").
		Preload("Completes").
		Preload("Course.Comments").
		Preload("Course.Language").
		Find(&lessons).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch lessons"})
		return
	}

	c.JSON(http.StatusOK, lessons)
}

func CreateLesson(c *gin.Context) {
	var input struct {
		Title        string `json:"title"`
		Slug         string `json:"slug"`
		Content      string `json:"content"`
		LessonNumber uint   `json:"lesson_number"`
		VideoUrl     string `json:"video_url"`
		CourseID     uint   `json:"course_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	lesson := models.Lesson{
		Title:        input.Title,
		Slug:         input.Slug,
		Content:      input.Content,
		LessonNumber: input.LessonNumber,
		VideoUrl:     input.VideoUrl,
		CourseID:     input.CourseID,
	}

	if err := config.DB.Create(&lesson).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create lesson"})
		return
	}

	c.JSON(http.StatusCreated, lesson)
}

func FetchLessonByID(c *gin.Context) {
	lessonId := c.Param("lessonId")
	var lesson models.Lesson

	if err := config.DB.
		Preload("Course").
		Preload("Completes").
		Preload("Course.Comments").
		Preload("Course.Language").
		First(&lesson, lessonId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		return
	}

	c.JSON(http.StatusOK, lesson)
}

func UpdateLesson(c *gin.Context) {
	lessonId := c.Param("lessonId")
	var lesson models.Lesson

	if err := config.DB.First(&lesson, lessonId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		return
	}

	var input struct {
		Title        string `json:"title"`
		Slug         string `json:"slug"`
		Content      string `json:"content"`
		LessonNumber uint   `json:"lesson_number"`
		VideoUrl     string `json:"video_url"`
		CourseID     uint   `json:"course_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	lesson.Title = input.Title
	lesson.Slug = input.Slug
	lesson.Content = input.Content
	lesson.LessonNumber = input.LessonNumber
	lesson.VideoUrl = input.VideoUrl
	lesson.CourseID = input.CourseID

	if err := config.DB.Save(&lesson).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update lesson"})
		return
	}

	c.JSON(http.StatusOK, lesson)
}

func DeleteLesson(c *gin.Context) {
	lessonId := c.Param("lessonId")
	var lesson models.Lesson

	if err := config.DB.First(&lesson, lessonId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
		return
	}

	if err := config.DB.Delete(&lesson).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete lesson"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Lesson deleted"})
}
