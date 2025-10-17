package models

import (
	"github.com/jinzhu/gorm"
)

type File struct {
	gorm.Model
	OriginalName string `gorm:"size:255"`
	Size         int64
	MinioPath    string `gorm:"size:255"`
}
