package dto

// LoginRequest represents the login request payload
type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required,min=6"`
	// ProvinceCode is optional: when empty the province is taken from the
	// account's roles (a system administrator signs in to the gateway).
	ProvinceCode string `json:"province_code"`
	// YearCode optionally selects an academic year; empty means the current year.
	YearCode string `json:"year_code,omitempty"`
}

type ProvinceResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// ProvinceSelectionResponse is returned (409) when an account belongs to
// several provinces and the sign-in must name one of them.
type ProvinceSelectionResponse struct {
	Error     string             `json:"error"`
	Message   string             `json:"message"`
	Provinces []ProvinceResponse `json:"provinces"`
}

// LoginResponse represents the login response payload
type LoginResponse struct {
	AccessToken  string          `json:"access_token"`
	RefreshToken string          `json:"refresh_token"`
	ExpiresIn    int64           `json:"expires_in"`
	Account      AccountResponse `json:"account"`
	// ProvinceCode is the province the session uses (empty for the gateway).
	ProvinceCode string `json:"province_code"`
}

// RegisterStudentRequest creates a student account shared by every province.
// The province is chosen later, when the student applies for admission.
type RegisterStudentRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	LastName  string `json:"last_name"`
	FirstName string `json:"first_name"`
	// DateOfBirth uses the YYYY-MM-DD format.
	DateOfBirth string `json:"date_of_birth"`
	Gender      string `json:"gender,omitempty"`
	Email       string `json:"email,omitempty"`
	Phone       string `json:"phone,omitempty"`
	// Guardian is the student's parent or guardian (no parent account is created).
	Guardian RegisterGuardianRequest `json:"guardian"`
}

// RegisterGuardianRequest is the parent or guardian entered at registration.
type RegisterGuardianRequest struct {
	FullName string `json:"full_name"`
	// Relationship is mother, father, guardian or other.
	Relationship string `json:"relationship"`
	Phone        string `json:"phone"`
	Email        string `json:"email,omitempty"`
	Occupation   string `json:"occupation,omitempty"`
	Address      string `json:"address,omitempty"`
}

// RegisterStudentResponse describes the created student account.
type RegisterStudentResponse struct {
	AccountID   string `json:"account_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

// StudentProvinceResponse is a province a student may apply in.
type StudentProvinceResponse struct {
	Code string `json:"code"`
	Name string `json:"name"`
	// Enrolled is true when the province already holds the student's record.
	Enrolled    bool    `json:"enrolled"`
	StudentCode *string `json:"student_code,omitempty"`
	// Current is true for the province the session uses.
	Current bool `json:"current"`
}

// StudentDetailsRequest is the personal details a student edits after
// registration (the same fields as at registration, without the credentials).
type StudentDetailsRequest struct {
	LastName  string `json:"last_name"`
	FirstName string `json:"first_name"`
	// DateOfBirth uses the YYYY-MM-DD format.
	DateOfBirth string                  `json:"date_of_birth"`
	Gender      string                  `json:"gender,omitempty"`
	Email       string                  `json:"email,omitempty"`
	Phone       string                  `json:"phone,omitempty"`
	Guardian    RegisterGuardianRequest `json:"guardian"`
}

// StudentDetailsResponse is a student's personal details.
type StudentDetailsResponse struct {
	LastName    string `json:"last_name"`
	FirstName   string `json:"first_name"`
	DateOfBirth string `json:"date_of_birth,omitempty"`
	Gender      string `json:"gender,omitempty"`
	Email       string `json:"email,omitempty"`
	Phone       string `json:"phone,omitempty"`
	// Guardian is omitted when none is stored.
	Guardian *RegisterGuardianRequest `json:"guardian,omitempty"`
	// Complete is false when the student still has to fill the details in.
	Complete bool `json:"complete"`
	// UnsyncedProvinces lists, after an edit, the provinces whose student
	// record could not be updated yet.
	UnsyncedProvinces []string `json:"unsynced_provinces,omitempty"`
}

// AdmissionSettingsResponse is a province's admission settings with the
// province (and, for a department administrator, the department) they apply to.
type AdmissionSettingsResponse struct {
	ProvinceCode   string `json:"province_code"`
	ProvinceName   string `json:"province_name"`
	AcademicYear   string `json:"academic_year"`
	DepartmentCode string `json:"department_code,omitempty"`
	DepartmentName string `json:"department_name,omitempty"`
	// Editable is true when the caller may change the settings.
	Editable bool `json:"editable"`
	Settings any  `json:"settings"`
}

// SelectProvinceRequest moves a session to another province.
type SelectProvinceRequest struct {
	RefreshToken string `json:"refresh_token"`
	ProvinceCode string `json:"province_code"`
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
	// Permissions active in the signed-in province (menu and route checks).
	Permissions []string `json:"permissions"`
	// ProvinceCode is the province the session uses (empty for the gateway).
	ProvinceCode string `json:"province_code"`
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
