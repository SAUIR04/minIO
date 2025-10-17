package main

import (
	"log"
	"minIO/config"
	"minIO/controllers"
	"minIO/services"
	"net/http"
)

func main() {

	db, err := config.InitDB()
	if err != nil {
		log.Fatal("Error initializing database:", err)
	}
	minioClient, err := config.InitMinio()
	if err != nil {
		log.Fatal("Error initializing MinIO:", err)
	}
	fileService := services.NewFileService(minioClient, db)
	fileController := controllers.NewFileController(fileService)

	http.HandleFunc("/upload", fileController.Upload)
	http.HandleFunc("/download", fileController.Download)

	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
