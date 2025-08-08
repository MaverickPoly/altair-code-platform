package controllers

import (
	"github.com/MaverickPoly/altair-code/config"
	"github.com/MaverickPoly/altair-code/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func GetMe(c *gin.Context) {
	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	user.Password = ""
	c.JSON(http.StatusOK, user)
}

func FetchUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	user.Password = ""
	c.JSON(http.StatusOK, user)
}

func FetchLeaders(c *gin.Context) {
	leaders := make([]models.User, 0)

	if err := config.DB.Order("xp DESC").Limit(50).Find(&leaders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error fetching leaders"})
		return
	}

	for i := range leaders {
		leaders[i].Password = ""
	}

	c.JSON(http.StatusOK, leaders)
}

func UpdateUser(c *gin.Context) {
	userIdParam := c.Param("userId")
	authUserId := c.GetUint("user_id")

	targetUserId, err := strconv.Atoi(userIdParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user id"})
		return
	}

	if uint(targetUserId) != authUserId {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized to update this user"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, targetUserId).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var input struct {
		Bio      string `json:"bio"`
		Location string `json:"location"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	user.Bio = input.Bio
	user.Location = input.Location
	config.DB.Save(&user)

	user.Password = ""
	c.JSON(http.StatusOK, user)
}

func DeleteUser(c *gin.Context) {
	userIDParam := c.Param("userId")
	authUserID := c.GetUint("user_id")

	targetUserID, err := strconv.Atoi(userIDParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user id"})
		return
	}

	if uint(targetUserID) != authUserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized to delete this user"})
	}

	if err := config.DB.Delete(&models.User{}, targetUserID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}
