package controller

import (
	"github.com/gin-gonic/gin"
	"log"
	"minIO/services"
	"net/http"
	"os"
)

type Controller struct {
	Services *services.Service
}

func NewController(service *services.Service) *Controller {
	return &Controller{Services: service}
}

func (ctrl *Controller) RegisterRoutes(router *gin.Engine) {
	router.POST("/upload", ctrl.UploadFile)
	router.GET("/download/:filename", ctrl.DownloadFile)
}

func (ctrl *Controller) UploadFile(c *gin.Context) {
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		log.Println("Error reading file:", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Could not read file"})
		return
	}

	tempFile, err := os.CreateTemp("", "upload-*.tmp")
	if err != nil {
		log.Println("Error creating temp file:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create temp file"})
		return
	}
	defer tempFile.Close()

	_, err = tempFile.ReadFrom(file)
	if err != nil {
		log.Println("Error writing file to temp:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not write to temp file"})
		return
	}

	err = ctrl.Services.UploadFile(tempFile, c.PostForm("original_name"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "File upload failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "File uploaded successfully"})
}

func (ctrl *Controller) DownloadFile(c *gin.Context) {
	filename := c.Param("filename")

	object, err := ctrl.Services.DownloadFile(filename)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}
	c.DataFromReader(http.StatusOK, -1, "application/octet-stream", object, nil)
}
