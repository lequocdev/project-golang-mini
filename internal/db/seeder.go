package db

import (
	"log"
	"time"

	"example/web-service-gin/internal/models"
	"example/web-service-gin/internal/utils"
	"gorm.io/gorm"
)

// Seed chèn dữ liệu mẫu vào database.
func Seed(db *gorm.DB) {
	log.Println("🌱 Đang bắt đầu chèn dữ liệu mẫu...")

	// 1. Chèn Departments
	departments := []models.Department{
		{Name: "Cộng nghệ thông tin", Code: "IT"},
		{Name: "Nhân sự", Code: "HR"},
		{Name: "Kinh doanh", Code: "SALES"},
	}

	for _, d := range departments {
		if err := db.FirstOrCreate(&d, models.Department{Code: d.Code}).Error; err != nil {
			log.Fatalf("Lỗi chèn Department %s: %v", d.Code, err)
		}
	}

	// 2. Chèn Positions
	positions := []models.Position{
		{Title: "Lập trình viên", Level: "Junior", BaseSalary: 1500},
		{Title: "Trưởng phòng nhân sự", Level: "Manager", BaseSalary: 3000},
		{Title: "Nhân viên kinh doanh", Level: "Senior", BaseSalary: 2000},
	}

	for _, p := range positions {
		if err := db.FirstOrCreate(&p, models.Position{Title: p.Title}).Error; err != nil {
			log.Fatalf("Lỗi chèn Position %s: %v", p.Title, err)
		}
	}

	// 3. Chèn Users
	users := []models.User{
		{Name: "Admin User", Email: "admin@example.com", Password: "password123"},
		{Name: "Test User", Email: "test@example.com", Password: "password123"},
	}

	for i := range users {
		hash, err := utils.HashPassword(users[i].Password)
		if err != nil {
			log.Fatalf("Lỗi hash mật khẩu: %v", err)
		}
		users[i].Password = hash

		// Tìm user theo email
		var existing models.User
		result := db.Where("email = ?", users[i].Email).First(&existing)
		if result.Error != nil {
			// Chưa tồn tại -> tạo mới
			if err := db.Create(&users[i]).Error; err != nil {
				log.Fatalf("Lỗi chèn User %s: %v", users[i].Email, err)
			}
		} else {
			// Đã tồn tại -> cập nhật password thành hash mới
			if err := db.Model(&existing).Update("password", users[i].Password).Error; err != nil {
				log.Fatalf("Lỗi cập nhật User %s: %v", users[i].Email, err)
			}
		}
	}

	// Lấy ID của IT Department và Developer Position để chèn Employee
	var itDept models.Department
	db.Where("code = ?", "IT").First(&itDept)

	var devPos models.Position
	db.Where("title = ?", "Lập trình viên").First(&devPos)

	// 4. Chèn Employees
	now := time.Now()
	birthDate := time.Date(1995, 5, 20, 0, 0, 0, 0, time.UTC)

	employees := []models.Employee{
		{
			FirstName:    "Nguyễn",
			LastName:     "Văn A",
			Email:        "vana@example.com",
			Phone:        "0901234567",
			Address:      "Hà Nội, Việt Nam",
			BirthDate:    &birthDate,
			HireDate:     now,
			DepartmentID: itDept.ID,
			PositionID:   devPos.ID,
			Status:       "active",
		},
		{
			FirstName:    "Trần",
			LastName:     "Thị B",
			Email:        "thib@example.com",
			Phone:        "0912345678",
			Address:      "TP.HCM, Việt Nam",
			BirthDate:    &birthDate,
			HireDate:     now,
			DepartmentID: itDept.ID,
			PositionID:   devPos.ID,
			Status:       "active",
		},
	}

	for _, e := range employees {
		if err := db.FirstOrCreate(&e, models.Employee{Email: e.Email}).Error; err != nil {
			log.Fatalf("Lỗi chèn Employee %s: %v", e.Email, err)
		}
	}

	log.Println("✅ Đã hoàn tất chèn dữ liệu mẫu!")
}
