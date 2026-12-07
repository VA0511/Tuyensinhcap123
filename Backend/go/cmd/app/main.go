package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"

	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/infra/api/routes"
	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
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
	pingCtx, pingCancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := dbPool.Ping(pingCtx); err != nil {
		pingCancel()
		log.Fatal("Unable to connect to the central database")
	}
	pingCancel()
	log.Println("Database connected successfully")

	queryerPools := make(map[string]postgresql.Queryer, len(cfg.ProvinceDatabaseURLs))
	for provinceCode, databaseURL := range cfg.ProvinceDatabaseURLs {
		pool, err := pgxpool.New(context.Background(), databaseURL)
		if err != nil {
			log.Fatalf("Unable to initialize the %s province database connection", provinceCode)
		}
		pingCtx, pingCancel = context.WithTimeout(context.Background(), 5*time.Second)
		if err := pool.Ping(pingCtx); err != nil {
			pingCancel()
			pool.Close()
			log.Fatalf("Unable to connect to the %s province database", provinceCode)
		}
		pingCancel()
		queryerPools[provinceCode] = pool
		defer pool.Close()
		log.Printf("%s province database connected successfully", provinceCode)
	}

	// Initialize repositories
	accountRepo := repository.NewAccountRepository(dbPool)
	sessionRepo := repository.NewSessionRepository(dbPool)
	studentRepo := repository.NewStudentRepository(postgresql.NewProvinceRouter(queryerPools))

	// Initialize use cases
	provinceCodes := make([]string, 0, len(cfg.ProvinceDatabaseURLs))
	for provinceCode := range cfg.ProvinceDatabaseURLs {
		provinceCodes = append(provinceCodes, provinceCode)
	}
	authUC := auth_usecase.NewAuthUseCase(accountRepo, sessionRepo, cfg.JWTSecret, cfg.JWTExpiry, provinceCodes...)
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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server exited")
}

type Config struct {
	DatabaseURL          string
	ProvinceDatabaseURLs map[string]string
	Port                 string
	JWTSecret            string
	JWTExpiry            time.Duration
}

func loadConfig() *Config {
	jwtExpiry := 24 * time.Hour
	if expiryStr := os.Getenv("JWT_EXPIRY"); expiryStr != "" {
		if parsed, err := time.ParseDuration(expiryStr); err == nil {
			jwtExpiry = parsed
		}
	}

	databaseURL := getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/admissions_main?sslmode=disable")
	provinceDatabaseURLs := loadProvinceDatabaseURLs()
	if len(provinceDatabaseURLs) == 0 {
		provinceDatabaseURLs["HN"] = databaseURL
	}

	return &Config{
		DatabaseURL:          databaseURL,
		ProvinceDatabaseURLs: provinceDatabaseURLs,
		Port:                 getEnv("PORT", "8080"),
		JWTSecret:            getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		JWTExpiry:            jwtExpiry,
	}
}

func loadProvinceDatabaseURLs() map[string]string {
	databaseURLs := make(map[string]string)
	for _, entry := range os.Environ() {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || !strings.HasPrefix(key, "PROVINCE_DATABASE_URL_") || value == "" {
			continue
		}
		provinceCode := strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(key, "PROVINCE_DATABASE_URL_")))
		if provinceCode != "" {
			databaseURLs[provinceCode] = value
		}
	}

	if legacyURL := os.Getenv("PROVINCE_DATABASE_URL"); legacyURL != "" {
		if _, exists := databaseURLs["HN"]; !exists {
			databaseURLs["HN"] = legacyURL
		}
	}
	return databaseURLs
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
