package routes

import (
	"github.com/MaverickPoly/altair-code/controllers"
	"github.com/gin-gonic/gin"
)

func LanguageRoutes(api *gin.RouterGroup) {
	// Programming Languages
	router := api.Group("/languages")

	router.GET("/", controllers.FetchAllLanguages)
	router.POST("/", controllers.CreateLanguage)
	router.GET("/:id", controllers.FetchLanguageByID)
	router.PUT("/:id", controllers.UpdateLanguage)
	router.DELETE("/:id", controllers.DeleteLanguage)
}
