package services

import (
	"log"
	"minIO/config"
	"minIO/models"
	"os"

	"github.com/minio/minio-go/v7"
)

type Service struct {
	MinioClient *minio.Client
}

func NewService(minioClient *minio.Client) *Service {
	return &Service{MinioClient: minioClient}
}

func (s *Service) UploadFile(file *os.File, originalName string) error {
	// Загружаем файл в MinIO
	_, err := s.MinioClient.FPutObject("mybucket", originalName, file.Name(), minio.PutObjectOptions{ContentType: "application/octet-stream"})
	if err != nil {
		log.Println("Error uploading file to MinIO:", err)
		return err
	}

	// Получаем информацию о файле
	fileInfo, err := file.Stat()
	if err != nil {
		log.Println("Error getting file info:", err)
		return err
	}

	// Сохраняем метаданные в PostgreSQL
	newFile := models.File{
		OriginalName: originalName,
		Size:         fileInfo.Size(),
		MinioPath:    "mybucket/" + originalName,
	}
	err = config.DB.Create(&newFile).Error
	if err != nil {
		log.Println("Error saving file metadata to PostgreSQL:", err)
		return err
	}

	return nil
}

func (s *Service) DownloadFile(filename string) (*minio.Object, error) {
	var file models.File
	err := config.DB.Where("original_name = ?", filename).First(&file).Error
	if err != nil {
		log.Println("File not found in database:", err)
		return nil, err
	}

	object, err := s.MinioClient.GetObject("mybucket", file.OriginalName, minio.GetObjectOptions{})
	if err != nil {
		log.Println("Error downloading file from MinIO:", err)
		return nil, err
	}

	return object, nil
}
