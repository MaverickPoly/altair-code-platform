package controllers

import (
	"github.com/MaverickPoly/altair-code/config"
	"github.com/MaverickPoly/altair-code/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

func CompleteLesson(c *gin.Context) {
	var input struct {
		UserID   uint `json:"user_id" binding:"required"`
		LessonID uint `json:"lesson_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	completed := models.CompletedLesson{
		UserID:   input.UserID,
		LessonID: input.LessonID,
	}

	if err := config.DB.Create(&completed).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark lesson as completed"})
		return
	}

	c.JSON(http.StatusCreated, completed)
}

func UncompleteLesson(c *gin.Context) {
	var input struct {
		UserID   uint `json:"user_id" binding:"required"`
		LessonID uint `json:"lesson_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if err := config.DB.Where("user_id = ? AND lesson_id = ?", input.UserID, input.LessonID).
		Delete(&models.CompletedLesson{}).
		Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to uncomplete lesson"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Completed lesson"})
}

func GetCompletedLessonsByUser(c *gin.Context) {
	userID := c.Param("user_id")
	var completed []models.CompletedLesson
	if err := config.DB.
		Preload("Lesson").Preload("User").
		Where("user_id = ?", userID).
		Find(&completed).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to complete lesson"})
		return
	}

	c.JSON(http.StatusOK, completed)
}
