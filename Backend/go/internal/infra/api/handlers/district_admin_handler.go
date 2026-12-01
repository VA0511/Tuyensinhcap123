package handlers

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/district_admin_usecase"
)

type DistrictAdminHandler struct {
	districtAdminUC district_admin_usecase.DistrictAdminUseCase
}

func NewDistrictAdminHandler(districtAdminUC district_admin_usecase.DistrictAdminUseCase) *DistrictAdminHandler {
	return &DistrictAdminHandler{districtAdminUC: districtAdminUC}
}

func (h *DistrictAdminHandler) Dashboard(c echo.Context) error {
	districtID, err := h.districtID(c)
	if err != nil {
		return err
	}
	stats, err := h.districtAdminUC.GetDashboardStats(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, stats)
}

func (h *DistrictAdminHandler) ListSchools(c echo.Context) error {
	districtID, err := h.districtID(c)
	if err != nil {
		return err
	}
	schools, err := h.districtAdminUC.ListSchools(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, schools)
}

func (h *DistrictAdminHandler) ListExams(c echo.Context) error {
	districtID, err := h.districtID(c)
	if err != nil {
		return err
	}
	exams, err := h.districtAdminUC.ListExams(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, exams)
}

func (h *DistrictAdminHandler) ListApplications(c echo.Context) error {
	districtID, err := h.districtID(c)
	if err != nil {
		return err
	}
	applications, err := h.districtAdminUC.ListApplications(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, applications)
}

func (h *DistrictAdminHandler) ListAccounts(c echo.Context) error {
	districtID, err := h.districtID(c)
	if err != nil {
		return err
	}
	accounts, err := h.districtAdminUC.ListAccounts(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, accounts)
}

func (h *DistrictAdminHandler) ListReports(c echo.Context) error {
	districtID, err := h.districtID(c)
	if err != nil {
		return err
	}
	reports, err := h.districtAdminUC.ListReports(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, reports)
}

func (h *DistrictAdminHandler) districtID(c echo.Context) (uuid.UUID, error) {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return uuid.Nil, c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "unauthorized", Message: "Invalid token",
		})
	}
	districtID, err := h.districtAdminUC.GetDistrictIDForAccount(c.Request().Context(), accountID)
	switch {
	case errors.Is(err, repository.ErrDistrictAdminNotFound):
		return uuid.Nil, c.JSON(http.StatusForbidden, dto.ErrorResponse{
			Error: "district_assignment_missing", Message: "No active district is assigned to this account",
		})
	case errors.Is(err, repository.ErrAmbiguousDistrictAdmin):
		return uuid.Nil, c.JSON(http.StatusConflict, dto.ErrorResponse{
			Error: "multiple_district_assignments", Message: "This account is assigned to multiple districts",
		})
	case err != nil:
		return uuid.Nil, districtAdminInternalError(c)
	default:
		return districtID, nil
	}
}

func districtAdminInternalError(c echo.Context) error {
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
		Error: "internal_error", Message: "An error occurred while loading district admin data",
	})
}
