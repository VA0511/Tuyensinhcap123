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
	districtID, handled, err := h.districtID(c)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}
	stats, err := h.districtAdminUC.GetDashboardStats(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, stats)
}

func (h *DistrictAdminHandler) ListSchools(c echo.Context) error {
	districtID, handled, err := h.districtID(c)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}
	schools, err := h.districtAdminUC.ListSchools(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, schools)
}

func (h *DistrictAdminHandler) ListExams(c echo.Context) error {
	districtID, handled, err := h.districtID(c)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}
	exams, err := h.districtAdminUC.ListExams(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, exams)
}

func (h *DistrictAdminHandler) ListApplications(c echo.Context) error {
	districtID, handled, err := h.districtID(c)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}
	applications, err := h.districtAdminUC.ListApplications(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, applications)
}

func (h *DistrictAdminHandler) ListAccounts(c echo.Context) error {
	districtID, handled, err := h.districtID(c)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}
	accounts, err := h.districtAdminUC.ListAccounts(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, accounts)
}

func (h *DistrictAdminHandler) ListReports(c echo.Context) error {
	districtID, handled, err := h.districtID(c)
	if err != nil {
		return err
	}
	if handled {
		return nil
	}
	reports, err := h.districtAdminUC.ListReports(c.Request().Context(), districtID)
	if err != nil {
		return districtAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, reports)
}

// ReviewApplications approves or rejects applications to the district's schools.
func (h *DistrictAdminHandler) ReviewApplications(c echo.Context) error {
	districtID, handled, err := h.districtID(c)
	if err != nil || handled {
		return err
	}
	accountID, err := reviewerID(c)
	if err != nil {
		return err
	}
	review, ok, err := bindApplicationReview(c)
	if !ok {
		return err
	}
	updated, err := h.districtAdminUC.ReviewApplications(c.Request().Context(), districtID, accountID, review)
	return replyApplicationReview(c, updated, err)
}

func (h *DistrictAdminHandler) districtID(c echo.Context) (uuid.UUID, bool, error) {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return uuid.Nil, true, c.JSON(http.StatusUnauthorized, dto.ErrorResponse{
			Error: "unauthorized", Message: "Invalid token",
		})
	}
	districtID, err := h.districtAdminUC.GetDistrictIDForAccount(c.Request().Context(), accountID)
	switch {
	case errors.Is(err, repository.ErrDistrictAdminNotFound):
		return uuid.Nil, true, c.JSON(http.StatusForbidden, dto.ErrorResponse{
			Error: "district_assignment_missing", Message: "No active district is assigned to this account",
		})
	case errors.Is(err, repository.ErrAmbiguousDistrictAdmin):
		return uuid.Nil, true, c.JSON(http.StatusConflict, dto.ErrorResponse{
			Error: "multiple_district_assignments", Message: "This account is assigned to multiple districts",
		})
	case err != nil:
		return uuid.Nil, true, districtAdminInternalError(c)
	default:
		return districtID, false, nil
	}
}

func districtAdminInternalError(c echo.Context) error {
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
		Error: "internal_error", Message: "An error occurred while loading district admin data",
	})
}
