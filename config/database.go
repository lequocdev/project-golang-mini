package config

import (
	"fmt"
	"log"
	"os"

	"example/web-service-gin/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

// ConnectDatabase kết nối tới PostgreSQL và tự động migrate schema.
func ConnectDatabase() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Ho_Chi_Minh",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Không thể kết nối database: ", err)
	}

	// AutoMigrate tự động tạo/cập nhật bảng trong database
	if err := db.AutoMigrate(&models.Department{}, &models.Position{}, &models.Employee{}, &models.User{}); err != nil {
		log.Fatal("AutoMigrate thất bại: ", err)
	}

	// Xóa bảng cũ nếu cần (Tùy chọn, ở đây ta để lại hoặc comment)
	// db.Migrator().DropTable(&models.Album{})

	DB = db
	log.Println("✅ Kết nối database thành công!")
}
