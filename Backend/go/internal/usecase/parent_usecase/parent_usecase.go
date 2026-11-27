package parent_usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

var ErrInvalidApplication = errors.New("invalid application")

type ParentUseCase interface {
	GetChildren(ctx context.Context, accountID uuid.UUID) ([]entity.StudentProfile, error)
	GetChildProfile(ctx context.Context, accountID, studentID uuid.UUID) (*entity.StudentProfile, error)
	ListChildApplications(ctx context.Context, accountID, studentID uuid.UUID) ([]entity.StudentApplication, error)
	GetChildApplication(ctx context.Context, accountID, studentID, applicationID uuid.UUID) (*entity.StudentApplication, error)
	CreateChildApplication(ctx context.Context, accountID, studentID uuid.UUID, input CreateApplicationInput) (*entity.StudentApplication, error)
	ListChildResults(ctx context.Context, accountID, studentID uuid.UUID) ([]entity.StudentAdmissionResult, error)
	GetChildResult(ctx context.Context, accountID, studentID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error)
	GetAdmissionOptions(ctx context.Context, examID *uuid.UUID) (*entity.StudentAdmissionOptions, error)
}

type CreateApplicationInput struct {
	ExamID  uuid.UUID
	Choices []repository.StudentApplicationChoiceInput
}

type parentUseCase struct {
	studentRepo repository.StudentRepository
}

func NewParentUseCase(studentRepo repository.StudentRepository) ParentUseCase {
	return &parentUseCase{studentRepo: studentRepo}
}

func (u *parentUseCase) GetChildren(ctx context.Context, accountID uuid.UUID) ([]entity.StudentProfile, error) {
	return u.studentRepo.GetChildrenByParent(ctx, accountID)
}

func (u *parentUseCase) GetChildProfile(ctx context.Context, accountID, studentID uuid.UUID) (*entity.StudentProfile, error) {
	// Verify the parent has access to this student
	children, err := u.studentRepo.GetChildrenByParent(ctx, accountID)
	if err != nil {
		return nil, err
	}
	for _, child := range children {
		if child.ID == studentID {
			return &child, nil
		}
	}
	return nil, repository.ErrStudentNotFound
}

func (u *parentUseCase) ListChildApplications(ctx context.Context, accountID, studentID uuid.UUID) ([]entity.StudentApplication, error) {
	// Verify the parent has access to this student
	_, err := u.GetChildProfile(ctx, accountID, studentID)
	if err != nil {
		return nil, err
	}
	return u.studentRepo.ListApplicationsByStudent(ctx, studentID)
}

func (u *parentUseCase) GetChildApplication(ctx context.Context, accountID, studentID, applicationID uuid.UUID) (*entity.StudentApplication, error) {
	// Verify the parent has access to this student
	_, err := u.GetChildProfile(ctx, accountID, studentID)
	if err != nil {
		return nil, err
	}
	return u.studentRepo.GetApplicationByStudent(ctx, studentID, applicationID)
}

func (u *parentUseCase) CreateChildApplication(ctx context.Context, accountID, studentID uuid.UUID, input CreateApplicationInput) (*entity.StudentApplication, error) {
	// Verify the parent has access to this student
	_, err := u.GetChildProfile(ctx, accountID, studentID)
	if err != nil {
		return nil, err
	}
	if input.ExamID == uuid.Nil || len(input.Choices) == 0 || len(input.Choices) > 3 {
		return nil, ErrInvalidApplication
	}
	seen := make(map[uuid.UUID]struct{}, len(input.Choices))
	for i := range input.Choices {
		choice := &input.Choices[i]
		if choice.SchoolID == uuid.Nil || choice.ProgramCode == nil {
			return nil, ErrInvalidApplication
		}
		if _, exists := seen[choice.SchoolID]; exists {
			return nil, ErrInvalidApplication
		}
		seen[choice.SchoolID] = struct{}{}
		programCode := strings.TrimSpace(*choice.ProgramCode)
		if programCode == "" {
			return nil, ErrInvalidApplication
		}
		choice.ProgramCode = &programCode
	}
	return u.studentRepo.CreateApplicationForStudent(ctx, studentID, accountID, input.ExamID, input.Choices)
}

func (u *parentUseCase) ListChildResults(ctx context.Context, accountID, studentID uuid.UUID) ([]entity.StudentAdmissionResult, error) {
	// Verify the parent has access to this student
	_, err := u.GetChildProfile(ctx, accountID, studentID)
	if err != nil {
		return nil, err
	}
	return u.studentRepo.ListResultsByStudent(ctx, studentID)
}

func (u *parentUseCase) GetChildResult(ctx context.Context, accountID, studentID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error) {
	// Verify the parent has access to this student
	_, err := u.GetChildProfile(ctx, accountID, studentID)
	if err != nil {
		return nil, err
	}
	return u.studentRepo.GetResultByStudent(ctx, studentID, applicationNo)
}

func (u *parentUseCase) GetAdmissionOptions(ctx context.Context, examID *uuid.UUID) (*entity.StudentAdmissionOptions, error) {
	return u.studentRepo.GetAdmissionOptions(ctx, examID)
}
