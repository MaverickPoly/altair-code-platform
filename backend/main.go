package main

import (
	"fmt"
	"github.com/MaverickPoly/altair-code/config"
	"github.com/MaverickPoly/altair-code/routes"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"os"
)

func main() {
	godotenv.Load()
	config.SetupLogger()
	config.ConnectDB()

	PORT := os.Getenv("PORT")

	app := gin.Default()
	app.MaxMultipartMemory = 4 << 20 // 4 MB
	app.Static("/uploads", "./uploads")
	routes.SetupRoutes(app)

	app.Run(fmt.Sprintf(":%v", PORT))
}
