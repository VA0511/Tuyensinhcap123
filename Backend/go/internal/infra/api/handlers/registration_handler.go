package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/usecase/registration_usecase"
)

// RegistrationHandler serves public self-registration of student accounts.
type RegistrationHandler struct {
	registrationUC registration_usecase.RegistrationUseCase
}

func NewRegistrationHandler(registrationUC registration_usecase.RegistrationUseCase) *RegistrationHandler {
	return &RegistrationHandler{registrationUC: registrationUC}
}

func (h *RegistrationHandler) RegisterStudent(c echo.Context) error {
	var req dto.RegisterStudentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid request body"})
	}

	student, err := h.registrationUC.RegisterStudent(c.Request().Context(), registration_usecase.RegisterStudentInput{
		Username: req.Username, Password: req.Password,
		LastName: req.LastName, FirstName: req.FirstName, DateOfBirth: req.DateOfBirth,
		Gender: req.Gender, Email: req.Email, Phone: req.Phone, IPAddress: c.RealIP(),
		Guardian: registration_usecase.GuardianInput{
			FullName: req.Guardian.FullName, Relationship: req.Guardian.Relationship,
			Phone: req.Guardian.Phone, Email: req.Guardian.Email,
			Occupation: req.Guardian.Occupation, Address: req.Guardian.Address,
		},
	})
	if err != nil {
		var validationErr *registration_usecase.ValidationError
		switch {
		case errors.As(err, &validationErr):
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation_error", Message: validationErr.Message})
		case errors.Is(err, registration_usecase.ErrUsernameTaken):
			return c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "username_taken", Message: "Username is already used"})
		case errors.Is(err, registration_usecase.ErrEmailTaken):
			return c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "email_taken", Message: "Email is already used"})
		}
		log.Printf("Student registration failed: %v", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "An error occurred during registration"})
	}

	return c.JSON(http.StatusCreated, dto.RegisterStudentResponse{
		AccountID: student.AccountID.String(), Username: student.Username, DisplayName: student.DisplayName,
	})
}

// GetStudentDetails returns the signed-in student's personal details.
func (h *RegistrationHandler) GetStudentDetails(c echo.Context) error {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
	}
	details, err := h.registrationUC.GetStudentDetails(c.Request().Context(), accountID)
	if err != nil {
		log.Printf("Unable to load student details: %v", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "Unable to load personal details"})
	}
	return c.JSON(http.StatusOK, toStudentDetailsResponse(*details, nil))
}

// UpdateStudentDetails saves the signed-in student's edited personal details
// and updates the student records of the provinces the student applied in.
func (h *RegistrationHandler) UpdateStudentDetails(c echo.Context) error {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
	}
	var req dto.StudentDetailsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "invalid_request", Message: "Invalid request body"})
	}
	updated, err := h.registrationUC.UpdateStudentDetails(c.Request().Context(), accountID, registration_usecase.StudentDetailsInput{
		LastName: req.LastName, FirstName: req.FirstName, DateOfBirth: req.DateOfBirth,
		Gender: req.Gender, Email: req.Email, Phone: req.Phone,
		Guardian: registration_usecase.GuardianInput{
			FullName: req.Guardian.FullName, Relationship: req.Guardian.Relationship,
			Phone: req.Guardian.Phone, Email: req.Guardian.Email,
			Occupation: req.Guardian.Occupation, Address: req.Guardian.Address,
		},
	})
	if err != nil {
		var validationErr *registration_usecase.ValidationError
		switch {
		case errors.As(err, &validationErr):
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "validation_error", Message: validationErr.Message})
		case errors.Is(err, registration_usecase.ErrEmailTaken):
			return c.JSON(http.StatusConflict, dto.ErrorResponse{Error: "email_taken", Message: "Email is already used"})
		}
		log.Printf("Unable to update student details: %v", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "Unable to save personal details"})
	}
	return c.JSON(http.StatusOK, toStudentDetailsResponse(updated.Details, updated.UnsyncedProvinces))
}

func toStudentDetailsResponse(details registration_usecase.StudentDetails, unsynced []string) dto.StudentDetailsResponse {
	response := dto.StudentDetailsResponse{
		LastName: details.LastName, FirstName: details.FirstName,
		Complete: details.Complete, UnsyncedProvinces: unsynced,
	}
	if details.DateOfBirth != nil {
		response.DateOfBirth = details.DateOfBirth.Format("2006-01-02")
	}
	if details.Gender != nil {
		response.Gender = *details.Gender
	}
	if details.Email != nil {
		response.Email = *details.Email
	}
	if details.Phone != nil {
		response.Phone = *details.Phone
	}
	if guardian := details.Guardian; guardian != nil {
		response.Guardian = &dto.RegisterGuardianRequest{
			FullName: guardian.FullName, Relationship: guardian.Relationship,
			Phone: valueOf(guardian.Phone), Email: valueOf(guardian.Email),
			Occupation: valueOf(guardian.Occupation), Address: valueOf(guardian.Address),
		}
	}
	return response
}

func valueOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// ListStudentProvinces lists the provinces the signed-in student may apply in,
// marking those whose node already holds the student's record and the one the
// session currently uses.
func (h *RegistrationHandler) ListStudentProvinces(c echo.Context) error {
	accountID, ok := c.Get("account_id").(uuid.UUID)
	if !ok || accountID == uuid.Nil {
		return c.JSON(http.StatusUnauthorized, dto.ErrorResponse{Error: "unauthorized", Message: "Invalid token"})
	}
	options, err := h.registrationUC.ListStudentProvinces(c.Request().Context(), accountID)
	if err != nil {
		log.Printf("Unable to list student provinces: %v", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "Unable to load provinces"})
	}
	current, _ := c.Get("province_code").(string)
	response := make([]dto.StudentProvinceResponse, len(options))
	for i, option := range options {
		response[i] = dto.StudentProvinceResponse{
			Code: option.Code, Name: option.Name, Enrolled: option.Enrolled,
			StudentCode: option.StudentCode, Current: current != "" && strings.EqualFold(option.Code, current),
		}
	}
	return c.JSON(http.StatusOK, response)
}
