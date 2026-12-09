package entity

import (
	"time"

	"github.com/google/uuid"
)

// Unit types an account can be assigned to.
const (
	UnitTypeProvince   = "province"
	UnitTypeDepartment = "department"
	UnitTypeDistrict   = "district"
	UnitTypeSchool     = "school"
)

// ManagedUser is an account as shown to the administrator who manages it.
type ManagedUser struct {
	ID           uuid.UUID  `json:"id"`
	Username     string     `json:"username"`
	DisplayName  string     `json:"display_name"`
	Email        *string    `json:"email,omitempty"`
	Phone        *string    `json:"phone,omitempty"`
	Status       string     `json:"status"`
	RoleCode     string     `json:"role_code"`
	ProvinceCode string     `json:"province_code"`
	ProvinceName string     `json:"province_name"`
	UnitType     string     `json:"unit_type"`
	UnitID       *uuid.UUID `json:"unit_id,omitempty"`
	UnitName     string     `json:"unit_name"`
	CreatedAt    time.Time  `json:"created_at"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
}

// UnitAssignment is an account's assignment to a unit in a province database.
type UnitAssignment struct {
	AccountID uuid.UUID
	RoleCode  string
	UnitType  string
	UnitID    *uuid.UUID
	UnitName  string
	IsActive  bool
}

// NewUnitAssignment links a new account to its unit in a province database.
// At most one of DepartmentID, DistrictID and SchoolID is set; none for a
// province admin.
type NewUnitAssignment struct {
	AccountID    uuid.UUID
	RoleCode     string
	DepartmentID *uuid.UUID
	DistrictID   *uuid.UUID
	SchoolID     *uuid.UUID
}

// UserRoleOption is a role the current administrator may create.
type UserRoleOption struct {
	RoleCode string `json:"role_code"`
	UnitType string `json:"unit_type"`
}

// UserUnitOption is a unit a new account can be assigned to.
type UserUnitOption struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	Type     string    `json:"type"`
	IsActive bool      `json:"is_active"`
}

// UserProvinceOption is a province a system administrator may staff.
type UserProvinceOption struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	HasAdmin bool   `json:"has_admin"`
}

// UserManagementOptions describes what the current administrator can create.
type UserManagementOptions struct {
	ActorRole    string               `json:"actor_role"`
	ProvinceCode string               `json:"province_code"`
	Roles        []UserRoleOption     `json:"roles"`
	Units        []UserUnitOption     `json:"units"`
	Provinces    []UserProvinceOption `json:"provinces"`
}
