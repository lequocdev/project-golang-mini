package main

import (
	"log"

	"example/web-service-gin/config"
	"example/web-service-gin/internal/db"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Load file .env
	if err := godotenv.Load(); err != nil {
		log.Println("Không tìm thấy file .env, sử dụng biến môi trường hệ thống")
	}

	// 2. Kết nối database
	config.ConnectDatabase()

	// 3. Chạy Seeder
	db.Seed(config.DB)

	log.Println("🚀 Quá trình Seeding thành công!")
}
