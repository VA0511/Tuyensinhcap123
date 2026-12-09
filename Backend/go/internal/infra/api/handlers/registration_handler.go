package handlers

import (
	"errors"
	"log"
	"net/http"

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
		ProvinceCode: req.ProvinceCode, Username: req.Username, Password: req.Password,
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
		case errors.Is(err, registration_usecase.ErrProvinceUnavailable):
			return c.JSON(http.StatusBadRequest, dto.ErrorResponse{Error: "province_unavailable", Message: "Selected province is unavailable"})
		}
		log.Printf("Student registration failed: %v", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "An error occurred during registration"})
	}

	return c.JSON(http.StatusCreated, dto.RegisterStudentResponse{
		AccountID: student.AccountID.String(), Username: student.Username, DisplayName: student.DisplayName,
		ProvinceCode: student.ProvinceCode, StudentCode: student.StudentCode,
	})
}
