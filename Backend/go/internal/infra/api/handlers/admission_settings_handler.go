package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/usecase/admission_settings_usecase"
)

// ProvinceLister lists the active provinces (gateway).
type ProvinceLister interface {
	ListActiveProvinces(ctx context.Context) ([]entity.Province, error)
}

// AdmissionSettingsHandler serves the province's admission settings: edited by
// the province administrator (or a system administrator working in the
// province), viewed by department administrators.
type AdmissionSettingsHandler struct {
	admin     *ManagementAdminHandler
	settings  admission_settings_usecase.UseCase
	provinces ProvinceLister
}

func NewAdmissionSettingsHandler(admin *ManagementAdminHandler, settings admission_settings_usecase.UseCase, provinces ProvinceLister) *AdmissionSettingsHandler {
	return &AdmissionSettingsHandler{admin: admin, settings: settings, provinces: provinces}
}

// ProvinceSettings returns the settings of the session's province.
func (h *AdmissionSettingsHandler) ProvinceSettings(c echo.Context) error {
	if handled, err := h.admin.requireProvinceAdmin(c); err != nil || handled {
		return err
	}
	settings, err := h.settings.Get(c.Request().Context())
	if err != nil {
		return settingsInternalError(c, err)
	}
	response := h.response(c, settings)
	response.Editable = hasPermission(c, "settings.manage")
	return c.JSON(http.StatusOK, response)
}

// UpdateProvinceSettings saves the settings of the session's province.
func (h *AdmissionSettingsHandler) UpdateProvinceSettings(c echo.Context) error {
	if handled, err := h.admin.requireProvinceAdmin(c); err != nil || handled {
		return err
	}
	accountID, err := reviewerID(c)
	if err != nil {
		return err
	}
	var request entity.AdmissionSettings
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid request body"})
	}
	settings, err := h.settings.Update(c.Request().Context(), accountID, request)
	var validationErr *admission_settings_usecase.ValidationError
	if errors.As(err, &validationErr) {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation_error", Message: validationErr.Message})
	}
	if err != nil {
		return settingsInternalError(c, err)
	}
	response := h.response(c, settings)
	response.Editable = true
	return c.JSON(http.StatusOK, response)
}

// DepartmentSettings shows a department administrator its unit and, read-only,
// the province's admission settings.
func (h *AdmissionSettingsHandler) DepartmentSettings(c echo.Context) error {
	departmentID, handled, err := h.admin.departmentID(c)
	if err != nil || handled {
		return err
	}
	settings, err := h.settings.Get(c.Request().Context())
	if err != nil {
		return settingsInternalError(c, err)
	}
	response := h.response(c, settings)
	response.DepartmentCode, response.DepartmentName, err = h.admin.adminUC.GetDepartmentUnit(c.Request().Context(), departmentID)
	if err != nil {
		return settingsInternalError(c, err)
	}
	return c.JSON(http.StatusOK, response)
}

// response fills in the session's province and academic year.
func (h *AdmissionSettingsHandler) response(c echo.Context, settings *entity.AdmissionSettings) dto.AdmissionSettingsResponse {
	provinceCode, _ := c.Get("province_code").(string)
	yearCode, _ := c.Get("year_code").(string)
	response := dto.AdmissionSettingsResponse{ProvinceCode: provinceCode, AcademicYear: yearCode, Settings: settings}
	if provinces, err := h.provinces.ListActiveProvinces(c.Request().Context()); err == nil {
		for _, province := range provinces {
			if strings.EqualFold(province.Code, provinceCode) {
				response.ProvinceName = province.Name
			}
		}
	}
	return response
}

func hasPermission(c echo.Context, permission string) bool {
	granted, _ := c.Get("permissions").([]string)
	for _, code := range granted {
		if code == permission {
			return true
		}
	}
	return false
}

func settingsInternalError(c echo.Context, err error) error {
	log.Printf("Admission settings request failed: %v", err)
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "Unable to load admission settings"})
}
