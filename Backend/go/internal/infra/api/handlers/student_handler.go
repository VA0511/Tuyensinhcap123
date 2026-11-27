package handlers

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/student_usecase"
)

type StudentHandler struct {
	studentUC student_usecase.StudentUseCase
}

func NewStudentHandler(studentUC student_usecase.StudentUseCase) *StudentHandler {
	return &StudentHandler{studentUC: studentUC}
}

func (h *StudentHandler) GetProfile(c echo.Context) error {
	accountID, ok := studentAccountID(c)
	if !ok {
		return unauthorizedStudent(c)
	}
	profile, err := h.studentUC.GetProfile(c.Request().Context(), accountID)
	if errors.Is(err, repository.ErrStudentNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "student_not_found", Message: "No student profile is linked to this account"})
	}
	if err != nil {
		return studentInternalError(c)
	}
	return c.JSON(http.StatusOK, profile)
}

func (h *StudentHandler) ListApplications(c echo.Context) error {
	accountID, ok := studentAccountID(c)
	if !ok {
		return unauthorizedStudent(c)
	}
	applications, err := h.studentUC.ListApplications(c.Request().Context(), accountID)
	if err != nil {
		return studentInternalError(c)
	}
	return c.JSON(http.StatusOK, applications)
}

func (h *StudentHandler) GetApplication(c echo.Context) error {
	accountID, ok := studentAccountID(c)
	if !ok {
		return unauthorizedStudent(c)
	}
	applicationID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid application ID"})
	}
	application, err := h.studentUC.GetApplication(c.Request().Context(), accountID, applicationID)
	if errors.Is(err, repository.ErrApplicationNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "application_not_found", Message: "Application not found"})
	}
	if err != nil {
		return studentInternalError(c)
	}
	return c.JSON(http.StatusOK, application)
}

type createStudentApplicationRequest struct {
	ExamID  string `json:"exam_id"`
	Choices []struct {
		SchoolID    string  `json:"school_id"`
		ProgramCode *string `json:"program_code,omitempty"`
	} `json:"choices"`
}

func (h *StudentHandler) CreateApplication(c echo.Context) error {
	accountID, ok := studentAccountID(c)
	if !ok {
		return unauthorizedStudent(c)
	}
	var request createStudentApplicationRequest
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

	application, err := h.studentUC.CreateApplication(c.Request().Context(), accountID, student_usecase.CreateApplicationInput{
		ExamID: examID, Choices: choices,
	})
	switch {
	case errors.Is(err, student_usecase.ErrInvalidApplication):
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
		return studentInternalError(c)
	}
	return c.JSON(http.StatusCreated, application)
}

func (h *StudentHandler) GetAdmissionOptions(c echo.Context) error {
	if _, ok := studentAccountID(c); !ok {
		return unauthorizedStudent(c)
	}
	var examID *uuid.UUID
	if value := c.QueryParam("exam_id"); value != "" {
		parsedID, err := uuid.Parse(value)
		if err != nil {
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid exam_id"})
		}
		examID = &parsedID
	}
	options, err := h.studentUC.GetAdmissionOptions(c.Request().Context(), examID)
	if err != nil {
		return studentInternalError(c)
	}
	return c.JSON(http.StatusOK, options)
}

func (h *StudentHandler) ListResults(c echo.Context) error {
	accountID, ok := studentAccountID(c)
	if !ok {
		return unauthorizedStudent(c)
	}
	results, err := h.studentUC.ListResults(c.Request().Context(), accountID)
	if err != nil {
		return studentInternalError(c)
	}
	return c.JSON(http.StatusOK, results)
}

func (h *StudentHandler) GetResult(c echo.Context) error {
	accountID, ok := studentAccountID(c)
	if !ok {
		return unauthorizedStudent(c)
	}
	result, err := h.studentUC.GetResult(c.Request().Context(), accountID, c.Param("applicationNo"))
	if errors.Is(err, repository.ErrResultNotFound) {
		return c.JSON(http.StatusNotFound, dto.ErrorResponse{Error: "result_not_found", Message: "No published result was found for this application"})
	}
	if err != nil {
		return studentInternalError(c)
	}
	return c.JSON(http.StatusOK, result)
}

func studentAccountID(c echo.Context) (uuid.UUID, bool) {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	return accountID, ok && accountID != uuid.Nil
}

func unauthorizedStudent(c echo.Context) error {
	return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
}

func studentInternalError(c echo.Context) error {
	return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "An error occurred while loading student data"})
}
