package handlers

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/province_management_usecase"
)

// ProvinceManagementHandler serves the province administrator's write
// operations: exam configuration, school management and result publication.
type ProvinceManagementHandler struct {
	uc province_management_usecase.ProvinceManagementUseCase
}

func NewProvinceManagementHandler(uc province_management_usecase.ProvinceManagementUseCase) *ProvinceManagementHandler {
	return &ProvinceManagementHandler{uc: uc}
}

func (h *ProvinceManagementHandler) ListAcademicYears(c echo.Context) error {
	actorID, ok := provinceActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	data, err := h.uc.ListAcademicYears(c.Request().Context(), actorID)
	if err != nil {
		return provinceManagementError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ProvinceManagementHandler) GetExam(c echo.Context) error {
	actorID, ok := provinceActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	examID, ok := pathID(c, "id")
	if !ok {
		return provinceManagementError(c, repository.ErrExamNotFound)
	}
	data, err := h.uc.GetExam(c.Request().Context(), actorID, examID)
	if err != nil {
		return provinceManagementError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ProvinceManagementHandler) CreateExam(c echo.Context) error {
	actorID, ok := provinceActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	var req dto.ExamRequest
	if err := c.Bind(&req); err != nil {
		return invalidProvinceBody(c)
	}
	data, err := h.uc.CreateExam(c.Request().Context(), actorID, examRequest(req))
	if err != nil {
		return provinceManagementError(c, err)
	}
	return c.JSON(http.StatusCreated, data)
}

func (h *ProvinceManagementHandler) UpdateExam(c echo.Context) error {
	actorID, ok := provinceActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	examID, ok := pathID(c, "id")
	if !ok {
		return provinceManagementError(c, repository.ErrExamNotFound)
	}
	var req dto.ExamRequest
	if err := c.Bind(&req); err != nil {
		return invalidProvinceBody(c)
	}
	data, err := h.uc.UpdateExam(c.Request().Context(), actorID, examID, examRequest(req))
	if err != nil {
		return provinceManagementError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ProvinceManagementHandler) UpdateExamStatus(c echo.Context) error {
	actorID, ok := provinceActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	examID, ok := pathID(c, "id")
	if !ok {
		return provinceManagementError(c, repository.ErrExamNotFound)
	}
	var req dto.ExamStatusRequest
	if err := c.Bind(&req); err != nil {
		return invalidProvinceBody(c)
	}
	if err := h.uc.UpdateExamStatus(c.Request().Context(), actorID, examID, req.Status); err != nil {
		return provinceManagementError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Exam status updated"})
}

func (h *ProvinceManagementHandler) PublishResults(c echo.Context) error {
	actorID, ok := provinceActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	examID, ok := pathID(c, "id")
	if !ok {
		return provinceManagementError(c, repository.ErrExamNotFound)
	}
	data, err := h.uc.PublishResults(c.Request().Context(), actorID, examID)
	if err != nil {
		return provinceManagementError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ProvinceManagementHandler) GetSchool(c echo.Context) error {
	actorID, ok := provinceActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	schoolID, ok := pathID(c, "id")
	if !ok {
		return provinceManagementError(c, repository.ErrManagedSchoolNotFound)
	}
	data, err := h.uc.GetSchool(c.Request().Context(), actorID, schoolID)
	if err != nil {
		return provinceManagementError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func (h *ProvinceManagementHandler) CreateSchool(c echo.Context) error {
	actorID, ok := provinceActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	var req dto.SchoolRequest
	if err := c.Bind(&req); err != nil {
		return invalidProvinceBody(c)
	}
	data, err := h.uc.CreateSchool(c.Request().Context(), actorID, schoolRequest(req))
	if err != nil {
		return provinceManagementError(c, err)
	}
	return c.JSON(http.StatusCreated, data)
}

func (h *ProvinceManagementHandler) UpdateSchool(c echo.Context) error {
	actorID, ok := provinceActor(c)
	if !ok {
		return unauthorizedUserManagement(c)
	}
	schoolID, ok := pathID(c, "id")
	if !ok {
		return provinceManagementError(c, repository.ErrManagedSchoolNotFound)
	}
	var req dto.SchoolRequest
	if err := c.Bind(&req); err != nil {
		return invalidProvinceBody(c)
	}
	data, err := h.uc.UpdateSchool(c.Request().Context(), actorID, schoolID, schoolRequest(req))
	if err != nil {
		return provinceManagementError(c, err)
	}
	return c.JSON(http.StatusOK, data)
}

func provinceActor(c echo.Context) (uuid.UUID, bool) {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	return accountID, ok && accountID != uuid.Nil
}

func pathID(c echo.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	return id, err == nil
}

func examRequest(req dto.ExamRequest) province_management_usecase.ExamRequest {
	return province_management_usecase.ExamRequest{
		Code: req.Code, Name: req.Name, AcademicYearID: req.AcademicYearID,
		EducationStage: req.EducationStage, ApplicationOpensAt: req.ApplicationOpensAt,
		ApplicationClosesAt: req.ApplicationClosesAt, ExamDate: req.ExamDate, Status: req.Status,
	}
}

func schoolRequest(req dto.SchoolRequest) province_management_usecase.SchoolRequest {
	return province_management_usecase.SchoolRequest{
		Code: req.Code, Name: req.Name, Type: req.Type, DistrictID: req.DistrictID,
		Address: req.Address, ContactEmail: req.ContactEmail, Phone: req.Phone,
		IsActive: boolOrDefault(req.IsActive, true),
	}
}

func invalidProvinceBody(c echo.Context) error {
	return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid request body"})
}

func provinceManagementError(c echo.Context, err error) error {
	if validationErr, ok := province_management_usecase.IsValidationError(err); ok {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation_error", Message: validationErr.Message})
	}
	type mapped struct {
		target  error
		status  int
		code    string
		message string
	}
	for _, m := range []mapped{
		{province_management_usecase.ErrNotProvinceAdmin, http.StatusForbidden, "province_assignment_missing", "No active province assignment is linked to this account"},
		{repository.ErrExamNotFound, http.StatusNotFound, "exam_not_found", "Exam not found"},
		{repository.ErrExamCodeExists, http.StatusConflict, "exam_code_exists", "Exam code already exists"},
		{repository.ErrAcademicYearReference, http.StatusBadRequest, "academic_year_missing", "Academic year does not exist"},
		{repository.ErrInvalidExamDates, http.StatusBadRequest, "invalid_exam_dates", "Application closing time must be after opening time"},
		{repository.ErrManagedSchoolNotFound, http.StatusNotFound, "school_not_found", "School not found"},
		{repository.ErrSchoolCodeExists, http.StatusConflict, "school_code_exists", "School code already exists"},
		{repository.ErrDistrictReference, http.StatusBadRequest, "district_missing", "District does not exist"},
		{repository.ErrProvinceDatabaseUnavailable, http.StatusServiceUnavailable, "province_unavailable", "Province database is unavailable"},
	} {
		if errors.Is(err, m.target) {
			return c.JSON(m.status, dto.ErrorResponse{Error: m.code, Message: m.message})
		}
	}
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{
		Error: "internal_error", Message: "An error occurred while saving province data",
	})
}
