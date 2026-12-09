package handlers

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/system_admin_usecase"
)

// SystemAdminHandler serves gateway administration: provinces, database
// nodes, academic years and the province/year -> node mapping.
type SystemAdminHandler struct {
	systemUC system_admin_usecase.SystemAdminUseCase
}

func NewSystemAdminHandler(systemUC system_admin_usecase.SystemAdminUseCase) *SystemAdminHandler {
	return &SystemAdminHandler{systemUC: systemUC}
}

func (h *SystemAdminHandler) Overview(c echo.Context) error {
	data, err := h.systemUC.GetOverview(c.Request().Context())
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *SystemAdminHandler) ListProvinces(c echo.Context) error {
	data, err := h.systemUC.ListProvinces(c.Request().Context())
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *SystemAdminHandler) CreateProvince(c echo.Context) error {
	var req dto.ProvinceRequest
	if err := c.Bind(&req); err != nil {
		return invalidSystemAdminBody(c)
	}
	err := h.systemUC.CreateProvince(c.Request().Context(), system_admin_usecase.ProvinceInput{
		Code: req.Code, Name: req.Name, IsActive: boolOrDefault(req.IsActive, true),
	})
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusCreated, map[string]string{"message": "Province created"})
}

func (h *SystemAdminHandler) UpdateProvince(c echo.Context) error {
	var req dto.ProvinceRequest
	if err := c.Bind(&req); err != nil {
		return invalidSystemAdminBody(c)
	}
	err := h.systemUC.UpdateProvince(c.Request().Context(), c.Param("code"), system_admin_usecase.ProvinceInput{
		Name: req.Name, IsActive: boolOrDefault(req.IsActive, true),
	})
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Province updated"})
}

func (h *SystemAdminHandler) ListNodes(c echo.Context) error {
	data, err := h.systemUC.ListNodes(c.Request().Context())
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *SystemAdminHandler) CreateNode(c echo.Context) error {
	var req dto.DatabaseNodeRequest
	if err := c.Bind(&req); err != nil {
		return invalidSystemAdminBody(c)
	}
	if err := h.systemUC.CreateNode(c.Request().Context(), nodeInput(req)); err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusCreated, map[string]string{"message": "Node created"})
}

func (h *SystemAdminHandler) UpdateNode(c echo.Context) error {
	var req dto.DatabaseNodeRequest
	if err := c.Bind(&req); err != nil {
		return invalidSystemAdminBody(c)
	}
	if err := h.systemUC.UpdateNode(c.Request().Context(), c.Param("code"), nodeInput(req)); err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Node updated"})
}

func (h *SystemAdminHandler) DeleteNode(c echo.Context) error {
	if err := h.systemUC.DeleteNode(c.Request().Context(), c.Param("code")); err != nil {
		return systemAdminError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *SystemAdminHandler) CheckNode(c echo.Context) error {
	data, err := h.systemUC.CheckNode(c.Request().Context(), c.Param("code"))
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *SystemAdminHandler) ListAcademicYears(c echo.Context) error {
	data, err := h.systemUC.ListAcademicYears(c.Request().Context())
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *SystemAdminHandler) CreateAcademicYear(c echo.Context) error {
	var req dto.AcademicYearRequest
	if err := c.Bind(&req); err != nil {
		return invalidSystemAdminBody(c)
	}
	err := h.systemUC.CreateAcademicYear(c.Request().Context(), system_admin_usecase.AcademicYearInput{
		Code: req.Code, DisplayName: req.DisplayName, StartsOn: req.StartsOn, EndsOn: req.EndsOn,
	})
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusCreated, map[string]string{"message": "Academic year created"})
}

func (h *SystemAdminHandler) SetCurrentAcademicYear(c echo.Context) error {
	if err := h.systemUC.SetCurrentAcademicYear(c.Request().Context(), c.Param("code")); err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Current academic year updated"})
}

func (h *SystemAdminHandler) ListRoutes(c echo.Context) error {
	data, err := h.systemUC.ListRoutes(c.Request().Context())
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *SystemAdminHandler) SaveRoute(c echo.Context) error {
	var req dto.RouteRequest
	if err := c.Bind(&req); err != nil {
		return invalidSystemAdminBody(c)
	}
	err := h.systemUC.SaveRoute(c.Request().Context(), system_admin_usecase.RouteInput{
		ProvinceCode: req.ProvinceCode, YearCode: req.YearCode, NodeCode: req.NodeCode,
		IsActive: boolOrDefault(req.IsActive, true),
	})
	if err != nil {
		return systemAdminError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Route saved"})
}

func (h *SystemAdminHandler) DeleteRoute(c echo.Context) error {
	if err := h.systemUC.DeleteRoute(c.Request().Context(), c.Param("province"), c.Param("year")); err != nil {
		return systemAdminError(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}

func nodeInput(req dto.DatabaseNodeRequest) system_admin_usecase.NodeInput {
	return system_admin_usecase.NodeInput{
		Code: req.Code, Name: req.Name, ConnectionEnv: req.ConnectionEnv,
		Status: req.Status, Description: req.Description,
	}
}

func boolOrDefault(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

func invalidSystemAdminBody(c echo.Context) error {
	return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid request body"})
}

func systemAdminError(c echo.Context, err error) error {
	if validationErr, ok := system_admin_usecase.IsValidationError(err); ok {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation_error", Message: validationErr.Message})
	}
	type mapped struct {
		target  error
		status  int
		code    string
		message string
	}
	for _, m := range []mapped{
		{repository.ErrManagedProvinceNotFound, http.StatusNotFound, "province_not_found", "Province not found"},
		{repository.ErrManagedProvinceExists, http.StatusConflict, "province_exists", "Province code already exists"},
		{repository.ErrDatabaseNodeNotFound, http.StatusNotFound, "node_not_found", "Database node not found"},
		{repository.ErrDatabaseNodeExists, http.StatusConflict, "node_exists", "Node code already exists"},
		{repository.ErrDatabaseNodeInUse, http.StatusConflict, "node_in_use", "Node is still used by a province/year route"},
		{repository.ErrAcademicYearNotFound, http.StatusNotFound, "academic_year_not_found", "Academic year not found"},
		{repository.ErrAcademicYearExists, http.StatusConflict, "academic_year_exists", "Academic year already exists"},
		{repository.ErrRouteNotFound, http.StatusNotFound, "route_not_found", "Route not found"},
		{repository.ErrRouteReferenceMissing, http.StatusBadRequest, "route_reference_missing", "Province, academic year or node does not exist"},
	} {
		if errors.Is(err, m.target) {
			return c.JSON(m.status, dto.ErrorResponse{Error: m.code, Message: m.message})
		}
	}
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
		Error: "internal_error", Message: "An error occurred while processing system administration data",
	})
}
