package handlers

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/management_admin_usecase"
)

type ManagementAdminHandler struct {
	adminUC management_admin_usecase.ManagementAdminUseCase
}

func NewManagementAdminHandler(adminUC management_admin_usecase.ManagementAdminUseCase) *ManagementAdminHandler {
	return &ManagementAdminHandler{adminUC: adminUC}
}

func (h *ManagementAdminHandler) ProvinceDashboard(c echo.Context) error {
	if err := h.requireProvinceAdmin(c); err != nil {
		return err
	}
	data, err := h.adminUC.GetProvinceStats(c.Request().Context())
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) ProvinceUnits(c echo.Context) error {
	if err := h.requireProvinceAdmin(c); err != nil {
		return err
	}
	data, err := h.adminUC.ListProvinceUnits(c.Request().Context())
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) ProvinceSchools(c echo.Context) error {
	if err := h.requireProvinceAdmin(c); err != nil {
		return err
	}
	data, err := h.adminUC.ListProvinceSchools(c.Request().Context())
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) ProvinceExams(c echo.Context) error {
	if err := h.requireProvinceAdmin(c); err != nil {
		return err
	}
	data, err := h.adminUC.ListProvinceExams(c.Request().Context())
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) ProvinceApplications(c echo.Context) error {
	if err := h.requireProvinceAdmin(c); err != nil {
		return err
	}
	data, err := h.adminUC.ListProvinceApplications(c.Request().Context())
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) ProvinceQuotas(c echo.Context) error {
	if err := h.requireProvinceAdmin(c); err != nil {
		return err
	}
	data, err := h.adminUC.ListProvinceQuotas(c.Request().Context())
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) ProvinceAccounts(c echo.Context) error {
	if err := h.requireProvinceAdmin(c); err != nil {
		return err
	}
	data, err := h.adminUC.ListProvinceAccounts(c.Request().Context())
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) ProvinceReports(c echo.Context) error {
	if err := h.requireProvinceAdmin(c); err != nil {
		return err
	}
	data, err := h.adminUC.ListProvinceReports(c.Request().Context())
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) DepartmentDashboard(c echo.Context) error {
	departmentID, err := h.departmentID(c)
	if err != nil {
		return err
	}
	data, err := h.adminUC.GetDepartmentStats(c.Request().Context(), departmentID)
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) DepartmentSchools(c echo.Context) error {
	departmentID, err := h.departmentID(c)
	if err != nil {
		return err
	}
	data, err := h.adminUC.ListDepartmentSchools(c.Request().Context(), departmentID)
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) DepartmentApplications(c echo.Context) error {
	departmentID, err := h.departmentID(c)
	if err != nil {
		return err
	}
	data, err := h.adminUC.ListDepartmentApplications(c.Request().Context(), departmentID)
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) DepartmentQuotas(c echo.Context) error {
	departmentID, err := h.departmentID(c)
	if err != nil {
		return err
	}
	data, err := h.adminUC.ListDepartmentQuotas(c.Request().Context(), departmentID)
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) DepartmentInspections(c echo.Context) error {
	departmentID, err := h.departmentID(c)
	if err != nil {
		return err
	}
	data, err := h.adminUC.ListDepartmentInspections(c.Request().Context(), departmentID)
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) DepartmentAccounts(c echo.Context) error {
	departmentID, err := h.departmentID(c)
	if err != nil {
		return err
	}
	data, err := h.adminUC.ListDepartmentAccounts(c.Request().Context(), departmentID)
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) DepartmentReports(c echo.Context) error {
	departmentID, err := h.departmentID(c)
	if err != nil {
		return err
	}
	data, err := h.adminUC.ListDepartmentReports(c.Request().Context(), departmentID)
	if err != nil {
		return managementAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ManagementAdminHandler) requireProvinceAdmin(c echo.Context) error {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
	}
	err := h.adminUC.ValidateProvinceAdmin(c.Request().Context(), accountID)
	switch {
	case errors.Is(err, repository.ErrProvinceAdminNotFound):
		return c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: "province_assignment_missing", Message: "No active province assignment is linked to this account"})
	case errors.Is(err, repository.ErrAmbiguousProvinceAdmin):
		return c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "multiple_province_assignments", Message: "This account has multiple active province assignments"})
	case err != nil:
		return managementAdminInternalError(c)
	default:
		return nil
	}
}

func (h *ManagementAdminHandler) departmentID(c echo.Context) (uuid.UUID, error) {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return uuid.Nil, c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
	}
	departmentID, err := h.adminUC.GetDepartmentIDForAccount(c.Request().Context(), accountID)
	switch {
	case errors.Is(err, repository.ErrDepartmentAdminNotFound):
		return uuid.Nil, c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: "department_assignment_missing", Message: "No active department is assigned to this account"})
	case errors.Is(err, repository.ErrAmbiguousDepartmentAdmin):
		return uuid.Nil, c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "multiple_department_assignments", Message: "This account is assigned to multiple departments"})
	case err != nil:
		return uuid.Nil, managementAdminInternalError(c)
	default:
		return departmentID, nil
	}
}

func managementAdminInternalError(c echo.Context) error {
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
		Error: "internal_error", Message: "An error occurred while loading management admin data",
	})
}
