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

func FetchAllArticles(c *gin.Context) {
	articles := make([]models.Article, 0)

	if err := config.DB.Find(&articles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching articles."})
		return
	}

	c.JSON(http.StatusOK, articles)
}

func CreateArticle(c *gin.Context) {
	title := c.PostForm("title")
	content := c.PostForm("content")
	tags := c.PostFormArray("tags")

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image is required"})
		return
	}

	uploadDir := "uploads/images/articles"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
	}

	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), filepath.Base(file.Filename))
	filePath := filepath.Join(uploadDir, filename)

	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image"})
	}

	imagePath := filePath
	article := models.Article{
		Title:     title,
		Image:     imagePath,
		Content:   content,
		Tags:      tags,
		ReadCount: 0,
	}

	if err := config.DB.Create(&article).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create article"})
		return
	}

	c.JSON(http.StatusCreated, article)
}

func FetchArticleById(c *gin.Context) {
	articleId := c.Param("articleI")
	var article models.Article

	if err := config.DB.First(&article, articleId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	config.DB.Model(&article).Update("read_count", article.ReadCount+1)

	c.JSON(http.StatusOK, article)
}

func UpdateArticle(c *gin.Context) {
	articleId := c.Param("articleId")
	var article models.Article

	if err := config.DB.First(&article, articleId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	var input struct {
		Title   string   `json:"title"`
		Image   string   `json:"image"`
		Content string   `json:"content"`
		Tags    []string `json:"tags"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	article.Title = input.Title
	article.Image = input.Image
	article.Content = input.Content
	article.Tags = input.Tags

	if err := config.DB.Save(&article).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update article."})
		return
	}

	c.JSON(http.StatusOK, article)
}

func DeleteArticle(c *gin.Context) {
	articleId := c.Param("articleId")
	var article models.Article

	if err := config.DB.First(&article, articleId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	if err := config.DB.Delete(&article).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete article."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Article deleted"})
}
