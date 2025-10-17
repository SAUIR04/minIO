package main

import (
	"github.com/gin-gonic/gin"
	"minIO/config"      // Замените на актуальный путь
	"minIO/controllers" // Замените на актуальный путь
	"minIO/services"    // Замените на актуальный путь
)

func main() {
	// Инициализация MinIO клиента
	config.InitMinioClient()

	// Создание сервиса с MinIO клиентом
	minioService := service.NewService(config.MinioClient)

	// Создание контроллера с сервисом
	controller := controllers.NewController(minioService)

	// Инициализация Gin
	r := gin.Default()

	// Регистрируем маршруты
	controller.RegisterRoutes(r)

	// Запуск сервера
	r.Run(":8080")
}
