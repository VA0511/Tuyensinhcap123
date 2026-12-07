package dto

// LoginRequest represents the login request payload
type LoginRequest struct {
	Username     string `json:"username" validate:"required"`
	Password     string `json:"password" validate:"required,min=6"`
	ProvinceCode string `json:"province_code" validate:"required"`
}

type ProvinceResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// LoginResponse represents the login response payload
type LoginResponse struct {
	AccessToken  string          `json:"access_token"`
	RefreshToken string          `json:"refresh_token"`
	ExpiresIn    int64           `json:"expires_in"`
	Account      AccountResponse `json:"account"`
}

// RefreshTokenRequest represents the refresh token request payload
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// RefreshTokenResponse represents the refresh token response payload
type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// AccountResponse represents the account in responses
type AccountResponse struct {
	ID          string         `json:"id"`
	Username    string         `json:"username"`
	Email       *string        `json:"email,omitempty"`
	DisplayName string         `json:"display_name"`
	Phone       *string        `json:"phone,omitempty"`
	Status      string         `json:"status"`
	Roles       []RoleResponse `json:"roles"`
}

// RoleResponse represents a role in responses
type RoleResponse struct {
	RoleCode     string  `json:"role_code"`
	Scope        string  `json:"scope"`
	ProvinceCode *string `json:"province_code,omitempty"`
}

// UpdateProfileRequest represents the update profile request payload
type UpdateProfileRequest struct {
	DisplayName *string `json:"display_name,omitempty"`
	Phone       *string `json:"phone,omitempty"`
	Email       *string `json:"email,omitempty"`
}

// ChangePasswordRequest represents the change password request payload
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
}
