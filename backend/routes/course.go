package routes

import (
	"github.com/MaverickPoly/altair-code/controllers"
	"github.com/gin-gonic/gin"
)

func CourseRoutes(api *gin.RouterGroup) {
	router := api.Group("/courses")

	router.GET("/", controllers.FetchAllCourses)
	router.POST("/", controllers.CreateCourse)
	router.GET("/:courseId", controllers.FetchCourseById)
	router.PUT("/:courseId", controllers.UpdateCourse)
	router.DELETE("/:courseId", controllers.DeleteCourse)
}
