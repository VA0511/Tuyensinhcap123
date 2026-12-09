package handlers

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/school_admin_usecase"
)

// SchoolAdminHandler serves school-scoped endpoints. The school comes from the
// signed-in account's assignment: its school_admin assignment for
// /school-admin, its teacher assignment for /teacher (see NewTeacherHandler).
type SchoolAdminHandler struct {
	schoolAdminUC school_admin_usecase.SchoolAdminUseCase
	schoolOf      func(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error)
}

func NewSchoolAdminHandler(schoolAdminUC school_admin_usecase.SchoolAdminUseCase) *SchoolAdminHandler {
	return &SchoolAdminHandler{schoolAdminUC: schoolAdminUC, schoolOf: schoolAdminUC.GetSchoolIDForAccount}
}

// NewTeacherHandler serves the teacher's endpoints: the same school-scoped
// operations, for the school of the teacher's assignment. RegisterTeacherRoutes
// exposes only the operations a teacher may use.
func NewTeacherHandler(schoolAdminUC school_admin_usecase.SchoolAdminUseCase) *SchoolAdminHandler {
	return &SchoolAdminHandler{schoolAdminUC: schoolAdminUC, schoolOf: schoolAdminUC.GetTeacherSchoolIDForAccount}
}

func (h *SchoolAdminHandler) Dashboard(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	stats, err := h.schoolAdminUC.GetDashboardStats(c.Request().Context(), schoolID)
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, stats)
}

func (h *SchoolAdminHandler) ListApplications(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	page, err := optionalPositiveInt(c.QueryParam("page"))
	if err != nil {
		return invalidSchoolRequest(c, "Invalid page")
	}
	pageSize, err := optionalPositiveInt(c.QueryParam("page_size"))
	if err != nil {
		return invalidSchoolRequest(c, "Invalid page_size")
	}
	if pageSize > 200 {
		return invalidSchoolRequest(c, "page_size cannot exceed 200")
	}
	applications, err := h.schoolAdminUC.ListApplications(c.Request().Context(), schoolID, school_admin_usecase.ApplicationFilters{
		Status: c.QueryParam("status"), Wish: c.QueryParam("wish"), Class: c.QueryParam("class"),
		SearchQuery: c.QueryParam("search"), Page: page, PageSize: pageSize,
	})
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, applications)
}

func (h *SchoolAdminHandler) GetApplication(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	applicationID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return invalidSchoolRequest(c, "Invalid application ID")
	}
	application, err := h.schoolAdminUC.GetApplication(c.Request().Context(), schoolID, applicationID)
	if errors.Is(err, repository.ErrSchoolApplicationNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "application_not_found", Message: "Application not found"})
	}
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, application)
}

type updateSchoolApplicationStatusRequest struct {
	Status     string  `json:"status"`
	ReviewNote *string `json:"review_note"`
}

func (h *SchoolAdminHandler) UpdateApplicationStatus(c echo.Context) error {
	schoolID, accountID, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	applicationID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return invalidSchoolRequest(c, "Invalid application ID")
	}
	var request updateSchoolApplicationStatusRequest
	if err := c.Bind(&request); err != nil {
		return invalidSchoolRequest(c, "Invalid request body")
	}
	application, err := h.schoolAdminUC.UpdateApplicationStatus(c.Request().Context(), schoolID, school_admin_usecase.UpdateApplicationStatusInput{
		ApplicationID: applicationID, AccountID: accountID,
		Status: request.Status, ReviewNote: request.ReviewNote,
	})
	switch {
	case errors.Is(err, school_admin_usecase.ErrInvalidStatus):
		return invalidSchoolRequest(c, "Invalid application status")
	case errors.Is(err, repository.ErrSchoolApplicationNotFound):
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "application_not_found", Message: "Application not found"})
	case err != nil:
		return schoolAdminInternalError(c)
	default:
		return c.JSON(http.StatusOK, application)
	}
}

func (h *SchoolAdminHandler) BulkUpdateApplicationStatus(c echo.Context) error {
	schoolID, accountID, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	review, ok, err := bindApplicationReview(c)
	if !ok {
		return err
	}
	updated, err := h.schoolAdminUC.BulkUpdateApplicationStatus(
		c.Request().Context(), schoolID, accountID, review.ApplicationIDs, review.Status, review.ReviewNote,
	)
	if errors.Is(err, school_admin_usecase.ErrInvalidStatus) {
		return invalidSchoolRequest(c, "Invalid application status")
	}
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, map[string]int{"updated": updated})
}

func (h *SchoolAdminHandler) ListQuotas(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	quotas, err := h.schoolAdminUC.ListQuotas(c.Request().Context(), schoolID)
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, quotas)
}

type updateSchoolQuotaRequest struct {
	AllocatedSeats int `json:"allocated_seats"`
}

func (h *SchoolAdminHandler) UpdateQuota(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	examID, err := uuid.Parse(c.Param("examId"))
	if err != nil {
		return invalidSchoolRequest(c, "Invalid exam ID")
	}
	var request updateSchoolQuotaRequest
	if err := c.Bind(&request); err != nil || request.AllocatedSeats < 0 {
		return invalidSchoolRequest(c, "Allocated seats must be a non-negative integer")
	}
	if err := h.schoolAdminUC.UpdateQuota(c.Request().Context(), schoolID, examID, c.Param("programCode"), request.AllocatedSeats); err != nil {
		if errors.Is(err, repository.ErrSchoolQuotaNotFound) {
			return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "quota_not_found", Message: "Quota not found"})
		}
		if errors.Is(err, repository.ErrQuotaBelowUsedSeats) {
			return c.JSON(http.StatusUnprocessableEntity, dto.ErrorResponse{Error: "quota_below_used", Message: "Allocated seats cannot be lower than seats already used"})
		}
		return schoolAdminInternalError(c)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *SchoolAdminHandler) ListClasses(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	classes, err := h.schoolAdminUC.ListClasses(c.Request().Context(), schoolID)
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, classes)
}

func (h *SchoolAdminHandler) ListClassStudents(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	students, err := h.schoolAdminUC.ListClassStudents(c.Request().Context(), schoolID)
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, students)
}

type assignSchoolStudentRequest struct {
	StudentID string `json:"student_id"`
	ClassID   string `json:"class_id"`
}

func (h *SchoolAdminHandler) AssignStudentToClass(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	var request assignSchoolStudentRequest
	if err := c.Bind(&request); err != nil {
		return invalidSchoolRequest(c, "Invalid request body")
	}
	studentID, err := uuid.Parse(request.StudentID)
	if err != nil {
		return invalidSchoolRequest(c, "Invalid student ID")
	}
	classID, err := uuid.Parse(request.ClassID)
	if err != nil {
		return invalidSchoolRequest(c, "Invalid class ID")
	}
	if err := h.schoolAdminUC.AssignStudentToClass(c.Request().Context(), schoolID, studentID, classID); err != nil {
		if errors.Is(err, repository.ErrStudentNotAdmitted) || errors.Is(err, repository.ErrSchoolClassNotFound) {
			return c.JSON(http.StatusUnprocessableEntity, dto.ErrorResponse{Error: "assignment_invalid", Message: "Student or class is not available for this school"})
		}
		return schoolAdminInternalError(c)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *SchoolAdminHandler) ListEntranceExams(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	exams, err := h.schoolAdminUC.ListEntranceExams(c.Request().Context(), schoolID)
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, exams)
}

func (h *SchoolAdminHandler) ListAnnouncements(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	announcements, err := h.schoolAdminUC.ListAnnouncements(c.Request().Context(), schoolID)
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, announcements)
}

func (h *SchoolAdminHandler) CreateAnnouncement(c echo.Context) error {
	schoolID, accountID, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	var body struct {
		Title       string  `json:"title"`
		Body        string  `json:"body"`
		PublishedAt *string `json:"published_at"`
		ExpiresAt   *string `json:"expires_at"`
	}
	if err := c.Bind(&body); err != nil {
		return invalidSchoolRequest(c, "Invalid request body")
	}
	request := school_admin_usecase.CreateAnnouncementInput{
		Title: body.Title, Body: body.Body,
		PublishedAt: body.PublishedAt, ExpiresAt: body.ExpiresAt,
	}
	request.TargetType = "school"
	announcement, err := h.schoolAdminUC.CreateAnnouncement(c.Request().Context(), schoolID, accountID, request)
	if err != nil {
		if errors.Is(err, school_admin_usecase.ErrInvalidAnnouncement) || errors.Is(err, repository.ErrInvalidAnnouncementDate) {
			return invalidSchoolRequest(c, err.Error())
		}
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusCreated, announcement)
}

func (h *SchoolAdminHandler) UpdateAnnouncement(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	announcementID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return invalidSchoolRequest(c, "Invalid announcement ID")
	}
	var body struct {
		Title       *string `json:"title"`
		Body        *string `json:"body"`
		PublishedAt *string `json:"published_at"`
		ExpiresAt   *string `json:"expires_at"`
	}
	if err := c.Bind(&body); err != nil {
		return invalidSchoolRequest(c, "Invalid request body")
	}
	request := school_admin_usecase.UpdateAnnouncementInput{
		Title: body.Title, Body: body.Body,
		PublishedAt: body.PublishedAt, ExpiresAt: body.ExpiresAt,
	}
	announcement, err := h.schoolAdminUC.UpdateAnnouncement(c.Request().Context(), schoolID, announcementID, request)
	if errors.Is(err, repository.ErrSchoolAnnouncementNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "announcement_not_found", Message: "Announcement not found"})
	}
	if err != nil {
		if errors.Is(err, repository.ErrInvalidAnnouncementDate) || errors.Is(err, school_admin_usecase.ErrInvalidAnnouncement) {
			return invalidSchoolRequest(c, err.Error())
		}
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, announcement)
}

func (h *SchoolAdminHandler) DeleteAnnouncement(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	announcementID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return invalidSchoolRequest(c, "Invalid announcement ID")
	}
	if err := h.schoolAdminUC.DeleteAnnouncement(c.Request().Context(), schoolID, announcementID); err != nil {
		if errors.Is(err, repository.ErrSchoolAnnouncementNotFound) {
			return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "announcement_not_found", Message: "Announcement not found"})
		}
		return schoolAdminInternalError(c)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *SchoolAdminHandler) ListReports(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	reports, err := h.schoolAdminUC.ListReports(c.Request().Context(), schoolID)
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, reports)
}

func (h *SchoolAdminHandler) GetSchoolSettings(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	settings, err := h.schoolAdminUC.GetSchoolSettings(c.Request().Context(), schoolID)
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, settings)
}

func (h *SchoolAdminHandler) UpdateSchoolSettings(c echo.Context) error {
	schoolID, _, err := h.schoolContext(c)
	if err != nil {
		return err
	}
	var request school_admin_usecase.UpdateSchoolSettingsInput
	if err := c.Bind(&request); err != nil || strings.TrimSpace(request.Name) == "" || strings.TrimSpace(request.Code) == "" {
		return invalidSchoolRequest(c, "School name and code are required")
	}
	settings, err := h.schoolAdminUC.UpdateSchoolSettings(c.Request().Context(), schoolID, request)
	if err != nil {
		return schoolAdminInternalError(c)
	}
	return c.JSON(http.StatusOK, settings)
}

func (h *SchoolAdminHandler) schoolContext(c echo.Context) (uuid.UUID, uuid.UUID, error) {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return uuid.Nil, uuid.Nil, c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
	}
	schoolID, err := h.schoolOf(c.Request().Context(), accountID)
	if errors.Is(err, repository.ErrSchoolAdminNotFound) {
		return uuid.Nil, uuid.Nil, c.JSON(http.StatusForbidden, dto.ErrorResponse{Error: "school_assignment_missing", Message: "No active school is assigned to this account"})
	}
	if errors.Is(err, repository.ErrAmbiguousSchoolAdmin) {
		return uuid.Nil, uuid.Nil, c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "multiple_school_assignments", Message: "This account is assigned to multiple schools"})
	}
	if err != nil {
		return uuid.Nil, uuid.Nil, schoolAdminInternalError(c)
	}
	return schoolID, accountID, nil
}

func optionalPositiveInt(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, errors.New("value must be a positive integer")
	}
	return parsed, nil
}

func invalidSchoolRequest(c echo.Context, message string) error {
	return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: message})
}

func schoolAdminInternalError(c echo.Context) error {
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "An error occurred while loading school admin data"})
}
