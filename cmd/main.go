package main

import (
	"log"
	"os"

	"example/web-service-gin/config"
	"example/web-service-gin/internal/controllers"
	"example/web-service-gin/internal/repositories"
	"example/web-service-gin/internal/routes"
	"example/web-service-gin/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load biến môi trường từ file .env
	if err := godotenv.Load(); err != nil {
		log.Println("Không tìm thấy file .env, dùng biến môi trường hệ thống")
	}

	// 1. Kết nối database
	config.ConnectDatabase()

	// 2. Khởi tạo các layer cho Department
	deptRepo := repositories.NewDepartmentRepository(config.DB)
	deptService := services.NewDepartmentService(deptRepo)
	deptCtrl := controllers.NewDepartmentController(deptService)

	// 3. Khởi tạo các layer cho Employee
	empRepo := repositories.NewEmployeeRepository(config.DB)
	empService := services.NewEmployeeService(empRepo)
	empCtrl := controllers.NewEmployeeController(empService)

	// 4. Khởi tạo các layer cho Position
	posRepo := repositories.NewPositionRepository(config.DB)
	posService := services.NewPositionService(posRepo)
	posCtrl := controllers.NewPositionController(posService)  

	// 5. Khởi tạo các layer cho User
	userRepo := repositories.NewUserRepository(config.DB)
	userService := services.NewUserService(userRepo)
	userCtrl := controllers.NewUserController(userService)

	// 6. Khởi tạo các layer cho Auth
	authService := services.NewAuthService(userRepo)
	authCtrl := controllers.NewAuthController(authService)

	// 6. Cấu hình router
	router := gin.Default()

	// 8. Đăng ký routes
	routes.SetupRoutes(router, empCtrl, deptCtrl, posCtrl, userCtrl, authCtrl)

	// 8. Khởi động server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("🚀 HR Management Server đang chạy tại http://localhost:%s", port)
	router.Run(":" + port)
}

