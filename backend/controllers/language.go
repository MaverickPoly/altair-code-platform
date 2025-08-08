package controllers

import (
	"github.com/MaverickPoly/altair-code/config"
	"github.com/MaverickPoly/altair-code/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

func FetchAllLanguages(c *gin.Context) {
	languages := make([]models.Language, 0)
	if err := config.DB.
		Preload("Courses").
		Preload("Courses.Lessons").
		Preload("Courses.Comments").
		Preload("Courses.Comments.User").
		Find(&languages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch all languages"})
		return
	}

	c.JSON(http.StatusOK, languages)
}

func CreateLanguage(c *gin.Context) {
	var input struct {
		Title       string `json:"title"`
		Slug        string `json:"slug"`
		Image       string `json:"image"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	language := models.Language{
		Title:       input.Title,
		Slug:        input.Slug,
		Image:       input.Image,
		Description: input.Description,
	}
	if err := config.DB.Create(&language).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create language"})
		return
	}

	c.JSON(http.StatusCreated, language)
}

func FetchLanguageByID(c *gin.Context) {
	languageId := c.Param("languageId")
	var language models.Language

	if err := config.DB.
		Preload("Courses").
		Preload("Courses.Lessons").
		Preload("Courses.Comments").
		Preload("Courses.Comments.User").
		First(&language, languageId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Language not found"})
		return
	}

	c.JSON(http.StatusOK, language)
}

func UpdateLanguage(c *gin.Context) {
	languageId := c.Param("languageId")
	var language models.Language

	if err := config.DB.First(&language, languageId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Language not found"})
		return
	}

	var input struct {
		Title       string `json:"title"`
		Slug        string `json:"slug"`
		Image       string `json:"image"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	language.Title = input.Title
	language.Slug = input.Slug
	language.Image = input.Image
	language.Description = input.Description

	if err := config.DB.Save(&language).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update language"})
		return
	}

	c.JSON(http.StatusOK, language)
}

func DeleteLanguage(c *gin.Context) {
	languageId := c.Param("languageId")
	var language models.Language

	if err := config.DB.First(&language, languageId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Language not found"})
		return
	}

	if err := config.DB.Delete(&language).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete language"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Language deleted"})
}
