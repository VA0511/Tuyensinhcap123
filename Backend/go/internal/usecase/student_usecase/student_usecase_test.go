package student_usecase

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type recordingStudentRepository struct {
	repository.StudentRepository
	accountID     uuid.UUID
	examID        uuid.UUID
	applicationID uuid.UUID
	applicationNo string
	choices       []repository.StudentApplicationChoiceInput
	optionsExam   *uuid.UUID
	calls         map[string]int
}

func (r *recordingStudentRepository) record(call string) {
	if r.calls == nil {
		r.calls = make(map[string]int)
	}
	r.calls[call]++
}

func (r *recordingStudentRepository) GetProfile(_ context.Context, accountID uuid.UUID) (*entity.StudentProfile, error) {
	r.record("profile")
	r.accountID = accountID
	return &entity.StudentProfile{StudentCode: "student-1"}, nil
}

func (r *recordingStudentRepository) ListApplications(_ context.Context, accountID uuid.UUID) ([]entity.StudentApplication, error) {
	r.record("list-applications")
	r.accountID = accountID
	return []entity.StudentApplication{}, nil
}

func (r *recordingStudentRepository) GetApplication(_ context.Context, accountID, applicationID uuid.UUID) (*entity.StudentApplication, error) {
	r.record("get-application")
	r.accountID = accountID
	r.applicationID = applicationID
	return &entity.StudentApplication{ID: applicationID}, nil
}

func (r *recordingStudentRepository) CreateApplication(
	_ context.Context,
	accountID, examID uuid.UUID,
	choices []repository.StudentApplicationChoiceInput,
) (*entity.StudentApplication, error) {
	r.record("create-application")
	r.accountID = accountID
	r.examID = examID
	r.choices = choices
	return &entity.StudentApplication{}, nil
}

func (r *recordingStudentRepository) GetAdmissionOptions(_ context.Context, examID *uuid.UUID) (*entity.StudentAdmissionOptions, error) {
	r.record("admission-options")
	r.optionsExam = examID
	return &entity.StudentAdmissionOptions{Exams: []entity.StudentAdmissionExam{}, Schools: []entity.StudentAdmissionSchool{}}, nil
}

func (r *recordingStudentRepository) ListResults(_ context.Context, accountID uuid.UUID) ([]entity.StudentAdmissionResult, error) {
	r.record("list-results")
	r.accountID = accountID
	return []entity.StudentAdmissionResult{}, nil
}

func (r *recordingStudentRepository) GetResult(_ context.Context, accountID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error) {
	r.record("get-result")
	r.accountID = accountID
	r.applicationNo = applicationNo
	return &entity.StudentAdmissionResult{ApplicationNo: applicationNo}, nil
}

func TestStudentUseCaseReadsAndScopesStudentDataByAuthenticatedAccount(t *testing.T) {
	accountID, applicationID := uuid.New(), uuid.New()
	repo := &recordingStudentRepository{}
	useCase := NewStudentUseCase(repo)

	if _, err := useCase.GetProfile(context.Background(), accountID); err != nil {
		t.Fatalf("GetProfile() error = %v", err)
	}
	if repo.accountID != accountID {
		t.Fatalf("GetProfile account ID = %s, want %s", repo.accountID, accountID)
	}

	if _, err := useCase.ListApplications(context.Background(), accountID); err != nil {
		t.Fatalf("ListApplications() error = %v", err)
	}
	if repo.accountID != accountID {
		t.Fatalf("ListApplications account ID = %s, want %s", repo.accountID, accountID)
	}

	if _, err := useCase.GetApplication(context.Background(), accountID, applicationID); err != nil {
		t.Fatalf("GetApplication() error = %v", err)
	}
	if repo.accountID != accountID || repo.applicationID != applicationID {
		t.Fatalf("GetApplication received account=%s application=%s", repo.accountID, repo.applicationID)
	}

	if repo.calls["profile"] != 1 || repo.calls["list-applications"] != 1 || repo.calls["get-application"] != 1 {
		t.Fatalf("student data repository calls = %#v", repo.calls)
	}
}

func TestCreateApplicationAcceptsOneToThreeDistinctSchoolsAndTrimsProgramCodes(t *testing.T) {
	for _, choiceCount := range []int{1, 2, 3} {
		t.Run(strconv.Itoa(choiceCount)+" choices", func(t *testing.T) {
			accountID, examID := uuid.New(), uuid.New()
			repo := &recordingStudentRepository{}
			useCase := NewStudentUseCase(repo)
			choices := make([]repository.StudentApplicationChoiceInput, choiceCount)
			for i := range choices {
				programCode := " GRADE-10 "
				choices[i] = repository.StudentApplicationChoiceInput{
					SchoolID:    uuid.New(),
					ProgramCode: &programCode,
				}
			}

			_, err := useCase.CreateApplication(context.Background(), accountID, CreateApplicationInput{
				ExamID:  examID,
				Choices: choices,
			})
			if err != nil {
				t.Fatalf("CreateApplication() error = %v", err)
			}
			if repo.calls["create-application"] != 1 || repo.accountID != accountID || repo.examID != examID {
				t.Fatalf("repository received calls=%d account=%s exam=%s", repo.calls["create-application"], repo.accountID, repo.examID)
			}
			if len(repo.choices) != choiceCount {
				t.Fatalf("repository received %d choices, want %d", len(repo.choices), choiceCount)
			}
			for i, choice := range repo.choices {
				if choice.ProgramCode == nil || *choice.ProgramCode != "GRADE-10" {
					t.Fatalf("choice %d program code = %#v, want trimmed code", i+1, choice.ProgramCode)
				}
			}
		})
	}
}

func TestCreateApplicationRejectsInvalidChoicesBeforeRepositoryCall(t *testing.T) {
	programCode := "GRADE-10"
	blankProgramCode := " \t "
	firstSchool, secondSchool := uuid.New(), uuid.New()
	validChoice := func(schoolID uuid.UUID) repository.StudentApplicationChoiceInput {
		return repository.StudentApplicationChoiceInput{SchoolID: schoolID, ProgramCode: &programCode}
	}

	tests := []struct {
		name    string
		examID  uuid.UUID
		choices []repository.StudentApplicationChoiceInput
	}{
		{name: "missing exam", examID: uuid.Nil, choices: []repository.StudentApplicationChoiceInput{validChoice(firstSchool)}},
		{name: "no choices", examID: uuid.New()},
		{name: "too many choices", examID: uuid.New(), choices: []repository.StudentApplicationChoiceInput{validChoice(uuid.New()), validChoice(uuid.New()), validChoice(uuid.New()), validChoice(uuid.New())}},
		{name: "missing school", examID: uuid.New(), choices: []repository.StudentApplicationChoiceInput{{ProgramCode: &programCode}}},
		{name: "duplicate school", examID: uuid.New(), choices: []repository.StudentApplicationChoiceInput{validChoice(firstSchool), validChoice(firstSchool)}},
		{name: "missing program", examID: uuid.New(), choices: []repository.StudentApplicationChoiceInput{{SchoolID: firstSchool}}},
		{name: "blank program", examID: uuid.New(), choices: []repository.StudentApplicationChoiceInput{{SchoolID: secondSchool, ProgramCode: &blankProgramCode}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo := &recordingStudentRepository{}
			useCase := NewStudentUseCase(repo)

			_, err := useCase.CreateApplication(context.Background(), uuid.New(), CreateApplicationInput{
				ExamID: test.examID, Choices: test.choices,
			})
			if !errors.Is(err, ErrInvalidApplication) {
				t.Fatalf("CreateApplication() error = %v, want ErrInvalidApplication", err)
			}
			if repo.calls["create-application"] != 0 {
				t.Fatalf("repository create calls = %d, want 0", repo.calls["create-application"])
			}
		})
	}
}

func TestGetAdmissionOptionsForwardsOptionalExamID(t *testing.T) {
	examID := uuid.New()
	for _, test := range []struct {
		name   string
		examID *uuid.UUID
	}{
		{name: "all open exams"},
		{name: "selected exam", examID: &examID},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &recordingStudentRepository{}
			useCase := NewStudentUseCase(repo)

			options, err := useCase.GetAdmissionOptions(context.Background(), test.examID)
			if err != nil {
				t.Fatalf("GetAdmissionOptions() error = %v", err)
			}
			if options == nil || options.Exams == nil || options.Schools == nil {
				t.Fatalf("GetAdmissionOptions() = %#v, want non-nil option lists", options)
			}
			if repo.calls["admission-options"] != 1 || repo.optionsExam != test.examID {
				t.Fatalf("repository exam ID = %v, want %v", repo.optionsExam, test.examID)
			}
		})
	}
}

func TestResultsAreScopedAndApplicationNumberIsTrimmed(t *testing.T) {
	accountID := uuid.New()
	repo := &recordingStudentRepository{}
	useCase := NewStudentUseCase(repo)

	if _, err := useCase.ListResults(context.Background(), accountID); err != nil {
		t.Fatalf("ListResults() error = %v", err)
	}
	if repo.accountID != accountID {
		t.Fatalf("ListResults account ID = %s, want %s", repo.accountID, accountID)
	}

	if _, err := useCase.GetResult(context.Background(), accountID, "  APP-2026-001  "); err != nil {
		t.Fatalf("GetResult() error = %v", err)
	}
	if repo.accountID != accountID || repo.applicationNo != "APP-2026-001" {
		t.Fatalf("GetResult received account=%s application number=%q", repo.accountID, repo.applicationNo)
	}
	if repo.calls["list-results"] != 1 || repo.calls["get-result"] != 1 {
		t.Fatalf("result repository calls = %#v", repo.calls)
	}
}
