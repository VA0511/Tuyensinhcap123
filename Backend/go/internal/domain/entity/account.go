package entity

import (
	"time"

	"github.com/google/uuid"
)

// Account represents a user account in the central database
type Account struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	Username        string     `json:"username" db:"username"`
	Email           *string    `json:"email,omitempty" db:"email"`
	PasswordHash    string     `json:"-" db:"password_hash"`
	DisplayName     string     `json:"display_name" db:"display_name"`
	Phone           *string    `json:"phone,omitempty" db:"phone"`
	Status          string     `json:"status" db:"status"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty" db:"email_verified_at"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty" db:"last_login_at"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at" db:"updated_at"`
}

// AccountRole represents a role assigned to an account
type AccountRole struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	AccountID    uuid.UUID  `json:"account_id" db:"account_id"`
	RoleCode     string     `json:"role_code" db:"role_code"`
	Scope        string     `json:"scope" db:"scope"`
	ProvinceCode *string    `json:"province_code,omitempty" db:"province_code"`
	AssignedBy   *uuid.UUID `json:"assigned_by,omitempty" db:"assigned_by"`
	AssignedAt   time.Time  `json:"assigned_at" db:"assigned_at"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty" db:"expires_at"`
}

type Province struct {
	Code string `json:"code" db:"province_code"`
	Name string `json:"name" db:"province_name"`
}

// Session represents a user session
type Session struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	AccountID    uuid.UUID  `json:"account_id" db:"account_id"`
	TokenHash    []byte     `json:"-" db:"token_hash"`
	ProvinceCode *string    `json:"province_code,omitempty" db:"province_code"`
	YearCode     *string    `json:"year_code,omitempty" db:"year_code"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	ExpiresAt    time.Time  `json:"expires_at" db:"expires_at"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	IPAddress    *string    `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent    *string    `json:"user_agent,omitempty" db:"user_agent"`
}

// Role represents a system role
type Role struct {
	RoleCode    string    `json:"role_code" db:"role_code"`
	RoleName    string    `json:"role_name" db:"role_name"`
	Scope       string    `json:"scope" db:"scope"`
	Description *string   `json:"description,omitempty" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// Permission represents a system permission
type Permission struct {
	PermissionCode string    `json:"permission_code" db:"permission_code"`
	PermissionName string    `json:"permission_name" db:"permission_name"`
	Description    *string   `json:"description,omitempty" db:"description"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// AccountWithRoles combines account with its roles
type AccountWithRoles struct {
	Account
	Roles []AccountRole `json:"roles"`
}

// Valid account statuses
const (
	AccountStatusActive   = "active"
	AccountStatusLocked   = "locked"
	AccountStatusDisabled = "disabled"
	AccountStatusPending  = "pending"
)

// Valid role scopes
const (
	RoleScopeGlobal   = "global"
	RoleScopeProvince = "province"
)

// Valid role codes
const (
	RoleSystemAdmin     = "system_admin"
	RoleProvinceAdmin   = "province_admin"
	RoleDepartmentAdmin = "department_admin"
	RoleDistrictAdmin   = "district_admin"
	RoleSchoolAdmin     = "school_admin"
	RoleTeacher         = "teacher"
	RoleStudent         = "student"
)
