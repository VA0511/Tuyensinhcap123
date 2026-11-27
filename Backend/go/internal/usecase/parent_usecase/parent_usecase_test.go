package parent_usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type recordingParentRepository struct {
	repository.StudentRepository
	children       []entity.StudentProfile
	createdFor     uuid.UUID
	submittedBy    uuid.UUID
	createdChoices []repository.StudentApplicationChoiceInput
	createCalls    int
}

func (r *recordingParentRepository) GetChildrenByParent(context.Context, uuid.UUID) ([]entity.StudentProfile, error) {
	return r.children, nil
}

func (r *recordingParentRepository) CreateApplicationForStudent(
	_ context.Context,
	studentID, accountID, _ uuid.UUID,
	choices []repository.StudentApplicationChoiceInput,
) (*entity.StudentApplication, error) {
	r.createCalls++
	r.createdFor = studentID
	r.submittedBy = accountID
	r.createdChoices = choices
	return &entity.StudentApplication{}, nil
}

func TestCreateChildApplicationUsesLinkedStudentAndParentAccount(t *testing.T) {
	parentID, studentID, examID, schoolID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	programCode := " GRADE-10 "
	repo := &recordingParentRepository{
		children: []entity.StudentProfile{{ID: studentID}},
	}
	uc := NewParentUseCase(repo)

	_, err := uc.CreateChildApplication(context.Background(), parentID, studentID, CreateApplicationInput{
		ExamID:  examID,
		Choices: []repository.StudentApplicationChoiceInput{{SchoolID: schoolID, ProgramCode: &programCode}},
	})
	if err != nil {
		t.Fatalf("CreateChildApplication() error = %v", err)
	}
	if repo.createCalls != 1 || repo.createdFor != studentID || repo.submittedBy != parentID {
		t.Fatalf("repository received calls=%d student=%s parent=%s", repo.createCalls, repo.createdFor, repo.submittedBy)
	}
	if len(repo.createdChoices) != 1 || repo.createdChoices[0].ProgramCode == nil || *repo.createdChoices[0].ProgramCode != "GRADE-10" {
		t.Fatalf("repository received choices = %#v", repo.createdChoices)
	}
}

func TestCreateChildApplicationRejectsUnlinkedStudent(t *testing.T) {
	repo := &recordingParentRepository{}
	uc := NewParentUseCase(repo)

	_, err := uc.CreateChildApplication(context.Background(), uuid.New(), uuid.New(), CreateApplicationInput{
		ExamID: uuid.New(),
		Choices: []repository.StudentApplicationChoiceInput{
			{SchoolID: uuid.New(), ProgramCode: stringPointer("GRADE-10")},
		},
	})
	if !errors.Is(err, repository.ErrStudentNotFound) {
		t.Fatalf("CreateChildApplication() error = %v, want %v", err, repository.ErrStudentNotFound)
	}
	if repo.createCalls != 0 {
		t.Fatalf("repository created %d applications for an unlinked student", repo.createCalls)
	}
}

func TestCreateChildApplicationRejectsInvalidChoices(t *testing.T) {
	parentID, studentID := uuid.New(), uuid.New()
	schoolID := uuid.New()
	programCode := "GRADE-10"
	tests := []struct {
		name  string
		input CreateApplicationInput
	}{
		{name: "missing exam", input: CreateApplicationInput{Choices: []repository.StudentApplicationChoiceInput{{SchoolID: schoolID, ProgramCode: &programCode}}}},
		{name: "no choices", input: CreateApplicationInput{ExamID: uuid.New()}},
		{name: "duplicate school", input: CreateApplicationInput{
			ExamID:  uuid.New(),
			Choices: []repository.StudentApplicationChoiceInput{{SchoolID: schoolID, ProgramCode: &programCode}, {SchoolID: schoolID, ProgramCode: &programCode}},
		}},
		{name: "missing program", input: CreateApplicationInput{
			ExamID:  uuid.New(),
			Choices: []repository.StudentApplicationChoiceInput{{SchoolID: schoolID}},
		}},
		{name: "blank program", input: CreateApplicationInput{
			ExamID:  uuid.New(),
			Choices: []repository.StudentApplicationChoiceInput{{SchoolID: schoolID, ProgramCode: stringPointer("  ")}},
		}},
		{name: "too many choices", input: CreateApplicationInput{
			ExamID: uuid.New(),
			Choices: []repository.StudentApplicationChoiceInput{
				{SchoolID: uuid.New(), ProgramCode: &programCode},
				{SchoolID: uuid.New(), ProgramCode: &programCode},
				{SchoolID: uuid.New(), ProgramCode: &programCode},
				{SchoolID: uuid.New(), ProgramCode: &programCode},
			},
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &recordingParentRepository{children: []entity.StudentProfile{{ID: studentID}}}
			uc := NewParentUseCase(repo)

			_, err := uc.CreateChildApplication(context.Background(), parentID, studentID, test.input)
			if !errors.Is(err, ErrInvalidApplication) {
				t.Fatalf("CreateChildApplication() error = %v, want %v", err, ErrInvalidApplication)
			}
			if repo.createCalls != 0 {
				t.Fatalf("repository created %d applications for invalid input", repo.createCalls)
			}
		})
	}
}

func stringPointer(value string) *string {
	return &value
}
