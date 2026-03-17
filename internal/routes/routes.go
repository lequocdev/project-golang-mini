package routes

import (
	"example/web-service-gin/internal/controllers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes đăng ký tất cả routes cho ứng dụng.
func SetupRoutes(router *gin.Engine, empCtrl *controllers.EmployeeController, deptCtrl *controllers.DepartmentController) {
	api := router.Group("/api/v1")
	{
		// Employee routes
		employees := api.Group("/employees")
		{
			employees.GET("", empCtrl.GetAllEmployees)
			employees.GET("/:id", empCtrl.GetEmployeeByID)
			employees.POST("", empCtrl.CreateEmployee)
			employees.PUT("/:id", empCtrl.UpdateEmployee)
			employees.DELETE("/:id", empCtrl.DeleteEmployee)
		}

		// Department routes
		departments := api.Group("/departments")
		{
			departments.GET("", deptCtrl.GetAllDepartments)
			departments.GET("/:id", deptCtrl.GetDepartmentByID)
			departments.POST("", deptCtrl.CreateDepartment)
			departments.PUT("/:id", deptCtrl.UpdateDepartment)
			departments.DELETE("/:id", deptCtrl.DeleteDepartment)
		}
	}
}
