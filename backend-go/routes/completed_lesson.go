package routes

import (
	"github.com/MaverickPoly/altair-code/controllers"
	"github.com/gin-gonic/gin"
)

func CompletedLessonRoutes(api *gin.RouterGroup) {
	router := api.Group("/completed-lessons")

	router.POST("/", controllers.CompleteLesson)
	router.DELETE("/", controllers.UncompleteLesson)
	router.GET("/user/:user_id", controllers.GetCompletedLessonsByUser)
}
