//package models
//
//import (
//	"time"
//)
//
//// Модель для хранения метаданных файла в базе данных
//type FileMetadata struct {
//	ID            uint      `gorm:"primaryKey"`
//	OriginalName  string    `gorm:"size:255"`
//	Filename      string    `gorm:"size:255"`
//	FileExtension string    `gorm:"size:50"`
//	FileSize      int64     `gorm:"size:20"`
//	UploadDate    time.Time `gorm:"autoCreateTime"`
//}
