package routes

import (
	"github.com/MaverickPoly/altair-code/controllers"
	"github.com/gin-gonic/gin"
)

func UserRoutes(api *gin.RouterGroup) {
	router := api.Group("/users")
	router.GET("/me", controllers.GetMe)
	router.GET("/:userId", controllers.FetchUser)
	router.GET("/leaders", controllers.FetchLeaders)
	router.PUT("/:userId", controllers.UpdateUser)
	router.DELETE("/:userId", controllers.DeleteUser)
}
