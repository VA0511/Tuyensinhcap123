package student_usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

var ErrInvalidApplication = errors.New("invalid application")

type CreateApplicationInput struct {
	ExamID  uuid.UUID
	Choices []repository.StudentApplicationChoiceInput
}

type StudentUseCase interface {
	GetProfile(ctx context.Context, accountID uuid.UUID) (*entity.StudentProfile, error)
	ListApplications(ctx context.Context, accountID uuid.UUID) ([]entity.StudentApplication, error)
	GetApplication(ctx context.Context, accountID, applicationID uuid.UUID) (*entity.StudentApplication, error)
	CreateApplication(ctx context.Context, accountID uuid.UUID, input CreateApplicationInput) (*entity.StudentApplication, error)
	GetAdmissionOptions(ctx context.Context, examID *uuid.UUID) (*entity.StudentAdmissionOptions, error)
	ListResults(ctx context.Context, accountID uuid.UUID) ([]entity.StudentAdmissionResult, error)
	GetResult(ctx context.Context, accountID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error)
}

// AdmissionSettingsReader reads the admission settings of the session's province.
type AdmissionSettingsReader interface {
	GetAdmissionSettings(ctx context.Context) (*entity.AdmissionSettings, error)
}

type studentUseCase struct {
	studentRepo repository.StudentRepository
	settings    AdmissionSettingsReader
}

// Option configures optional collaborators of the student use case.
type Option func(*studentUseCase)

// WithAdmissionSettings applies the province's admission settings (number of
// choices, contact details). Without it the defaults apply.
func WithAdmissionSettings(settings AdmissionSettingsReader) Option {
	return func(u *studentUseCase) { u.settings = settings }
}

func NewStudentUseCase(studentRepo repository.StudentRepository, options ...Option) StudentUseCase {
	u := &studentUseCase{studentRepo: studentRepo}
	for _, option := range options {
		option(u)
	}
	return u
}

// admissionSettings returns the province's settings, or the defaults.
func (u *studentUseCase) admissionSettings(ctx context.Context) (*entity.AdmissionSettings, error) {
	if u.settings == nil {
		return &entity.AdmissionSettings{MaxApplicationChoices: entity.DefaultMaxApplicationChoices}, nil
	}
	return u.settings.GetAdmissionSettings(ctx)
}

func (u *studentUseCase) GetProfile(ctx context.Context, accountID uuid.UUID) (*entity.StudentProfile, error) {
	return u.studentRepo.GetProfile(ctx, accountID)
}

func (u *studentUseCase) ListApplications(ctx context.Context, accountID uuid.UUID) ([]entity.StudentApplication, error) {
	return u.studentRepo.ListApplications(ctx, accountID)
}

func (u *studentUseCase) GetApplication(ctx context.Context, accountID, applicationID uuid.UUID) (*entity.StudentApplication, error) {
	return u.studentRepo.GetApplication(ctx, accountID, applicationID)
}

func (u *studentUseCase) CreateApplication(
	ctx context.Context,
	accountID uuid.UUID,
	input CreateApplicationInput,
) (*entity.StudentApplication, error) {
	settings, err := u.admissionSettings(ctx)
	if err != nil {
		return nil, err
	}
	if input.ExamID == uuid.Nil || len(input.Choices) == 0 || len(input.Choices) > settings.MaxApplicationChoices {
		return nil, ErrInvalidApplication
	}
	seen := make(map[uuid.UUID]struct{}, len(input.Choices))
	for i := range input.Choices {
		if input.Choices[i].SchoolID == uuid.Nil {
			return nil, ErrInvalidApplication
		}
		if _, exists := seen[input.Choices[i].SchoolID]; exists {
			return nil, ErrInvalidApplication
		}
		seen[input.Choices[i].SchoolID] = struct{}{}
		if input.Choices[i].ProgramCode == nil {
			return nil, ErrInvalidApplication
		}
		programCode := strings.TrimSpace(*input.Choices[i].ProgramCode)
		if programCode == "" {
			return nil, ErrInvalidApplication
		}
		input.Choices[i].ProgramCode = &programCode
	}
	return u.studentRepo.CreateApplication(ctx, accountID, input.ExamID, input.Choices)
}

func (u *studentUseCase) GetAdmissionOptions(ctx context.Context, examID *uuid.UUID) (*entity.StudentAdmissionOptions, error) {
	options, err := u.studentRepo.GetAdmissionOptions(ctx, examID)
	if err != nil {
		return nil, err
	}
	settings, err := u.admissionSettings(ctx)
	if err != nil {
		return nil, err
	}
	options.MaxChoices = settings.MaxApplicationChoices
	if settings.SupportEmail != "" || settings.Hotline != "" || settings.Notice != "" {
		options.Contact = &entity.AdmissionContact{
			SupportEmail: settings.SupportEmail, Hotline: settings.Hotline, Notice: settings.Notice,
		}
	}
	return options, nil
}

func (u *studentUseCase) ListResults(ctx context.Context, accountID uuid.UUID) ([]entity.StudentAdmissionResult, error) {
	return u.studentRepo.ListResults(ctx, accountID)
}

func (u *studentUseCase) GetResult(ctx context.Context, accountID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error) {
	return u.studentRepo.GetResult(ctx, accountID, strings.TrimSpace(applicationNo))
}
