package controller

import (
	"github.com/gin-gonic/gin"
	"minIO/services" // Замените на актуальный путь
)

// Controller - структура для обработки запросов
type Controller struct {
	Services *services.Service
}

// NewController - создает новый экземпляр Controller
func NewController(service *services.Service) *Controller {
	return &Controller{
		Service: service,
	}
}

// RegisterRoutes - регистрирует маршруты
func (ctrl *Controller) RegisterRoutes(router *gin.Engine) {
	router.POST("/upload", ctrl.Service.UploadFile)
	router.GET("/download/:filename", ctrl.Service.DownloadFile)
}
