package config

import (
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"log"
)

var (
	minioURL    = "localhost:9000"     // MinIO URL
	minioAccess = "minioadmin"         // MinIO Access Key
	minioSecret = "minioadminpassword" // MinIO Secret Key
	bucketName  = "mybucket"           // Имя бакета
)

// MinioClient - глобальная переменная для MinIO клиента
var MinioClient *minio.Client

// InitMinioClient - инициализация MinIO клиента
func InitMinioClient() {
	var err error
	MinioClient, err = minio.New(minioURL, &minio.Options{
		Creds:  credentials.NewStaticV4(minioAccess, minioSecret, ""),
		Secure: false, // если хотите работать по https, установите true
	})
	if err != nil {
		log.Fatalln("Error initializing MinIO client:", err)
	}

	// Проверка наличия бакета
	exists, err := MinioClient.BucketExists(bucketName)
	if err != nil {
		log.Fatalln("Error checking bucket existence:", err)
	}
	if !exists {
		err = MinioClient.MakeBucket(bucketName, "")
		if err != nil {
			log.Fatalln("Error creating bucket:", err)
		}
		log.Println("Bucket created successfully")
	} else {
		log.Println("Bucket already exists")
	}
}
