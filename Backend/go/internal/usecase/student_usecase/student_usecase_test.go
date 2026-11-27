package student_usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type recordingStudentRepository struct {
	repository.StudentRepository
	accountID uuid.UUID
	examID    uuid.UUID
	choices   []repository.StudentApplicationChoiceInput
	calls     int
}

func (r *recordingStudentRepository) CreateApplication(
	_ context.Context,
	accountID, examID uuid.UUID,
	choices []repository.StudentApplicationChoiceInput,
) (*entity.StudentApplication, error) {
	r.calls++
	r.accountID = accountID
	r.examID = examID
	r.choices = choices
	return &entity.StudentApplication{}, nil
}

func TestCreateApplicationUsesAuthenticatedAccountAndValidChoices(t *testing.T) {
	accountID, examID, schoolID := uuid.New(), uuid.New(), uuid.New()
	repo := &recordingStudentRepository{}
	uc := NewStudentUseCase(repo)
	programCode := "GRADE-10"

	_, err := uc.CreateApplication(context.Background(), accountID, CreateApplicationInput{
		ExamID:  examID,
		Choices: []repository.StudentApplicationChoiceInput{{SchoolID: schoolID, ProgramCode: &programCode}},
	})
	if err != nil {
		t.Fatalf("CreateApplication() error = %v", err)
	}
	if repo.calls != 1 || repo.accountID != accountID || repo.examID != examID {
		t.Fatalf("repository received calls=%d account=%s exam=%s", repo.calls, repo.accountID, repo.examID)
	}
	if len(repo.choices) != 1 || repo.choices[0].SchoolID != schoolID {
		t.Fatalf("repository received choices = %#v", repo.choices)
	}
	if repo.choices[0].ProgramCode == nil || *repo.choices[0].ProgramCode != programCode {
		t.Fatalf("repository received program code = %#v", repo.choices[0].ProgramCode)
	}
}

func TestCreateApplicationRejectsDuplicateSchoolChoices(t *testing.T) {
	schoolID := uuid.New()
	programCode := "GRADE-10"
	repo := &recordingStudentRepository{}
	uc := NewStudentUseCase(repo)

	_, err := uc.CreateApplication(context.Background(), uuid.New(), CreateApplicationInput{
		ExamID: uuid.New(),
		Choices: []repository.StudentApplicationChoiceInput{
			{SchoolID: schoolID, ProgramCode: &programCode},
			{SchoolID: schoolID, ProgramCode: &programCode},
		},
	})
	if err != ErrInvalidApplication {
		t.Fatalf("CreateApplication() error = %v, want %v", err, ErrInvalidApplication)
	}
	if repo.calls != 0 {
		t.Fatalf("repository called %d times for invalid input", repo.calls)
	}
}
