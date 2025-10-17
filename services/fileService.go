package services

import (
	"context"
	"database/sql"
	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"io"
	"log"
	"minIO/models"
	"path/filepath"
	"strings"
	"time"
)

type FileService struct {
	MinioClient *minio.Client
	DB          *sql.DB
}

func NewFileService(minioClient *minio.Client, db *sql.DB) *FileService {
	return &FileService{MinioClient: minioClient, DB: db}
}

func (s *FileService) UploadFile(file io.Reader, filename string, size int64, contentType string) (*models.File, error) {
	id := uuid.New().String()
	ext := strings.ToLower(filepath.Ext(filename))
	name := id + ext

	_, err := s.MinioClient.PutObject(context.Background(), "files", name, file, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		log.Println("Error uploading file:", err)
		return nil, err
	}

	_, err = s.DB.Exec(
		"INSERT INTO files (id, name, original_name, size, content_type) VALUES ($1, $2, $3, $4, $5)",
		id, name, filename, size, contentType,
	)
	if err != nil {
		log.Println("Error saving file metadata:", err)
		return nil, err
	}

	return &models.File{
		ID:           id,
		Name:         name,
		OriginalName: filename,
		Size:         size,
		ContentType:  contentType,
		UploadedAt:   time.Now(),
	}, nil
}

func (s *FileService) GetFile(id string) (*minio.Object, string, error) {
	exts := []string{"", ".jpg", ".png", ".pdf", ".txt", ".zip", ".docx", ".mp4"}
	var obj *minio.Object
	var name string
	var err error

	for _, ext := range exts {
		n := id + ext
		obj, err = s.MinioClient.GetObject(context.Background(), "files", n, minio.GetObjectOptions{})
		if err == nil {
			if _, err = obj.Stat(); err == nil {
				name = n
				break
			}
		}
	}

	if name == "" {
		return nil, "", err
	}

	return obj, name, nil
}
