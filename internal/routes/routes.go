package routes

import (
	"example/web-service-gin/internal/controllers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes đăng ký tất cả routes cho ứng dụng.
func SetupRoutes(router *gin.Engine, empCtrl *controllers.EmployeeController, deptCtrl *controllers.DepartmentController, posCtrl *controllers.PositionController, userCtrl *controllers.UserController, authCtrl *controllers.AuthController) {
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
		positions := api.Group("/positions")
		{
			positions.GET("", posCtrl.GetAllPositions)
			positions.GET("/:id", posCtrl.GetPositionByID)
			positions.POST("", posCtrl.CreatePosition)
			positions.PUT("/:id", posCtrl.UpdatePosition)
			positions.DELETE("/:id", posCtrl.DeletePosition)
		}

		user := api.Group("/users")
		{
			user.GET("", userCtrl.GetAllUsers)
			user.GET("/:id", userCtrl.GetUserByID)
			user.POST("", userCtrl.CreateUser)
			user.PUT("/:id", userCtrl.UpdateUser)
			user.DELETE("/:id", userCtrl.DeleteUser)
		}

		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/login", authCtrl.Login)
		}
	}
}
