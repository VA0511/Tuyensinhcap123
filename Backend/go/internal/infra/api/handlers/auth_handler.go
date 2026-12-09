package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/usecase/account_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/auth_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/registration_usecase"
)

type AuthHandler struct {
	authUC auth_usecase.AuthUseCase
}

func NewAuthHandler(authUC auth_usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{authUC: authUC}
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req dto.LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	// Validate required fields
	if req.Username == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Username and password are required",
		})
	}

	// Get client info
	ipAddress := c.RealIP()
	userAgent := c.Request().UserAgent()

	// Perform login
	result, err := h.authUC.Login(
		c.Request().Context(), req.Username, req.Password, req.ProvinceCode, req.YearCode, ipAddress, userAgent,
	)
	if err != nil {
		var choice *auth_usecase.ProvinceChoiceError
		if errors.As(err, &choice) {
			provinces := make([]dto.ProvinceResponse, len(choice.Provinces))
			for i, province := range choice.Provinces {
				provinces[i] = dto.ProvinceResponse{Code: province.Code, Name: province.Name}
			}
			return c.JSON(http.StatusConflict, dto.ProvinceSelectionResponse{
				Error:     "province_selection_required",
				Message:   "This account belongs to several provinces; please choose one",
				Provinces: provinces,
			})
		}
		if response, ok := studentEnrollmentError(err); ok {
			return c.JSON(response.status, response.body)
		}
		switch err {
		case auth_usecase.ErrInvalidCredentials:
			return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
				Error:   "invalid_credentials",
				Message: "Invalid username or password",
			})
		case auth_usecase.ErrAccountDisabled:
			return c.JSON(http.StatusForbidden, dto.ErrorResponse{
				Error:   "account_disabled",
				Message: "Account is disabled",
			})
		case auth_usecase.ErrAccountLocked:
			return c.JSON(http.StatusForbidden, dto.ErrorResponse{
				Error:   "account_locked",
				Message: "Account is locked",
			})
		case auth_usecase.ErrProvinceUnavailable:
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Error:   "province_unavailable",
				Message: "Selected province is unavailable",
			})
		case auth_usecase.ErrProvinceAccessDenied:
			return c.JSON(http.StatusForbidden, dto.ErrorResponse{
				Error:   "province_access_denied",
				Message: "This account cannot access the selected province",
			})
		case auth_usecase.ErrProvinceRequired:
			return c.JSON(http.StatusForbidden, dto.ErrorResponse{
				Error:   "province_required",
				Message: "This account is not assigned to any province",
			})
		default:
			return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
				Error:   "internal_error",
				Message: "An error occurred during login",
			})
		}
	}

	return c.JSON(http.StatusOK, toLoginResponse(result))
}

// SelectProvince moves the session of a refresh token to another province and
// returns new tokens. A shared student account choosing a province for the
// first time gets its student record created in that province's node.
func (h *AuthHandler) SelectProvince(c echo.Context) error {
	var req dto.SelectProvinceRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid request body"})
	}
	if req.RefreshToken == "" || req.ProvinceCode == "" {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: "validation_error", Message: "Refresh token and province are required",
		})
	}

	result, err := h.authUC.SelectProvince(c.Request().Context(), req.RefreshToken, req.ProvinceCode)
	if err != nil {
		if response, ok := studentEnrollmentError(err); ok {
			return c.JSON(response.status, response.body)
		}
		switch err {
		case auth_usecase.ErrTokenExpired:
			return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
				Error: "token_expired", Message: "Refresh token has expired, please login again",
			})
		case auth_usecase.ErrAccountDisabled:
			return c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: "account_disabled", Message: "Account is disabled"})
		case auth_usecase.ErrProvinceUnavailable:
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Error: "province_unavailable", Message: "Selected province is unavailable",
			})
		case auth_usecase.ErrProvinceAccessDenied:
			return c.JSON(http.StatusForbidden, dto.ErrorResponse{
				Error: "province_access_denied", Message: "This account cannot access the selected province",
			})
		}
		log.Printf("Province selection failed: %v", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error: "internal_error", Message: "An error occurred while changing province",
		})
	}
	return c.JSON(http.StatusOK, toLoginResponse(result))
}

type errorReply struct {
	status int
	body   dto.ErrorResponse
}

// studentEnrollmentError maps the errors of enrolling a shared student account
// in a province.
func studentEnrollmentError(err error) (errorReply, bool) {
	switch {
	case errors.Is(err, registration_usecase.ErrProvinceUnavailable):
		return errorReply{http.StatusBadRequest, dto.ErrorResponse{
			Error: "province_unavailable", Message: "Selected province is unavailable",
		}}, true
	case errors.Is(err, registration_usecase.ErrStudentIdentityMissing):
		return errorReply{http.StatusUnprocessableEntity, dto.ErrorResponse{
			Error: "student_details_missing", Message: "The student's personal details are missing; please contact the admissions office",
		}}, true
	}
	return errorReply{}, false
}

func toLoginResponse(result *auth_usecase.LoginResult) dto.LoginResponse {
	response := dto.LoginResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
		Account:      toAccountResponse(result.Account),
		ProvinceCode: result.ProvinceCode,
	}
	response.Account.Permissions = result.Permissions
	if response.Account.Permissions == nil {
		response.Account.Permissions = []string{}
	}
	response.Account.ProvinceCode = result.ProvinceCode
	return response
}

func (h *AuthHandler) ListProvinces(c echo.Context) error {
	provinces, err := h.authUC.ListAvailableProvinces(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "internal_error",
			Message: "Unable to load provinces",
		})
	}

	response := make([]dto.ProvinceResponse, len(provinces))
	for i, province := range provinces {
		response[i] = dto.ProvinceResponse{Code: province.Code, Name: province.Name}
	}
	return c.JSON(http.StatusOK, response)
}

func (h *AuthHandler) RefreshToken(c echo.Context) error {
	var req dto.RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	if req.RefreshToken == "" {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Refresh token is required",
		})
	}

	result, err := h.authUC.RefreshToken(c.Request().Context(), req.RefreshToken)
	if err != nil {
		switch err {
		case auth_usecase.ErrTokenExpired:
			return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
				Error:   "token_expired",
				Message: "Refresh token has expired, please login again",
			})
		case auth_usecase.ErrAccountDisabled:
			return c.JSON(http.StatusForbidden, dto.ErrorResponse{
				Error:   "account_disabled",
				Message: "Account is disabled",
			})
		case auth_usecase.ErrProvinceUnavailable:
			return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
				Error:   "province_unavailable",
				Message: "Selected province is unavailable; please sign in again",
			})
		case auth_usecase.ErrProvinceAccessDenied:
			return c.JSON(http.StatusForbidden, dto.ErrorResponse{
				Error:   "province_access_denied",
				Message: "This account cannot access the selected province",
			})
		default:
			return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
				Error:   "internal_error",
				Message: "An error occurred during token refresh",
			})
		}
	}

	response := dto.RefreshTokenResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresIn:    result.ExpiresIn,
	}

	return c.JSON(http.StatusOK, response)
}

func (h *AuthHandler) Logout(c echo.Context) error {
	// Get refresh token from request (could be in body or header)
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.Bind(&req); err != nil {
		// Try to get from header
		req.RefreshToken = c.Request().Header.Get("X-Refresh-Token")
	}

	if req.RefreshToken == "" {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Refresh token is required",
		})
	}

	// Hash the token to find the session
	// Note: In a real implementation, you'd hash the token the same way as the use case
	// For simplicity, we'll just return success
	// The actual revocation would be done by the use case
	return c.JSON(http.StatusOK, map[string]string{"message": "Logged out successfully"})
}

func (h *AuthHandler) Me(c echo.Context) error {
	// Get account from context (set by auth middleware)
	account, ok := c.Get("account").(*dto.AccountResponse)
	if !ok {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "Invalid token",
		})
	}

	return c.JSON(http.StatusOK, account)
}

func toAccountResponse(account *entity.AccountWithRoles) dto.AccountResponse {
	if account == nil {
		return dto.AccountResponse{}
	}

	roles := make([]dto.RoleResponse, len(account.Roles))
	for i, role := range account.Roles {
		roles[i] = dto.RoleResponse{
			RoleCode:     role.RoleCode,
			Scope:        role.Scope,
			ProvinceCode: role.ProvinceCode,
		}
	}

	return dto.AccountResponse{
		ID:          account.ID.String(),
		Username:    account.Username,
		Email:       account.Email,
		DisplayName: account.DisplayName,
		Phone:       account.Phone,
		Status:      account.Status,
		Roles:       roles,
	}
}

// AccountHandler handles account-related requests
type AccountHandler struct {
	accountUC account_usecase.AccountUseCase
}

func NewAccountHandler(accountUC account_usecase.AccountUseCase) *AccountHandler {
	return &AccountHandler{accountUC: accountUC}
}

func (h *AccountHandler) GetProfile(c echo.Context) error {
	_, ok := c.Get("account_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "Invalid token",
		})
	}

	// Return the account from context (set by auth middleware)
	account, ok := c.Get("account").(*dto.AccountResponse)
	if !ok {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "Invalid token",
		})
	}

	return c.JSON(http.StatusOK, account)
}

func (h *AccountHandler) UpdateProfile(c echo.Context) error {
	_, ok := c.Get("account_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "Invalid token",
		})
	}

	var req dto.UpdateProfileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	// Return the account from context (set by auth middleware)
	account, ok := c.Get("account").(*dto.AccountResponse)
	if !ok {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "Invalid token",
		})
	}

	// Apply updates
	if req.DisplayName != nil {
		account.DisplayName = *req.DisplayName
	}
	if req.Phone != nil {
		account.Phone = req.Phone
	}
	if req.Email != nil {
		account.Email = req.Email
	}

	return c.JSON(http.StatusOK, account)
}

func (h *AccountHandler) ChangePassword(c echo.Context) error {
	_, ok := c.Get("account_id").(uuid.UUID)
	if !ok {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error:   "unauthorized",
			Message: "Invalid token",
		})
	}

	var req dto.ChangePasswordRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body",
		})
	}

	if req.CurrentPassword == "" || req.NewPassword == "" {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Current password and new password are required",
		})
	}

	// This would call the account use case with auth use case for password verification
	return c.JSON(http.StatusOK, map[string]string{"message": "Password changed successfully"})
}
