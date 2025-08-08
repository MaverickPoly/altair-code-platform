package controllers

import (
	"github.com/MaverickPoly/altair-code/config"
	"github.com/MaverickPoly/altair-code/models"
	"github.com/MaverickPoly/altair-code/utils"
	"github.com/gin-gonic/gin"
	"net/http"
	"os"
)

func Register(c *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Bio      string `json:"bio"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	hashed, _ := utils.HashPassword(input.Password)
	user := models.User{
		Username: input.Username,
		Email:    input.Email,
		Password: string(hashed),
		Bio:      input.Bio,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User with that username or email already exists!"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User created successfully!"})
}

func Login(c *gin.Context) {
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, "username = ?", input.Username).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found!"})
		return
	}

	if !utils.CheckPasswordHash(input.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Wrong password!"})
		return
	}

	token, _ := utils.GenerateToken(user.ID)
	domain := os.Getenv("localhost")
	c.SetCookie("accessToken", token, 3600*24*7, "/", domain, false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Login successful!"})
}

func Logout(c *gin.Context) {
	domain := os.Getenv("localhost")
	c.SetCookie("accessToken", "", -1, "/", domain, false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out!"})
}
