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

func getJWTSecret() string {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-super-secret-jwt-key-change-in-production"
	}
	return secret
}