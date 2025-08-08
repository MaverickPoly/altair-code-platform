package controllers

import (
	"fmt"
	"github.com/MaverickPoly/altair-code/config"
	"github.com/MaverickPoly/altair-code/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func FetchAllCourses(c *gin.Context) {
	courses := make([]models.Course, 0)

	if err := config.DB.
		Preload("Language").
		Preload("Lessons").
		Preload("Comments").
		Preload("Comments.User").
		Find(&courses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch courses"})
		return
	}

	c.JSON(http.StatusOK, courses)
}

func CreateCourse(c *gin.Context) {
	title := c.PostForm("title")
	description := c.PostForm("description")
	slug := c.PostForm("slug")
	field := c.PostForm("field")
	languageIDStr := c.PostForm("languageId")

	var languageID uint
	if _, err := fmt.Sscanf(languageIDStr, "%d", languageID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid languageId"})
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Image file is required"})
		return
	}

	uploadDir := "uploads/images/courses"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create directory"})
		return
	}

	timestamp := time.Now().Unix()
	fileExt := filepath.Ext(file.Filename)
	newFileName := fmt.Sprintf("%d_%s", timestamp, fileExt)
	filePath := filepath.Join(uploadDir, newFileName)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save uploaded image"})
		return
	}

	course := models.Course{
		Title:       title,
		Description: description,
		Slug:        slug,
		Image:       filePath,
		Field:       field,
	}

	if err := config.DB.Create(&course).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save course"})
		return
	}

	c.JSON(http.StatusOK, course)
}

func FetchCourseById(c *gin.Context) {
	courseId := c.Param("courseId")
	var course models.Course

	if err := config.DB.
		Preload("Language").
		Preload("Lessons").
		Preload("Comments").
		Preload("Comments.User").
		First(&course, courseId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	c.JSON(http.StatusOK, course)
}

func UpdateCourse(c *gin.Context) {
	courseId := c.Param("courseId")
	var course models.Course

	if err := config.DB.First(&course, courseId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	var input struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Slug        string `json:"slug"`
		Image       string `json:"image"`
		Field       string `json:"field"`
		LanguageID  uint   `json:"language_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	course.Title = input.Title
	course.Description = input.Description
	course.Slug = input.Slug
	course.Image = input.Image
	course.Field = input.Field
	course.LanguageID = input.LanguageID

	if err := config.DB.Save(&course).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update course"})
		return
	}

	c.JSON(http.StatusOK, course)
}

func DeleteCourse(c *gin.Context) {
	courseId := c.Param("courseId")
	var course models.Course

	if err := config.DB.First(&course, courseId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
		return
	}

	if err := config.DB.Delete(&course).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete course"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Course deleted"})
}
