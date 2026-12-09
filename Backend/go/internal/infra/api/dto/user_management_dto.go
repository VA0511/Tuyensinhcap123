package dto

type CreateUserRequest struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	RoleCode    string `json:"role_code"`
	// ProvinceCode is used only by a system administrator creating a province admin.
	ProvinceCode string `json:"province_code"`
	// UnitID is the department, district or school the account is assigned to.
	UnitID string `json:"unit_id"`
}

type UpdateUserStatusRequest struct {
	Status string `json:"status"`
}
