package config

import (
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"log"
)

var MinioClient *minio.Client

func InitMinioClient() {
	var err error
	MinioClient, err = minio.New("localhost:9000", &minio.Options{
		Creds:  credentials.NewStaticV4("admin", "admin12345", ""),
		Secure: false,
	})
	if err != nil {
		log.Fatalln("Error initializing MinIO client:", err)
	}

	exists, err := MinioClient.BucketExists("mybucket")
	if err != nil {
		log.Fatalln("Error checking bucket existence:", err)
	}
	if !exists {
		err = MinioClient.MakeBucket("mybucket", "")
		if err != nil {
			log.Fatalln("Error creating bucket:", err)
		}
		log.Println("Bucket created successfully")
	} else {
		log.Println("Bucket already exists")
	}
}
