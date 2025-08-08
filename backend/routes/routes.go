package routes

import (
	"github.com/MaverickPoly/altair-code/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(app *gin.Engine) {
	api := app.Group("/api")
	api.Use(middleware.JWTAuthMiddleware())

	AuthRoutes(api)
	UserRoutes(api)
	ArticleRoutes(api)
	CommentRoutes(api)
	LanguageRoutes(api)
	CourseRoutes(api)
	LessonRoutes(api)
	CompletedLessonRoutes(api)
}
