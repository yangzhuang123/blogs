package services

import (
	"github.com/test/blogs/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() *gorm.DB {
	db, err := gorm.Open(mysql.Open("root:123456@tcp(127.0.0.1:3306)/gujin_t31?charset=utf8mb4&parseTime=True&loc=Local"))
	if err != nil {
		panic(err)
	}

	return db
}

func Connect() {
	DB = InitDB()
	DB.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{})
}
