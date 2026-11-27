package handlers

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/parent_usecase"
)

type ParentHandler struct {
	parentUC parent_usecase.ParentUseCase
}

func NewParentHandler(parentUC parent_usecase.ParentUseCase) *ParentHandler {
	return &ParentHandler{parentUC: parentUC}
}

func (h *ParentHandler) GetChildren(c echo.Context) error {
	accountID, ok := parentAccountID(c)
	if !ok {
		return unauthorizedParent(c)
	}
	children, err := h.parentUC.GetChildren(c.Request().Context(), accountID)
	if err != nil {
		return parentInternalError(c)
	}
	return c.JSON(http.StatusOK, children)
}

func (h *ParentHandler) GetChildProfile(c echo.Context) error {
	accountID, ok := parentAccountID(c)
	if !ok {
		return unauthorizedParent(c)
	}
	studentID, err := uuid.Parse(c.Param("studentId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid student ID"})
	}
	profile, err := h.parentUC.GetChildProfile(c.Request().Context(), accountID, studentID)
	if errors.Is(err, repository.ErrStudentNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "student_not_found", Message: "No student profile is linked to this account"})
	}
	if err != nil {
		return parentInternalError(c)
	}
	return c.JSON(http.StatusOK, profile)
}

func (h *ParentHandler) ListChildApplications(c echo.Context) error {
	accountID, ok := parentAccountID(c)
	if !ok {
		return unauthorizedParent(c)
	}
	studentID, err := uuid.Parse(c.Param("studentId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid student ID"})
	}
	applications, err := h.parentUC.ListChildApplications(c.Request().Context(), accountID, studentID)
	if errors.Is(err, repository.ErrStudentNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "student_not_found", Message: "No student profile is linked to this account"})
	}
	if err != nil {
		return parentInternalError(c)
	}
	return c.JSON(http.StatusOK, applications)
}

func (h *ParentHandler) GetChildApplication(c echo.Context) error {
	accountID, ok := parentAccountID(c)
	if !ok {
		return unauthorizedParent(c)
	}
	studentID, err := uuid.Parse(c.Param("studentId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid student ID"})
	}
	applicationID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid application ID"})
	}
	application, err := h.parentUC.GetChildApplication(c.Request().Context(), accountID, studentID, applicationID)
	if errors.Is(err, repository.ErrApplicationNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "application_not_found", Message: "Application not found"})
	}
	if errors.Is(err, repository.ErrStudentNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "student_not_found", Message: "No student profile is linked to this account"})
	}
	if err != nil {
		return parentInternalError(c)
	}
	return c.JSON(http.StatusOK, application)
}

type createChildApplicationRequest struct {
	ExamID  string `json:"exam_id"`
	Choices []struct {
		SchoolID    string  `json:"school_id"`
		ProgramCode *string `json:"program_code,omitempty"`
	} `json:"choices"`
}

func (h *ParentHandler) CreateChildApplication(c echo.Context) error {
	accountID, ok := parentAccountID(c)
	if !ok {
		return unauthorizedParent(c)
	}
	studentID, err := uuid.Parse(c.Param("studentId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid student ID"})
	}
	var request createChildApplicationRequest
	if err := c.Bind(&request); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid request body"})
	}
	examID, err := uuid.Parse(request.ExamID)
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation_error", Message: "A valid exam_id is required"})
	}
	choices := make([]repository.StudentApplicationChoiceInput, 0, len(request.Choices))
	for _, choice := range request.Choices {
		schoolID, err := uuid.Parse(choice.SchoolID)
		if err != nil {
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation_error", Message: "Each choice requires a valid school_id"})
		}
		choices = append(choices, repository.StudentApplicationChoiceInput{
			SchoolID: schoolID, ProgramCode: choice.ProgramCode,
		})
	}

	application, err := h.parentUC.CreateChildApplication(c.Request().Context(), accountID, studentID, parent_usecase.CreateApplicationInput{
		ExamID: examID, Choices: choices,
	})
	switch {
	case errors.Is(err, parent_usecase.ErrInvalidApplication):
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation_error", Message: "Select one to three distinct schools for an available exam"})
	case errors.Is(err, repository.ErrStudentNotFound):
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "student_not_found", Message: "No student profile is linked to this account"})
	case errors.Is(err, repository.ErrExamUnavailable):
		return c.JSON(http.StatusUnprocessableEntity, dto.ErrorResponse{Error: "exam_unavailable", Message: "The selected admission exam is not open"})
	case errors.Is(err, repository.ErrInvalidSchoolChoice):
		return c.JSON(http.StatusUnprocessableEntity, dto.ErrorResponse{Error: "school_unavailable", Message: "One or more selected schools are not available"})
	case errors.Is(err, repository.ErrApplicationExists):
		return c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "application_exists", Message: "An application already exists for this exam"})
	case err != nil:
		return parentInternalError(c)
	}
	return c.JSON(http.StatusCreated, application)
}

func (h *ParentHandler) GetAdmissionOptions(c echo.Context) error {
	_, ok := parentAccountID(c)
	if !ok {
		return unauthorizedParent(c)
	}
	var examID *uuid.UUID
	if value := c.QueryParam("exam_id"); value != "" {
		parsedID, err := uuid.Parse(value)
		if err != nil {
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid exam_id"})
		}
		examID = &parsedID
	}
	options, err := h.parentUC.GetAdmissionOptions(c.Request().Context(), examID)
	if err != nil {
		return parentInternalError(c)
	}
	return c.JSON(http.StatusOK, options)
}

func (h *ParentHandler) ListChildResults(c echo.Context) error {
	accountID, ok := parentAccountID(c)
	if !ok {
		return unauthorizedParent(c)
	}
	studentID, err := uuid.Parse(c.Param("studentId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid student ID"})
	}
	results, err := h.parentUC.ListChildResults(c.Request().Context(), accountID, studentID)
	if errors.Is(err, repository.ErrStudentNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "student_not_found", Message: "No student profile is linked to this account"})
	}
	if err != nil {
		return parentInternalError(c)
	}
	return c.JSON(http.StatusOK, results)
}

func (h *ParentHandler) GetChildResult(c echo.Context) error {
	accountID, ok := parentAccountID(c)
	if !ok {
		return unauthorizedParent(c)
	}
	studentID, err := uuid.Parse(c.Param("studentId"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid student ID"})
	}
	result, err := h.parentUC.GetChildResult(c.Request().Context(), accountID, studentID, c.Param("applicationNo"))
	if errors.Is(err, repository.ErrResultNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "result_not_found", Message: "No published result was found for this application"})
	}
	if errors.Is(err, repository.ErrStudentNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "student_not_found", Message: "No student profile is linked to this account"})
	}
	if err != nil {
		return parentInternalError(c)
	}
	return c.JSON(http.StatusOK, result)
}

func parentAccountID(c echo.Context) (uuid.UUID, bool) {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	return accountID, ok && accountID != uuid.Nil
}

func unauthorizedParent(c echo.Context) error {
	return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
}

func parentInternalError(c echo.Context) error {
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "An error occurred while loading parent data"})
}
