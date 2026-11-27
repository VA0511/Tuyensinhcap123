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

type studentUseCase struct {
	studentRepo repository.StudentRepository
}

func NewStudentUseCase(studentRepo repository.StudentRepository) StudentUseCase {
	return &studentUseCase{studentRepo: studentRepo}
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
	if input.ExamID == uuid.Nil || len(input.Choices) == 0 || len(input.Choices) > 3 {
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
	return u.studentRepo.GetAdmissionOptions(ctx, examID)
}

func (u *studentUseCase) ListResults(ctx context.Context, accountID uuid.UUID) ([]entity.StudentAdmissionResult, error) {
	return u.studentRepo.ListResults(ctx, accountID)
}

func (u *studentUseCase) GetResult(ctx context.Context, accountID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error) {
	return u.studentRepo.GetResult(ctx, accountID, strings.TrimSpace(applicationNo))
}
