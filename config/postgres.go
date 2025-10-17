package config

import (
	"github.com/jinzhu/gorm"
	_ "github.com/lib/pq"
	"log"
)

var DB *gorm.DB

func InitPostgres() {
	var err error
	dsn := "user=postgres password=yourpassword dbname=filesdb sslmode=disable"
	DB, err = gorm.Open("postgres", dsn)
	if err != nil {
		log.Fatalln("Error connecting to PostgreSQL:", err)
	}
	log.Println("Successfully connected to PostgreSQL")
}
