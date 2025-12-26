package main

import (
	"rest-api/config"
	"rest-api/models"
	"rest-api/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	config.ConnectDB()

	config.DB.AutoMigrate(&models.User{})

	routes.Routes(r)

	r.Run(":3000")
}
