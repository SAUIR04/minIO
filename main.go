package main

import (
	"github.com/gin-gonic/gin"
	"log"
	"minIO/config"
	"minIO/controllers"
	"minIO/services"
)

func main() {
	config.InitMinioClient()
	config.InitPostgres()

	minioService := services.NewService(config.MinioClient)
	controller := controllers.NewController(minioService)
	
	r := gin.Default()
	controller.RegisterRoutes(r)
	r.Run(":8080")
}
