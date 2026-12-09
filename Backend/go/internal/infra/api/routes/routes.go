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
	// Moves the session of the given refresh token to another province.
	auth.POST("/select-province", authHandler.SelectProvince)
	auth.POST("/logout", authHandler.Logout)

	// Protected routes
	protected := api.Group("/auth")
	protected.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(jwtSecret)))
	protected.GET("/me", authHandler.Me)
}

// RegisterMenuRoutes exposes the menu of the signed-in session: the gateway's
// catalog items of the roles active in the session, filtered by permission.
func RegisterMenuRoutes(api *echo.Group, menuHandler *handlers.MenuHandler) {
	api.GET("/auth/menu", menuHandler.Menu, middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
}

// RegisterRegistrationRoutes exposes public student self-registration (an
// account shared by every province) and the provinces a signed-in student may
// apply in. The province is chosen when applying (POST /auth/select-province).
func RegisterRegistrationRoutes(api *echo.Group, registrationHandler *handlers.RegistrationHandler) {
	api.POST("/auth/register", registrationHandler.RegisterStudent)
	studentAccount := []echo.MiddlewareFunc{
		middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())),
		middleware.RequireRole("student"),
	}
	api.GET("/auth/student-provinces", registrationHandler.ListStudentProvinces, studentAccount...)
	// Personal details of the shared account; usable before choosing a province.
	api.GET("/auth/student-details", registrationHandler.GetStudentDetails, studentAccount...)
	api.PUT("/auth/student-details", registrationHandler.UpdateStudentDetails, studentAccount...)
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

// RegisterStudentRoutes exposes the student's admission records. They live in
// the node of the province the session uses: a shared student account must
// choose a province first (POST /auth/select-province).
func RegisterStudentRoutes(api *echo.Group, studentHandler *handlers.StudentHandler) {
	students := api.Group("/students")
	students.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	students.Use(middleware.RequireRole("student"))
	students.Use(middleware.RequireProvince())

	students.GET("/profile", studentHandler.GetProfile)
	students.GET("/admission-options", studentHandler.GetAdmissionOptions)
	students.GET("/applications", studentHandler.ListApplications)
	students.POST("/applications", studentHandler.CreateApplication)
	students.GET("/applications/:id", studentHandler.GetApplication)
	students.GET("/results", studentHandler.ListResults)
	students.GET("/results/:applicationNo", studentHandler.GetResult)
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

// RegisterTeacherRoutes exposes a teacher's work in the school of their
// assignment: processing and reviewing applications, looking them up, and
// viewing the school's statistics and reports. Quotas, class assignment,
// announcements and school settings stay with the school administrator.
func RegisterTeacherRoutes(api *echo.Group, teacherHandler *handlers.SchoolAdminHandler) {
	teacher := api.Group("/teacher")
	teacher.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	teacher.Use(middleware.RequireRole("teacher"))

	teacher.GET("/dashboard", teacherHandler.Dashboard)
	teacher.GET("/school", teacherHandler.GetSchoolSettings)

	review := middleware.RequirePermission("application.review")
	teacher.GET("/applications", teacherHandler.ListApplications, review)
	teacher.GET("/applications/:id", teacherHandler.GetApplication, review)
	teacher.PUT("/applications/:id/status", teacherHandler.UpdateApplicationStatus, review)
	teacher.POST("/applications/bulk-status", teacherHandler.BulkUpdateApplicationStatus, review)

	teacher.GET("/classes", teacherHandler.ListClasses, middleware.RequirePermission("class.manage"))
	teacher.GET("/reports", teacherHandler.ListReports, middleware.RequirePermission("report.view"))
}

func RegisterDistrictAdminRoutes(api *echo.Group, districtAdminHandler *handlers.DistrictAdminHandler) {
	districtAdmin := api.Group("/district-admin")
	districtAdmin.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	districtAdmin.Use(middleware.RequireRole("district_admin"))

	districtAdmin.GET("/dashboard", districtAdminHandler.Dashboard)
	districtAdmin.GET("/schools", districtAdminHandler.ListSchools)
	districtAdmin.GET("/exams", districtAdminHandler.ListExams)
	districtAdmin.GET("/applications", districtAdminHandler.ListApplications)
	districtAdmin.POST("/applications/bulk-status", districtAdminHandler.ReviewApplications,
		middleware.RequirePermission("application.review"))
	districtAdmin.GET("/accounts", districtAdminHandler.ListAccounts)
	districtAdmin.GET("/reports", districtAdminHandler.ListReports)
}

func RegisterManagementAdminRoutes(api *echo.Group, adminHandler *handlers.ManagementAdminHandler) {
	jwtAuth := middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret()))

	// A global system administrator works here too, in the province chosen
	// for the session (POST /auth/select-province).
	provinceAdmin := api.Group("/province-admin")
	provinceAdmin.Use(jwtAuth)
	provinceAdmin.Use(middleware.RequireAnyRole("province_admin", "system_admin"))
	provinceAdmin.Use(middleware.RequireProvince())
	provinceAdmin.GET("/dashboard", adminHandler.ProvinceDashboard)
	provinceAdmin.GET("/units", adminHandler.ProvinceUnits)
	provinceAdmin.GET("/schools", adminHandler.ProvinceSchools)
	provinceAdmin.GET("/exams", adminHandler.ProvinceExams)
	provinceAdmin.GET("/applications", adminHandler.ProvinceApplications)
	provinceAdmin.POST("/applications/bulk-status", adminHandler.ProvinceReviewApplications,
		middleware.RequirePermission("application.review"))
	provinceAdmin.GET("/quotas", adminHandler.ProvinceQuotas)
	provinceAdmin.GET("/accounts", adminHandler.ProvinceAccounts)
	provinceAdmin.GET("/reports", adminHandler.ProvinceReports)

	departmentAdmin := api.Group("/department-admin")
	departmentAdmin.Use(jwtAuth)
	departmentAdmin.Use(middleware.RequireRole("department_admin"))
	departmentAdmin.GET("/dashboard", adminHandler.DepartmentDashboard)
	departmentAdmin.GET("/schools", adminHandler.DepartmentSchools)
	departmentAdmin.GET("/applications", adminHandler.DepartmentApplications)
	departmentAdmin.POST("/applications/bulk-status", adminHandler.DepartmentReviewApplications,
		middleware.RequirePermission("application.review"))
	// Department administrators view exam configuration (read-only).
	departmentAdmin.GET("/exams", adminHandler.DepartmentExams)
	departmentAdmin.GET("/quotas", adminHandler.DepartmentQuotas)
	departmentAdmin.GET("/inspections", adminHandler.DepartmentInspections)
	departmentAdmin.GET("/accounts", adminHandler.DepartmentAccounts)
	departmentAdmin.GET("/reports", adminHandler.DepartmentReports)
}

// RegisterAdmissionSettingsRoutes exposes the province's admission settings:
// edited by the province administrator (or a system administrator working in
// the province, with settings.manage), viewed by department administrators.
func RegisterAdmissionSettingsRoutes(api *echo.Group, handler *handlers.AdmissionSettingsHandler) {
	jwtAuth := middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret()))

	province := api.Group("/province-admin/settings")
	province.Use(jwtAuth, middleware.RequireAnyRole("province_admin", "system_admin"), middleware.RequireProvince())
	province.GET("", handler.ProvinceSettings)
	province.PUT("", handler.UpdateProvinceSettings, middleware.RequirePermission("settings.manage"))

	department := api.Group("/department-admin/settings")
	department.Use(jwtAuth, middleware.RequireRole("department_admin"))
	department.GET("", handler.DepartmentSettings)
}

// RegisterSystemAdminRoutes exposes gateway administration to global system
// administrators only. These endpoints use the central database.
// extra middlewares (for example AuditMutations) run after the permission check.
func RegisterSystemAdminRoutes(api *echo.Group, systemAdminHandler *handlers.SystemAdminHandler, extra ...echo.MiddlewareFunc) {
	systemAdmin := api.Group("/system-admin")
	systemAdmin.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	systemAdmin.Use(middleware.RequireRole("system_admin", "global"))
	systemAdmin.Use(middleware.RequirePermission("system.manage", "database.route.manage"))
	systemAdmin.Use(extra...)

	systemAdmin.GET("/overview", systemAdminHandler.Overview)
	systemAdmin.GET("/provinces", systemAdminHandler.ListProvinces)
	systemAdmin.POST("/provinces", systemAdminHandler.CreateProvince)
	systemAdmin.PUT("/provinces/:code", systemAdminHandler.UpdateProvince)
	systemAdmin.GET("/nodes", systemAdminHandler.ListNodes)
	systemAdmin.POST("/nodes", systemAdminHandler.CreateNode)
	systemAdmin.PUT("/nodes/:code", systemAdminHandler.UpdateNode)
	systemAdmin.DELETE("/nodes/:code", systemAdminHandler.DeleteNode)
	systemAdmin.POST("/nodes/:code/check", systemAdminHandler.CheckNode)
	systemAdmin.GET("/academic-years", systemAdminHandler.ListAcademicYears)
	systemAdmin.POST("/academic-years", systemAdminHandler.CreateAcademicYear)
	systemAdmin.PUT("/academic-years/:code/current", systemAdminHandler.SetCurrentAcademicYear)
	systemAdmin.GET("/routes", systemAdminHandler.ListRoutes)
	systemAdmin.PUT("/routes", systemAdminHandler.SaveRoute)
	systemAdmin.DELETE("/routes/:province/:year", systemAdminHandler.DeleteRoute)
}

// RegisterUserManagementRoutes exposes account creation to administrators who
// manage users: system, province, department and district administrators.
// The use case enforces which roles and units each of them may manage.
func RegisterUserManagementRoutes(api *echo.Group, userManagementHandler *handlers.UserManagementHandler) {
	users := api.Group("/users")
	users.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	users.Use(middleware.RequireAnyRole("system_admin", "province_admin", "department_admin", "district_admin"))
	users.Use(middleware.RequirePermission("account.manage"))

	users.GET("/options", userManagementHandler.Options)
	users.GET("", userManagementHandler.List)
	users.POST("", userManagementHandler.Create)
	users.PUT("/:id/status", userManagementHandler.UpdateStatus)
}

// RegisterProvinceManagementRoutes adds the province administrator's write
// operations next to the existing read-only /province-admin endpoints. Each
// route also requires the matching permission from core.role_permissions.
func RegisterProvinceManagementRoutes(api *echo.Group, handler *handlers.ProvinceManagementHandler) {
	provinceAdmin := api.Group("/province-admin")
	provinceAdmin.Use(middleware.JWTAuth(middleware.DefaultAuthConfig(getJWTSecret())))
	provinceAdmin.Use(middleware.RequireAnyRole("province_admin", "system_admin"))
	provinceAdmin.Use(middleware.RequireProvince())

	examManage := middleware.RequirePermission("exam.manage")
	provinceAdmin.GET("/academic-years", handler.ListAcademicYears, examManage)
	provinceAdmin.GET("/exams/:id", handler.GetExam, examManage)
	provinceAdmin.POST("/exams", handler.CreateExam, examManage)
	provinceAdmin.PUT("/exams/:id", handler.UpdateExam, examManage)
	provinceAdmin.PUT("/exams/:id/status", handler.UpdateExamStatus, examManage)
	provinceAdmin.POST("/exams/:id/publish-results", handler.PublishResults, middleware.RequirePermission("result.publish"))

	schoolManage := middleware.RequirePermission("school.manage")
	provinceAdmin.GET("/schools/:id", handler.GetSchool, schoolManage)
	provinceAdmin.POST("/schools", handler.CreateSchool, schoolManage)
	provinceAdmin.PUT("/schools/:id", handler.UpdateSchool, schoolManage)
}

func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-super-secret-jwt-key-change-in-production"
	}
	return secret
}
