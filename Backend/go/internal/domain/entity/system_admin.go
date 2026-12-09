package entity

import "time"

// Database node statuses.
const (
	NodeStatusActive      = "active"
	NodeStatusMaintenance = "maintenance"
	NodeStatusDisabled    = "disabled"
)

// ManagedProvince is a province as seen by the system administrator.
type ManagedProvince struct {
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	IsActive     bool      `json:"is_active"`
	RouteCount   int       `json:"route_count"`
	CurrentNode  *string   `json:"current_node,omitempty"`
	AdminCount   int       `json:"admin_count"`
	AccountCount int       `json:"account_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// DatabaseNode is one provincial database. Its connection string lives in the
// environment variable named by ConnectionEnv and is never exposed.
type DatabaseNode struct {
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	ConnectionEnv string    `json:"connection_env"`
	Status        string    `json:"status"`
	Description   *string   `json:"description,omitempty"`
	RouteCount    int       `json:"route_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// DatabaseNodeView adds runtime information to a stored node.
type DatabaseNodeView struct {
	DatabaseNode
	EnvConfigured bool `json:"env_configured"`
}

// NodeHealth is the result of a node connection check.
type NodeHealth struct {
	Code          string `json:"code"`
	EnvConfigured bool   `json:"env_configured"`
	Reachable     bool   `json:"reachable"`
	LatencyMS     int64  `json:"latency_ms"`
	Message       string `json:"message"`
}

// ManagedAcademicYear is a central academic-year record.
type ManagedAcademicYear struct {
	Code        string    `json:"code"`
	DisplayName string    `json:"display_name"`
	StartsOn    time.Time `json:"starts_on"`
	EndsOn      time.Time `json:"ends_on"`
	IsCurrent   bool      `json:"is_current"`
	RouteCount  int       `json:"route_count"`
}

// ProvinceYearRoute maps a province and academic year to a database node.
type ProvinceYearRoute struct {
	ProvinceCode string    `json:"province_code"`
	ProvinceName string    `json:"province_name"`
	YearCode     string    `json:"year_code"`
	YearName     string    `json:"year_name"`
	IsCurrent    bool      `json:"is_current_year"`
	NodeCode     string    `json:"node_code"`
	NodeName     string    `json:"node_name"`
	NodeStatus   string    `json:"node_status"`
	IsActive     bool      `json:"is_active"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SystemOverview summarizes the gateway configuration.
type SystemOverview struct {
	ProvinceCount       int    `json:"province_count"`
	ActiveProvinceCount int    `json:"active_province_count"`
	NodeCount           int    `json:"node_count"`
	ActiveNodeCount     int    `json:"active_node_count"`
	RouteCount          int    `json:"route_count"`
	AccountCount        int    `json:"account_count"`
	ProvinceAdminCount  int    `json:"province_admin_count"`
	CurrentYearCode     string `json:"current_year_code"`
	// Active provinces that cannot be routed for the current year.
	UnroutedProvinces []string `json:"unrouted_provinces"`
}
