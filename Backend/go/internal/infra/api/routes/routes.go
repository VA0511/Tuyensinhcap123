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

func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-super-secret-jwt-key-change-in-production"
	}
	return secret
}
