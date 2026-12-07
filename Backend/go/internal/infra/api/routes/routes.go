package routes

import (
	"os"

	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/infra/api/middleware"
	"github.com/tuyensinhcap123/backend/internal/usecase/auth_usecase"
)

func RegisterAuthRoutes(
	api *echo.Group,
	authHandler *handlers.AuthHandler,
	authUC auth_usecase.AuthUseCase,
) {
	jwtSecret := getJWTSecret()

	// Public routes
	auth := api.Group("/auth")
	auth.GET("/provinces", authHandler.ListProvinces)
	auth.POST("/login", authHandler.Login)
	auth.POST("/refresh", authHandler.RefreshToken)
	auth.POST("/logout", authHandler.Logout)

	// Protected routes
	protected := api.Group("/auth")
	protected.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(jwtSecret)))
	protected.GET("/me", authHandler.Me)
}

func RegisterAccountRoutes(
	api *echo.Group,
	accountHandler *handlers.AccountHandler,
	authUC auth_usecase.AuthUseCase,
) {
	jwtSecret := getJWTSecret()

	accounts := api.Group("/accounts")
	accounts.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(jwtSecret)))

	accounts.GET("/profile", accountHandler.GetProfile)
	accounts.PUT("/profile", accountHandler.UpdateProfile)
	accounts.POST("/change-password", accountHandler.ChangePassword)
}

func RegisterStudentRoutes(api *echo.Group, studentHandler *handlers.StudentHandler) {
	students := api.Group("/students")
	students.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	students.Use(middleware.RequireRole("student"))

	students.GET("/profile", studentHandler.GetProfile)
	students.GET("/admission-options", studentHandler.GetAdmissionOptions)
	students.GET("/applications", studentHandler.ListApplications)
	students.POST("/applications", studentHandler.CreateApplication)
	students.GET("/applications/:id", studentHandler.GetApplication)
	students.GET("/results", studentHandler.ListResults)
	students.GET("/results/:applicationNo", studentHandler.GetResult)
}

func RegisterParentRoutes(api *echo.Group, parentHandler *handlers.ParentHandler) {
	parents := api.Group("/parents")
	parents.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	parents.Use(middleware.RequireRole("parent"))

	parents.GET("/children", parentHandler.GetChildren)
	parents.GET("/children/:studentId", parentHandler.GetChildProfile)
	parents.GET("/children/:studentId/applications", parentHandler.ListChildApplications)
	parents.POST("/children/:studentId/applications", parentHandler.CreateChildApplication)
	parents.GET("/children/:studentId/applications/:id", parentHandler.GetChildApplication)
	parents.GET("/children/:studentId/results", parentHandler.ListChildResults)
	parents.GET("/children/:studentId/results/:applicationNo", parentHandler.GetChildResult)
	parents.GET("/admission-options", parentHandler.GetAdmissionOptions)
}

func RegisterSchoolAdminRoutes(api *echo.Group, schoolAdminHandler *handlers.SchoolAdminHandler) {
	schoolAdmin := api.Group("/school-admin")
	schoolAdmin.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	schoolAdmin.Use(middleware.RequireRole("school_admin"))

	schoolAdmin.GET("/dashboard", schoolAdminHandler.Dashboard)
	schoolAdmin.GET("/applications", schoolAdminHandler.ListApplications)
	schoolAdmin.GET("/applications/:id", schoolAdminHandler.GetApplication)
	schoolAdmin.PUT("/applications/:id/status", schoolAdminHandler.UpdateApplicationStatus)
	schoolAdmin.POST("/applications/bulk-status", schoolAdminHandler.BulkUpdateApplicationStatus)
	schoolAdmin.GET("/quotas", schoolAdminHandler.ListQuotas)
	schoolAdmin.PUT("/quotas/:examId/:programCode", schoolAdminHandler.UpdateQuota)
	schoolAdmin.GET("/classes", schoolAdminHandler.ListClasses)
	schoolAdmin.GET("/classes/students", schoolAdminHandler.ListClassStudents)
	schoolAdmin.POST("/classes/assign", schoolAdminHandler.AssignStudentToClass)
	schoolAdmin.GET("/entrance-exams", schoolAdminHandler.ListEntranceExams)
	schoolAdmin.GET("/announcements", schoolAdminHandler.ListAnnouncements)
	schoolAdmin.POST("/announcements", schoolAdminHandler.CreateAnnouncement)
	schoolAdmin.PUT("/announcements/:id", schoolAdminHandler.UpdateAnnouncement)
	schoolAdmin.DELETE("/announcements/:id", schoolAdminHandler.DeleteAnnouncement)
	schoolAdmin.GET("/reports", schoolAdminHandler.ListReports)
	schoolAdmin.GET("/settings", schoolAdminHandler.GetSchoolSettings)
	schoolAdmin.PUT("/settings", schoolAdminHandler.UpdateSchoolSettings)
}

func RegisterDistrictAdminRoutes(api *echo.Group, districtAdminHandler *handlers.DistrictAdminHandler) {
	districtAdmin := api.Group("/district-admin")
	districtAdmin.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	districtAdmin.Use(middleware.RequireRole("district_admin"))

	districtAdmin.GET("/dashboard", districtAdminHandler.Dashboard)
	districtAdmin.GET("/schools", districtAdminHandler.ListSchools)
	districtAdmin.GET("/exams", districtAdminHandler.ListExams)
	districtAdmin.GET("/applications", districtAdminHandler.ListApplications)
	districtAdmin.GET("/accounts", districtAdminHandler.ListAccounts)
	districtAdmin.GET("/reports", districtAdminHandler.ListReports)
}

func RegisterManagementAdminRoutes(api *echo.Group, adminHandler *handlers.ManagementAdminHandler) {
	jwtAuth := middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret()))

	provinceAdmin := api.Group("/province-admin")
	provinceAdmin.Use(jwtAuth)
	provinceAdmin.Use(middleware.RequireRole("province_admin"))
	provinceAdmin.GET("/dashboard", adminHandler.ProvinceDashboard)
	provinceAdmin.GET("/units", adminHandler.ProvinceUnits)
	provinceAdmin.GET("/schools", adminHandler.ProvinceSchools)
	provinceAdmin.GET("/exams", adminHandler.ProvinceExams)
	provinceAdmin.GET("/applications", adminHandler.ProvinceApplications)
	provinceAdmin.GET("/quotas", adminHandler.ProvinceQuotas)
	provinceAdmin.GET("/accounts", adminHandler.ProvinceAccounts)
	provinceAdmin.GET("/reports", adminHandler.ProvinceReports)

	departmentAdmin := api.Group("/department-admin")
	departmentAdmin.Use(jwtAuth)
	departmentAdmin.Use(middleware.RequireRole("department_admin"))
	departmentAdmin.GET("/dashboard", adminHandler.DepartmentDashboard)
	departmentAdmin.GET("/schools", adminHandler.DepartmentSchools)
	departmentAdmin.GET("/applications", adminHandler.DepartmentApplications)
	departmentAdmin.GET("/quotas", adminHandler.DepartmentQuotas)
	departmentAdmin.GET("/inspections", adminHandler.DepartmentInspections)
	departmentAdmin.GET("/accounts", adminHandler.DepartmentAccounts)
	departmentAdmin.GET("/reports", adminHandler.DepartmentReports)
}

func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-super-secret-jwt-key-change-in-production"
	}
	return secret
}
