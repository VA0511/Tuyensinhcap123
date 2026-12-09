package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/usecase/user_management_usecase"
)

// UserManagementHandler lets administrators create and lock accounts within
// their own scope.
type UserManagementHandler struct {
	usersUC user_management_usecase.UserManagementUseCase
}

func NewUserManagementHandler(usersUC user_management_usecase.UserManagementUseCase) *UserManagementHandler {
	return &UserManagementHandler{usersUC: usersUC}
}

func (h *UserManagementHandler) Options(c echo.Context) error {
	actor, ok := userManagementActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	data, err := h.usersUC.GetOptions(c.Request().Context(), actor)
	if err != nil {
		return userManagementError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *UserManagementHandler) List(c echo.Context) error {
	actor, ok := userManagementActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	data, err := h.usersUC.ListUsers(c.Request().Context(), actor, c.QueryParam("province_code"))
	if err != nil {
		return userManagementError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *UserManagementHandler) Create(c echo.Context) error {
	actor, ok := userManagementActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	var req dto.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid request body"})
	}
	user, err := h.usersUC.CreateUser(c.Request().Context(), actor, user_management_usecase.CreateUserInput{
		Username: req.Username, Password: req.Password, DisplayName: req.DisplayName,
		Email: req.Email, Phone: req.Phone, RoleCode: req.RoleCode,
		ProvinceCode: req.ProvinceCode, UnitID: req.UnitID,
	})
	if err != nil {
		return userManagementError(c, err)
	}
	return c.JSON(http.StatusCreated, user)
}

func (h *UserManagementHandler) UpdateStatus(c echo.Context) error {
	actor, ok := userManagementActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	accountID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "user_not_found", Message: "User not found"})
	}
	var req dto.UpdateUserStatusRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid request body"})
	}
	if err := h.usersUC.SetUserStatus(c.Request().Context(), actor, accountID, req.Status); err != nil {
		return userManagementError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "User status updated"})
}

// userManagementActor builds the actor from the claims set by JWTAuth.
func userManagementActor(c echo.Context) (user_management_usecase.Actor, bool) {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return user_management_usecase.Actor{}, false
	}
	roles, _ := c.Get("roles").([]dto.RoleResponse)
	provinceCode, _ := c.Get("province_code").(string)

	actor := user_management_usecase.Actor{AccountID: accountID, ProvinceCode: provinceCode}
	for _, role := range roles {
		switch {
		case role.Scope == "global" && role.RoleCode == "system_admin":
			actor.IsSystemAdmin = true
		case role.Scope == "province" && role.ProvinceCode != nil && provinceCode != "" &&
			strings.EqualFold(*role.ProvinceCode, provinceCode):
			actor.ProvinceRoles = append(actor.ProvinceRoles, role.RoleCode)
		}
	}
	return actor, true
}

func unauthorizedUserManagement(c echo.Context) error {
	return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
}

func userManagementError(c echo.Context, err error) error {
	if validationErr, ok := user_management_usecase.IsValidationError(err); ok {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation_error", Message: validationErr.Message})
	}
	type mapped struct {
		target  error
		status  int
		code    string
		message string
	}
	for _, m := range []mapped{
		{user_management_usecase.ErrScopeMissing, http.StatusForbidden, "scope_missing", "No active management assignment is linked to this account"},
		{user_management_usecase.ErrRoleNotAllowed, http.StatusForbidden, "role_not_allowed", "You cannot create accounts with this role"},
		{user_management_usecase.ErrUnitNotAllowed, http.StatusForbidden, "unit_not_allowed", "The selected unit is outside your scope or inactive"},
		{user_management_usecase.ErrUsernameTaken, http.StatusConflict, "username_taken", "Username is already used"},
		{user_management_usecase.ErrEmailTaken, http.StatusConflict, "email_taken", "Email is already used"},
		{user_management_usecase.ErrProvinceAdminExists, http.StatusConflict, "province_admin_exists", "This province already has an administrator"},
		{user_management_usecase.ErrProvinceUnavailable, http.StatusBadRequest, "province_unavailable", "Province is inactive or not routed to a database node"},
		{user_management_usecase.ErrUserNotFound, http.StatusNotFound, "user_not_found", "User not found"},
		{user_management_usecase.ErrUserOutOfScope, http.StatusForbidden, "user_out_of_scope", "This user is outside your scope"},
		{user_management_usecase.ErrSelfUpdate, http.StatusBadRequest, "cannot_update_self", "You cannot change your own status"},
	} {
		if errors.Is(err, m.target) {
			return c.JSON(m.status, dto.ErrorResponse{Error: m.code, Message: m.message})
		}
	}
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
		Error: "internal_error", Message: "An error occurred while managing users",
	})
}
