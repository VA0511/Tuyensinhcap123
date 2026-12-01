package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"

	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/infra/api/routes"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/account_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/auth_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/district_admin_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/management_admin_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/parent_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/school_admin_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/student_usecase"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Load configuration
	cfg := loadConfig()

	// Initialize database connection pool
	dbPool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Unable to initialize the central database connection")
	}
	defer dbPool.Close()

	// Test database connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := dbPool.Ping(ctx); err != nil {
		log.Fatal("Unable to connect to the central database")
	}
	log.Println("Database connected successfully")

	studentDBPool := dbPool
	if cfg.ProvinceDatabaseURL != "" && cfg.ProvinceDatabaseURL != cfg.DatabaseURL {
		studentDBPool, err = pgxpool.New(context.Background(), cfg.ProvinceDatabaseURL)
		if err != nil {
			log.Fatal("Unable to initialize the province database connection")
		}
		defer studentDBPool.Close()
		if err := studentDBPool.Ping(ctx); err != nil {
			log.Fatal("Unable to connect to the province database")
		}
		log.Println("Province database connected successfully")
	}

	// Initialize repositories
	accountRepo := repository.NewAccountRepository(dbPool)
	sessionRepo := repository.NewSessionRepository(dbPool)
	studentRepo := repository.NewStudentRepository(studentDBPool)

	// Initialize use cases
	authUC := auth_usecase.NewAuthUseCase(accountRepo, sessionRepo, cfg.JWTSecret, cfg.JWTExpiry)
	accountUC := account_usecase.NewAccountUseCase(accountRepo)
	studentUC := student_usecase.NewStudentUseCase(studentRepo)
	parentUC := parent_usecase.NewParentUseCase(studentRepo)
	schoolAdminUC := school_admin_usecase.NewSchoolAdminUseCase(studentRepo)
	districtAdminUC := district_admin_usecase.NewDistrictAdminUseCase(studentRepo, accountRepo)
	managementAdminUC := management_admin_usecase.NewManagementAdminUseCase(studentRepo, accountRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authUC)
	accountHandler := handlers.NewAccountHandler(accountUC)
	studentHandler := handlers.NewStudentHandler(studentUC)
	parentHandler := handlers.NewParentHandler(parentUC)
	schoolAdminHandler := handlers.NewSchoolAdminHandler(schoolAdminUC)
	districtAdminHandler := handlers.NewDistrictAdminHandler(districtAdminUC)
	managementAdminHandler := handlers.NewManagementAdminHandler(managementAdminUC)

	// Initialize Echo
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	// Middleware
	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:3001", "http://localhost:5173"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowCredentials: true,
	}))

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Register routes
	api := e.Group("/api/v1")
	routes.RegisterAuthRoutes(api, authHandler, authUC)
	routes.RegisterAccountRoutes(api, accountHandler, authUC)
	routes.RegisterStudentRoutes(api, studentHandler)
	routes.RegisterParentRoutes(api, parentHandler)
	routes.RegisterSchoolAdminRoutes(api, schoolAdminHandler)
	routes.RegisterDistrictAdminRoutes(api, districtAdminHandler)
	routes.RegisterManagementAdminRoutes(api, managementAdminHandler)

	// Start server
	go func() {
		addr := ":" + cfg.Port
		log.Printf("Server starting on %s", addr)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}

type Config struct {
	DatabaseURL         string
	ProvinceDatabaseURL string
	Port                string
	JWTSecret           string
	JWTExpiry           time.Duration
}

func loadConfig() *Config {
	jwtExpiry := 24 * time.Hour
	if expiryStr := os.Getenv("JWT_EXPIRY"); expiryStr != "" {
		if parsed, err := time.ParseDuration(expiryStr); err == nil {
			jwtExpiry = parsed
		}
	}

	return &Config{
		DatabaseURL:         getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/admissions_main?sslmode=disable"),
		ProvinceDatabaseURL: os.Getenv("PROVINCE_DATABASE_URL"),
		Port:                getEnv("PORT", "8080"),
		JWTSecret:           getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		JWTExpiry:           jwtExpiry,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
