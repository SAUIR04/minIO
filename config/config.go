package config

import (
	"context"
	"database/sql"
	_ "github.com/lib/pq"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"log"
	"os"
	"strconv"
)

var MinioClient *minio.Client
var DB *sql.DB
var Bucket = envOr("MINIO_BUCKET", "files")

func InitDB() (*sql.DB, error) {
	host := envOr("DB_HOST", "localhost")
	port := envOr("DB_PORT", "5432")
	user := envOr("DB_USER", "postgres")
	pass := envOr("DB_PASSWORD", "2004")
	name := envOr("DB_NAME", "mydb")
	ssl := envOr("DB_SSLMODE", "disable")

	connStr := "host=" + host + " port=" + port + " user=" + user + " password=" + pass + " dbname=" + name + " sslmode=" + ssl
	log.Println("Connecting to PostgreSQL:", connStr)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	if _, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS files (
            id VARCHAR(255) PRIMARY KEY,
            name VARCHAR(255) NOT NULL,
            original_name VARCHAR(255) NOT NULL,
            size BIGINT NOT NULL,
            content_type VARCHAR(100),
            uploaded_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )
    `); err != nil {
		return nil, err
	}

	return db, nil
}

func InitMinio() (*minio.Client, error) {
	endpoint := envOr("MINIO_ENDPOINT", "localhost:9000")
	accessKey := envOr("MINIO_ACCESS_KEY", "admin")
	secretKey := envOr("MINIO_SECRET_KEY", "admin12345")
	secure := envOr("MINIO_SECURE", "false")
	useTLS, _ := strconv.ParseBool(secure)

	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useTLS,
	})
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	exists, _ := minioClient.BucketExists(ctx, Bucket)
	if !exists {
		err = minioClient.MakeBucket(ctx, Bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, err
		}
	}

	return minioClient, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
