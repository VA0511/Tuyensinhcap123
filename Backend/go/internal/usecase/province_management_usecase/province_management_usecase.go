// Package province_management_usecase lets a province administrator configure
// entrance exams, manage schools and publish admission results in the
// province database selected at sign-in.
package province_management_usecase

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/actor"
)

// ErrNotProvinceAdmin means the caller has no active province assignment.
var ErrNotProvinceAdmin = errors.New("account has no active province admin assignment")

// ValidationError reports invalid input; its message is safe to return to clients.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(message string) error { return &ValidationError{Message: message} }

// IsValidationError reports whether err is a ValidationError.
func IsValidationError(err error) (*ValidationError, bool) {
	var validationErr *ValidationError
	ok := errors.As(err, &validationErr)
	return validationErr, ok
}

var (
	codePattern  = regexp.MustCompile(`^[A-Za-z0-9_.-]{2,50}$`)
	emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	phonePattern = regexp.MustCompile(`^[0-9+ .()-]{8,20}$`)

	examStatuses = map[string]bool{
		"draft": true, "published": true, "open": true, "closed": true, "completed": true, "cancelled": true,
	}
	educationStages = map[string]bool{
		entity.StagePreschool: true, entity.StagePrimary: true,
		entity.StageLowerSecondary: true, entity.StageUpperSecondary: true,
	}
	schoolTypes = map[string]bool{
		"preschool": true, "primary": true, "secondary": true, "lower_secondary": true,
		"upper_secondary": true, "combined": true, "other": true,
	}
)

// ExamRequest is the raw exam form; times are RFC 3339 and the exam date is YYYY-MM-DD.
type ExamRequest struct {
	Code                string
	Name                string
	AcademicYearID      string
	EducationStage      string
	ApplicationOpensAt  string
	ApplicationClosesAt string
	ExamDate            string
	Status              string
}

// SchoolRequest is the raw school form.
type SchoolRequest struct {
	Code         string
	Name         string
	Type         string
	DistrictID   string
	Address      string
	ContactEmail string
	Phone        string
	IsActive     bool
}

type ProvinceManagementUseCase interface {
	ListAcademicYears(ctx context.Context, actorID uuid.UUID) ([]entity.ProvinceAcademicYear, error)
	GetExam(ctx context.Context, actorID, examID uuid.UUID) (*entity.ExamDetail, error)
	CreateExam(ctx context.Context, actorID uuid.UUID, request ExamRequest) (*entity.ExamDetail, error)
	UpdateExam(ctx context.Context, actorID, examID uuid.UUID, request ExamRequest) (*entity.ExamDetail, error)
	UpdateExamStatus(ctx context.Context, actorID, examID uuid.UUID, status string) error
	PublishResults(ctx context.Context, actorID, examID uuid.UUID) (*entity.ResultPublication, error)
	GetSchool(ctx context.Context, actorID, schoolID uuid.UUID) (*entity.SchoolDetail, error)
	CreateSchool(ctx context.Context, actorID uuid.UUID, request SchoolRequest) (*entity.SchoolDetail, error)
	UpdateSchool(ctx context.Context, actorID, schoolID uuid.UUID, request SchoolRequest) (*entity.SchoolDetail, error)
}

type provinceManagementUseCase struct {
	province repository.StudentRepository
	repo     repository.ProvinceManagementRepository
}

// NewProvinceManagementUseCase reuses the existing province repository for
// the administrator's assignment check.
func NewProvinceManagementUseCase(province repository.StudentRepository, repo repository.ProvinceManagementRepository) ProvinceManagementUseCase {
	return &provinceManagementUseCase{province: province, repo: repo}
}

// authorize lets in the province administrator of the session's province, or
// a global system administrator working in that province.
func (u *provinceManagementUseCase) authorize(ctx context.Context, actorID uuid.UUID) error {
	if actor.IsSystemAdmin(ctx) {
		return nil
	}
	err := u.province.GetProvinceAdminAssignment(ctx, actorID)
	if errors.Is(err, repository.ErrProvinceAdminNotFound) || errors.Is(err, repository.ErrAmbiguousProvinceAdmin) {
		return ErrNotProvinceAdmin
	}
	return err
}

func (u *provinceManagementUseCase) ListAcademicYears(ctx context.Context, actorID uuid.UUID) ([]entity.ProvinceAcademicYear, error) {
	if err := u.authorize(ctx, actorID); err != nil {
		return nil, err
	}
	return u.repo.ListAcademicYears(ctx)
}

func (u *provinceManagementUseCase) GetExam(ctx context.Context, actorID, examID uuid.UUID) (*entity.ExamDetail, error) {
	if err := u.authorize(ctx, actorID); err != nil {
		return nil, err
	}
	return u.repo.GetExam(ctx, examID)
}

func (u *provinceManagementUseCase) CreateExam(ctx context.Context, actorID uuid.UUID, request ExamRequest) (*entity.ExamDetail, error) {
	if err := u.authorize(ctx, actorID); err != nil {
		return nil, err
	}
	input, err := parseExam(request)
	if err != nil {
		return nil, err
	}
	examID, err := u.repo.CreateExam(ctx, actorID, input)
	if err != nil {
		return nil, err
	}
	return u.repo.GetExam(ctx, examID)
}

func (u *provinceManagementUseCase) UpdateExam(ctx context.Context, actorID, examID uuid.UUID, request ExamRequest) (*entity.ExamDetail, error) {
	if err := u.authorize(ctx, actorID); err != nil {
		return nil, err
	}
	input, err := parseExam(request)
	if err != nil {
		return nil, err
	}
	if err := u.repo.UpdateExam(ctx, actorID, examID, input); err != nil {
		return nil, err
	}
	return u.repo.GetExam(ctx, examID)
}

func (u *provinceManagementUseCase) UpdateExamStatus(ctx context.Context, actorID, examID uuid.UUID, status string) error {
	if err := u.authorize(ctx, actorID); err != nil {
		return err
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if !examStatuses[status] {
		return invalid("Exam status is invalid")
	}
	return u.repo.UpdateExamStatus(ctx, actorID, examID, status)
}

func (u *provinceManagementUseCase) PublishResults(ctx context.Context, actorID, examID uuid.UUID) (*entity.ResultPublication, error) {
	if err := u.authorize(ctx, actorID); err != nil {
		return nil, err
	}
	return u.repo.PublishExamResults(ctx, actorID, examID)
}

func (u *provinceManagementUseCase) GetSchool(ctx context.Context, actorID, schoolID uuid.UUID) (*entity.SchoolDetail, error) {
	if err := u.authorize(ctx, actorID); err != nil {
		return nil, err
	}
	return u.repo.GetSchool(ctx, schoolID)
}

func (u *provinceManagementUseCase) CreateSchool(ctx context.Context, actorID uuid.UUID, request SchoolRequest) (*entity.SchoolDetail, error) {
	if err := u.authorize(ctx, actorID); err != nil {
		return nil, err
	}
	input, err := parseSchool(request)
	if err != nil {
		return nil, err
	}
	schoolID, err := u.repo.CreateSchool(ctx, actorID, input)
	if err != nil {
		return nil, err
	}
	return u.repo.GetSchool(ctx, schoolID)
}

func (u *provinceManagementUseCase) UpdateSchool(ctx context.Context, actorID, schoolID uuid.UUID, request SchoolRequest) (*entity.SchoolDetail, error) {
	if err := u.authorize(ctx, actorID); err != nil {
		return nil, err
	}
	input, err := parseSchool(request)
	if err != nil {
		return nil, err
	}
	if err := u.repo.UpdateSchool(ctx, actorID, schoolID, input); err != nil {
		return nil, err
	}
	return u.repo.GetSchool(ctx, schoolID)
}

func parseExam(request ExamRequest) (entity.ExamInput, error) {
	input := entity.ExamInput{Code: strings.TrimSpace(request.Code)}
	if !codePattern.MatchString(input.Code) {
		return input, invalid("Exam code must be 2-50 letters, digits, '.', '_' or '-'")
	}
	name, err := requiredText(request.Name, 250, "Exam name")
	if err != nil {
		return input, err
	}
	input.Name = name
	yearID, err := uuid.Parse(strings.TrimSpace(request.AcademicYearID))
	if err != nil {
		return input, invalid("Academic year is required")
	}
	input.AcademicYearID = yearID

	if stage := strings.TrimSpace(request.EducationStage); stage != "" {
		if !educationStages[stage] {
			return input, invalid("Education stage is invalid")
		}
		input.EducationStage = &stage
	}
	if input.ApplicationOpensAt, err = optionalTime(request.ApplicationOpensAt, "Application opening time"); err != nil {
		return input, err
	}
	if input.ApplicationClosesAt, err = optionalTime(request.ApplicationClosesAt, "Application closing time"); err != nil {
		return input, err
	}
	if input.ApplicationOpensAt != nil && input.ApplicationClosesAt != nil &&
		!input.ApplicationClosesAt.After(*input.ApplicationOpensAt) {
		return input, invalid("Application closing time must be after opening time")
	}
	if date := strings.TrimSpace(request.ExamDate); date != "" {
		parsed, err := time.Parse(time.DateOnly, date)
		if err != nil {
			return input, invalid("Exam date must be a valid date (YYYY-MM-DD)")
		}
		input.ExamDate = &parsed
	}

	input.Status = strings.ToLower(strings.TrimSpace(request.Status))
	if input.Status == "" {
		input.Status = "draft"
	}
	if !examStatuses[input.Status] {
		return input, invalid("Exam status is invalid")
	}
	return input, nil
}

func parseSchool(request SchoolRequest) (entity.SchoolInput, error) {
	input := entity.SchoolInput{Code: strings.TrimSpace(request.Code), IsActive: request.IsActive}
	if !codePattern.MatchString(input.Code) {
		return input, invalid("School code must be 2-50 letters, digits, '.', '_' or '-'")
	}
	name, err := requiredText(request.Name, 250, "School name")
	if err != nil {
		return input, err
	}
	input.Name = name
	input.Type = strings.TrimSpace(request.Type)
	if !schoolTypes[input.Type] {
		return input, invalid("School type is invalid")
	}
	if districtID := strings.TrimSpace(request.DistrictID); districtID != "" {
		parsed, err := uuid.Parse(districtID)
		if err != nil {
			return input, invalid("District is invalid")
		}
		input.DistrictID = &parsed
	}
	if address := strings.TrimSpace(request.Address); address != "" {
		if utf8.RuneCountInString(address) > 500 {
			return input, invalid("Address is too long")
		}
		input.Address = &address
	}
	if email := strings.TrimSpace(request.ContactEmail); email != "" {
		if len(email) > 255 || !emailPattern.MatchString(email) {
			return input, invalid("Contact email is invalid")
		}
		input.ContactEmail = &email
	}
	if phone := strings.TrimSpace(request.Phone); phone != "" {
		if !phonePattern.MatchString(phone) {
			return input, invalid("Phone number is invalid")
		}
		input.Phone = &phone
	}
	return input, nil
}

func optionalTime(value, field string) (*time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, invalid(field + " is invalid")
	}
	return &parsed, nil
}

func requiredText(value string, maxLength int, field string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", invalid(field + " is required")
	}
	if utf8.RuneCountInString(value) > maxLength {
		return "", invalid(field + " is too long")
	}
	return value, nil
}
