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

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/infra/api/middleware"
	"github.com/tuyensinhcap123/backend/internal/infra/api/routes"
	"github.com/tuyensinhcap123/backend/internal/infra/cache"
	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/account_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/admission_settings_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/auth_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/district_admin_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/management_admin_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/menu_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/province_management_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/registration_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/school_admin_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/student_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/system_admin_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/user_management_usecase"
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

	// Provincial requests are routed by (province, academic year) -> node using
	// core.province_year_routes; each node names the variable holding its DSN.
	nodeRegistry := postgresql.NewNodeRegistry(dbPool)
	loadCtx, loadCancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := nodeRegistry.Reload(loadCtx); err != nil {
		loadCancel()
		log.Fatalf("Unable to load database node routes (run `go run ./tools/seeder migrate`): %v", err)
	}
	loadCancel()
	defer nodeRegistry.Close()
	log.Println("Database node routes loaded successfully")

	// Initialize repositories
	accountRepo := repository.NewAccountRepository(dbPool)
	sessionRepo := repository.NewSessionRepository(dbPool)
	systemAdminRepo := repository.NewSystemAdminRepository(dbPool)
	userManagementRepo := repository.NewUserManagementRepository(dbPool)
	provinceRouter := postgresql.NewRoutedProvinceRouter(nodeRegistry)
	studentRepo := repository.NewStudentRepository(provinceRouter)
	accountAssignmentRepo := repository.NewAccountAssignmentRepository(provinceRouter)
	permissionRepo := repository.NewPermissionRepository(dbPool)
	provinceManagementRepo := repository.NewProvinceManagementRepository(provinceRouter)

	// Every authenticated request checks that its account is still active.
	// The status is cached in Redis when REDIS_URL is set, in memory otherwise.
	statusStore := cache.NewMemoryStore()
	if redisURL := os.Getenv("REDIS_URL"); redisURL != "" {
		redisCtx, redisCancel := context.WithTimeout(context.Background(), 5*time.Second)
		store, err := cache.NewRedisStore(redisCtx, redisURL)
		redisCancel()
		if err != nil {
			log.Printf("Redis is unavailable, caching account status in memory: %v", err)
		} else {
			statusStore = store
			log.Println("Redis connected successfully")
		}
	}
	accountGuard := cache.NewAccountStatusGuard(statusStore, accountRepo, cache.DefaultStatusTTL)
	middleware.SetAccountGuard(func(ctx context.Context, accountID uuid.UUID) error {
		active, err := accountGuard.IsActive(ctx, accountID)
		if err != nil {
			return err
		}
		if !active {
			return middleware.ErrAccountInactive
		}
		return nil
	})

	// Initialize use cases
	// The auth use case hashes passwords for the accounts other use cases create.
	var authUC auth_usecase.AuthUseCase
	hashPassword := func(password string) (string, error) { return authUC.HashPassword(password) }

	// Shared student accounts: registration in the gateway, and enrollment in
	// a province node when the student chooses the province to apply in.
	registrationUC := registration_usecase.NewRegistrationUseCase(registration_usecase.Dependencies{
		Accounts:        accountRepo,
		Users:           userManagementRepo,
		Students:        repository.NewStudentRegistrationRepository(provinceRouter),
		StudentAccounts: repository.NewStudentAccountRepository(dbPool),
		Profiles:        studentRepo,
		Routes:          nodeRegistry,
		HashPassword:    hashPassword,
		WithProvince: func(ctx context.Context, provinceCode string) context.Context {
			// New student records are written to the current academic year's node.
			return postgresql.WithAcademicYear(postgresql.WithProvinceCode(ctx, provinceCode), "")
		},
	})
	authUC = auth_usecase.NewAuthUseCase(accountRepo, sessionRepo, cfg.JWTSecret, cfg.JWTExpiry, nodeRegistry,
		auth_usecase.WithPermissionSource(permissionRepo),
		auth_usecase.WithAuditLogger(userManagementRepo),
		auth_usecase.WithStudentProvinces(registrationUC),
	)
	systemAdminUC := system_admin_usecase.NewSystemAdminUseCase(systemAdminRepo, nodeRegistry)
	provinceManagementUC := province_management_usecase.NewProvinceManagementUseCase(studentRepo, provinceManagementRepo)
	userManagementUC := user_management_usecase.NewUserManagementUseCase(user_management_usecase.Dependencies{
		Accounts:     accountRepo,
		Sessions:     sessionRepo,
		Users:        userManagementRepo,
		Assignments:  accountAssignmentRepo,
		Province:     studentRepo,
		Routes:       nodeRegistry,
		HashPassword: authUC.HashPassword,
		WithProvince: func(ctx context.Context, provinceCode string) context.Context {
			// The current academic year's node serves new accounts.
			return postgresql.WithAcademicYear(postgresql.WithProvinceCode(ctx, provinceCode), "")
		},
		OnStatusChanged: accountGuard.Invalidate,
	})
	accountUC := account_usecase.NewAccountUseCase(accountRepo)
	// Province admission settings (choices per application, contact details).
	admissionSettingsRepo := repository.NewAdmissionSettingsRepository(provinceRouter)
	admissionSettingsUC := admission_settings_usecase.New(admissionSettingsRepo)
	studentUC := student_usecase.NewStudentUseCase(studentRepo, student_usecase.WithAdmissionSettings(admissionSettingsRepo))
	schoolAdminUC := school_admin_usecase.NewSchoolAdminUseCase(studentRepo)
	districtAdminUC := district_admin_usecase.NewDistrictAdminUseCase(studentRepo, accountRepo)
	managementAdminUC := management_admin_usecase.NewManagementAdminUseCase(studentRepo, accountRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authUC)
	registrationHandler := handlers.NewRegistrationHandler(registrationUC)
	accountHandler := handlers.NewAccountHandler(accountUC)
	studentHandler := handlers.NewStudentHandler(studentUC)
	schoolAdminHandler := handlers.NewSchoolAdminHandler(schoolAdminUC)
	teacherHandler := handlers.NewTeacherHandler(schoolAdminUC)
	districtAdminHandler := handlers.NewDistrictAdminHandler(districtAdminUC)
	managementAdminHandler := handlers.NewManagementAdminHandler(managementAdminUC)
	admissionSettingsHandler := handlers.NewAdmissionSettingsHandler(managementAdminHandler, admissionSettingsUC, accountRepo)
	menuHandler := handlers.NewMenuHandler(menu_usecase.New(repository.NewMenuRepository(dbPool)))
	systemAdminHandler := handlers.NewSystemAdminHandler(systemAdminUC)
	userManagementHandler := handlers.NewUserManagementHandler(userManagementUC)
	provinceManagementHandler := handlers.NewProvinceManagementHandler(provinceManagementUC)

	// Gateway configuration changes go to the system audit log (core.audit_logs).
	auditSystemChanges := middleware.AuditMutations(func(ctx context.Context, audit middleware.MutationAudit) {
		params := make(map[string]any, len(audit.Params))
		for name, value := range audit.Params {
			params[name] = value
		}
		if err := userManagementRepo.WriteAuditLog(ctx, repository.AuditEntry{
			ActorAccountID: audit.AccountID, Action: "system." + strings.ToLower(audit.Method),
			EntityType: "gateway_config", EntityID: audit.Route, IPAddress: audit.IPAddress, Details: params,
		}); err != nil {
			log.Printf("Unable to write system audit log: %v", err)
		}
	})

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
	routes.RegisterMenuRoutes(api, menuHandler)
	routes.RegisterRegistrationRoutes(api, registrationHandler)
	routes.RegisterAccountRoutes(api, accountHandler, authUC)
	routes.RegisterStudentRoutes(api, studentHandler)
	routes.RegisterSchoolAdminRoutes(api, schoolAdminHandler)
	routes.RegisterTeacherRoutes(api, teacherHandler)
	routes.RegisterDistrictAdminRoutes(api, districtAdminHandler)
	routes.RegisterManagementAdminRoutes(api, managementAdminHandler)
	routes.RegisterAdmissionSettingsRoutes(api, admissionSettingsHandler)
	routes.RegisterSystemAdminRoutes(api, systemAdminHandler, auditSystemChanges)
	routes.RegisterUserManagementRoutes(api, userManagementHandler)
	routes.RegisterProvinceManagementRoutes(api, provinceManagementHandler)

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
	DatabaseURL string
	Port        string
	JWTSecret   string
	JWTExpiry   time.Duration
}

func loadConfig() *Config {
	jwtExpiry := 24 * time.Hour
	if expiryStr := os.Getenv("JWT_EXPIRY"); expiryStr != "" {
		if parsed, err := time.ParseDuration(expiryStr); err == nil {
			jwtExpiry = parsed
		}
	}

	// PROVINCE_DATABASE_URL remains an alias for the Hanoi node variable.
	if legacyURL := os.Getenv("PROVINCE_DATABASE_URL"); legacyURL != "" {
		if strings.TrimSpace(os.Getenv("PROVINCE_DATABASE_URL_HN")) == "" {
			_ = os.Setenv("PROVINCE_DATABASE_URL_HN", legacyURL)
		}
	}

	return &Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/admissions_main?sslmode=disable"),
		Port:        getEnv("PORT", "8080"),
		JWTSecret:   getEnv("JWT_SECRET", "your-super-secret-jwt-key-change-in-production"),
		JWTExpiry:   jwtExpiry,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
