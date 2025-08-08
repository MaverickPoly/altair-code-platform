package routes

import (
	"github.com/MaverickPoly/altair-code/controllers"
	"github.com/gin-gonic/gin"
)

func ArticleRoutes(api *gin.RouterGroup) {
	router := api.Group("/articles")
	router.GET("/", controllers.FetchAllArticles)
	router.POST("/", controllers.CreateArticle)
	router.GET("/:articleId", controllers.FetchArticleById)
	router.PUT("/:articleId", controllers.UpdateArticle)
	router.DELETE("/:articleId", controllers.DeleteArticle)
}
