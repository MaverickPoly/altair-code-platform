package routes

import (
	"github.com/MaverickPoly/altair-code/controllers"
	"github.com/gin-gonic/gin"
)

func CommentRoutes(api *gin.RouterGroup) {
	router := api.Group("/comments")

	router.GET("/", controllers.FetchAllComments)
	router.GET("/:courseId", controllers.GetCommentsByCourse)
	router.POST("/:courseId", controllers.CreateComment)
	router.PUT("/:commentId", controllers.UpdateComment)
	router.DELETE("/:commentId", controllers.DeleteComment)

	// Comments of a course
	// Create Comment
	// Update Comment
	// Delete Comment
}
