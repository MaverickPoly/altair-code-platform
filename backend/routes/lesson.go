package routes

import (
	"github.com/MaverickPoly/altair-code/controllers"
	"github.com/gin-gonic/gin"
)

func LessonRoutes(api *gin.RouterGroup) {
	router := api.Group("/lessons")

	router.GET("/", controllers.FetchAllLessons)
	router.POST("/", controllers.CreateLesson)
	router.GET("/:lessonId", controllers.FetchLessonByID)
	router.PUT("/:lessonId", controllers.UpdateLesson)
	router.DELETE("/:lessonId", controllers.DeleteLesson)
}
