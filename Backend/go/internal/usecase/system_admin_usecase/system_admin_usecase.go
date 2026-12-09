package system_admin_usecase

import (
	"context"
	"errors"
	"log"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

// ValidationError reports invalid input; its message is safe to return to clients.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(message string) error { return &ValidationError{Message: message} }

// Node connection variables must use one of these prefixes so a node can never
// be pointed at an unrelated secret such as JWT_SECRET.
var allowedEnvPrefixes = []string{"PROVINCE_DATABASE_URL_", "NODE_DATABASE_URL_"}

var (
	provinceCodePattern = regexp.MustCompile(`^[A-Z0-9_]{2,20}$`)
	nodeCodePattern     = regexp.MustCompile(`^[A-Z0-9_-]{2,60}$`)
	envNamePattern      = regexp.MustCompile(`^[A-Z_][A-Z0-9_]{0,119}$`)
	yearCodePattern     = regexp.MustCompile(`^\d{4}-\d{4}$`)
)

const nodeCheckTimeout = 5 * time.Second

// NodeRuntime is the live routing layer that serves provincial requests.
type NodeRuntime interface {
	Reload(ctx context.Context) error
	EnvConfigured(env string) bool
	Ping(ctx context.Context, env string) error
}

type ProvinceInput struct {
	Code     string
	Name     string
	IsActive bool
}

type NodeInput struct {
	Code          string
	Name          string
	ConnectionEnv string
	Status        string
	Description   string
}

type AcademicYearInput struct {
	Code        string
	DisplayName string
	StartsOn    string
	EndsOn      string
}

type RouteInput struct {
	ProvinceCode string
	YearCode     string
	NodeCode     string
	IsActive     bool
}

type SystemAdminUseCase interface {
	GetOverview(ctx context.Context) (*entity.SystemOverview, error)

	ListProvinces(ctx context.Context) ([]entity.ManagedProvince, error)
	CreateProvince(ctx context.Context, input ProvinceInput) error
	UpdateProvince(ctx context.Context, code string, input ProvinceInput) error

	ListNodes(ctx context.Context) ([]entity.DatabaseNodeView, error)
	CreateNode(ctx context.Context, input NodeInput) error
	UpdateNode(ctx context.Context, code string, input NodeInput) error
	DeleteNode(ctx context.Context, code string) error
	CheckNode(ctx context.Context, code string) (*entity.NodeHealth, error)

	ListAcademicYears(ctx context.Context) ([]entity.ManagedAcademicYear, error)
	CreateAcademicYear(ctx context.Context, input AcademicYearInput) error
	SetCurrentAcademicYear(ctx context.Context, code string) error

	ListRoutes(ctx context.Context) ([]entity.ProvinceYearRoute, error)
	SaveRoute(ctx context.Context, input RouteInput) error
	DeleteRoute(ctx context.Context, provinceCode, yearCode string) error
}

type systemAdminUseCase struct {
	repo    repository.SystemAdminRepository
	runtime NodeRuntime
}

func NewSystemAdminUseCase(repo repository.SystemAdminRepository, runtime NodeRuntime) SystemAdminUseCase {
	return &systemAdminUseCase{repo: repo, runtime: runtime}
}

func (u *systemAdminUseCase) GetOverview(ctx context.Context) (*entity.SystemOverview, error) {
	return u.repo.GetOverview(ctx)
}

func (u *systemAdminUseCase) ListProvinces(ctx context.Context) ([]entity.ManagedProvince, error) {
	return u.repo.ListProvinces(ctx)
}

func (u *systemAdminUseCase) CreateProvince(ctx context.Context, input ProvinceInput) error {
	code := normalizeCode(input.Code)
	if !provinceCodePattern.MatchString(code) {
		return invalid("Province code must be 2-20 letters, digits or underscores")
	}
	name, err := requiredText(input.Name, 200, "Province name")
	if err != nil {
		return err
	}
	if err := u.repo.CreateProvince(ctx, code, name, input.IsActive); err != nil {
		return err
	}
	u.reload(ctx)
	return nil
}

func (u *systemAdminUseCase) UpdateProvince(ctx context.Context, code string, input ProvinceInput) error {
	name, err := requiredText(input.Name, 200, "Province name")
	if err != nil {
		return err
	}
	if err := u.repo.UpdateProvince(ctx, normalizeCode(code), name, input.IsActive); err != nil {
		return err
	}
	u.reload(ctx)
	return nil
}

func (u *systemAdminUseCase) ListNodes(ctx context.Context) ([]entity.DatabaseNodeView, error) {
	nodes, err := u.repo.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]entity.DatabaseNodeView, len(nodes))
	for i, node := range nodes {
		views[i] = entity.DatabaseNodeView{
			DatabaseNode:  node,
			EnvConfigured: u.runtime.EnvConfigured(node.ConnectionEnv),
		}
	}
	return views, nil
}

func (u *systemAdminUseCase) CreateNode(ctx context.Context, input NodeInput) error {
	node, err := validateNode(input.Code, input)
	if err != nil {
		return err
	}
	if err := u.repo.CreateNode(ctx, node); err != nil {
		return err
	}
	u.reload(ctx)
	return nil
}

func (u *systemAdminUseCase) UpdateNode(ctx context.Context, code string, input NodeInput) error {
	node, err := validateNode(code, input)
	if err != nil {
		return err
	}
	if err := u.repo.UpdateNode(ctx, node); err != nil {
		return err
	}
	u.reload(ctx)
	return nil
}

func (u *systemAdminUseCase) DeleteNode(ctx context.Context, code string) error {
	if err := u.repo.DeleteNode(ctx, normalizeCode(code)); err != nil {
		return err
	}
	u.reload(ctx)
	return nil
}

func (u *systemAdminUseCase) CheckNode(ctx context.Context, code string) (*entity.NodeHealth, error) {
	node, err := u.repo.GetNode(ctx, normalizeCode(code))
	if err != nil {
		return nil, err
	}
	health := &entity.NodeHealth{Code: node.Code, EnvConfigured: u.runtime.EnvConfigured(node.ConnectionEnv)}
	if !health.EnvConfigured {
		health.Message = "Connection variable is not set on the backend"
		return health, nil
	}

	checkCtx, cancel := context.WithTimeout(ctx, nodeCheckTimeout)
	defer cancel()
	started := time.Now()
	err = u.runtime.Ping(checkCtx, node.ConnectionEnv)
	health.LatencyMS = time.Since(started).Milliseconds()
	if err != nil {
		// The driver error may echo the connection string, so it is only logged.
		log.Printf("Database node %s connection check failed: %v", node.Code, err)
		health.Message = "Unable to connect to the database"
		return health, nil
	}
	health.Reachable = true
	health.Message = "Connected"
	return health, nil
}

func (u *systemAdminUseCase) ListAcademicYears(ctx context.Context) ([]entity.ManagedAcademicYear, error) {
	return u.repo.ListAcademicYears(ctx)
}

func (u *systemAdminUseCase) CreateAcademicYear(ctx context.Context, input AcademicYearInput) error {
	code := strings.TrimSpace(input.Code)
	if !yearCodePattern.MatchString(code) {
		return invalid("Academic year code must look like 2026-2027")
	}
	name, err := requiredText(input.DisplayName, 100, "Display name")
	if err != nil {
		return err
	}
	startsOn, err := time.Parse(time.DateOnly, strings.TrimSpace(input.StartsOn))
	if err != nil {
		return invalid("Start date must be a valid date (YYYY-MM-DD)")
	}
	endsOn, err := time.Parse(time.DateOnly, strings.TrimSpace(input.EndsOn))
	if err != nil {
		return invalid("End date must be a valid date (YYYY-MM-DD)")
	}
	if endsOn.Before(startsOn) {
		return invalid("End date must not be before the start date")
	}
	if err := u.repo.CreateAcademicYear(ctx, entity.ManagedAcademicYear{
		Code: code, DisplayName: name, StartsOn: startsOn, EndsOn: endsOn,
	}); err != nil {
		return err
	}
	u.reload(ctx)
	return nil
}

func (u *systemAdminUseCase) SetCurrentAcademicYear(ctx context.Context, code string) error {
	if err := u.repo.SetCurrentAcademicYear(ctx, strings.TrimSpace(code)); err != nil {
		return err
	}
	u.reload(ctx)
	return nil
}

func (u *systemAdminUseCase) ListRoutes(ctx context.Context) ([]entity.ProvinceYearRoute, error) {
	return u.repo.ListRoutes(ctx)
}

func (u *systemAdminUseCase) SaveRoute(ctx context.Context, input RouteInput) error {
	provinceCode := normalizeCode(input.ProvinceCode)
	yearCode := strings.TrimSpace(input.YearCode)
	nodeCode := normalizeCode(input.NodeCode)
	if provinceCode == "" || yearCode == "" || nodeCode == "" {
		return invalid("Province, academic year and node are required")
	}
	if err := u.repo.UpsertRoute(ctx, provinceCode, yearCode, nodeCode, input.IsActive); err != nil {
		return err
	}
	u.reload(ctx)
	return nil
}

func (u *systemAdminUseCase) DeleteRoute(ctx context.Context, provinceCode, yearCode string) error {
	if err := u.repo.DeleteRoute(ctx, normalizeCode(provinceCode), strings.TrimSpace(yearCode)); err != nil {
		return err
	}
	u.reload(ctx)
	return nil
}

// reload applies a configuration change to request routing immediately. A
// failure is not fatal: the router refreshes itself periodically.
func (u *systemAdminUseCase) reload(ctx context.Context) {
	if err := u.runtime.Reload(ctx); err != nil {
		log.Printf("Unable to reload database routes after a configuration change: %v", err)
	}
}

func validateNode(code string, input NodeInput) (entity.DatabaseNode, error) {
	node := entity.DatabaseNode{
		Code:          normalizeCode(code),
		ConnectionEnv: strings.ToUpper(strings.TrimSpace(input.ConnectionEnv)),
		Status:        strings.ToLower(strings.TrimSpace(input.Status)),
	}
	if !nodeCodePattern.MatchString(node.Code) {
		return node, invalid("Node code must be 2-60 letters, digits, '_' or '-'")
	}
	name, err := requiredText(input.Name, 200, "Node name")
	if err != nil {
		return node, err
	}
	node.Name = name
	if !envNamePattern.MatchString(node.ConnectionEnv) || !hasAllowedEnvPrefix(node.ConnectionEnv) {
		return node, invalid("Connection variable must start with PROVINCE_DATABASE_URL_ or NODE_DATABASE_URL_")
	}
	if node.Status == "" {
		node.Status = entity.NodeStatusActive
	}
	switch node.Status {
	case entity.NodeStatusActive, entity.NodeStatusMaintenance, entity.NodeStatusDisabled:
	default:
		return node, invalid("Status must be active, maintenance or disabled")
	}
	if description := strings.TrimSpace(input.Description); description != "" {
		if utf8.RuneCountInString(description) > 1000 {
			return node, invalid("Description must be at most 1000 characters")
		}
		node.Description = &description
	}
	return node, nil
}

func hasAllowedEnvPrefix(env string) bool {
	for _, prefix := range allowedEnvPrefixes {
		if strings.HasPrefix(env, prefix) && len(env) > len(prefix) {
			return true
		}
	}
	return false
}

func requiredText(value string, maxLength int, field string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", invalid(field + " is required")
	}
	if utf8.RuneCountInString(value) > maxLength {
		return "", invalid(field + " is too long")
	}
	return value, nil
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// IsValidationError reports whether err is a ValidationError.
func IsValidationError(err error) (*ValidationError, bool) {
	var validationErr *ValidationError
	ok := errors.As(err, &validationErr)
	return validationErr, ok
}
