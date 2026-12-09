package province_management_usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type provinceStub struct {
	repository.StudentRepository
	err error
}

func (p provinceStub) GetProvinceAdminAssignment(context.Context, uuid.UUID) error { return p.err }

type repoStub struct {
	repository.ProvinceManagementRepository
	exam      *entity.ExamInput
	school    *entity.SchoolInput
	published bool
}

func (r *repoStub) CreateExam(_ context.Context, _ uuid.UUID, input entity.ExamInput) (uuid.UUID, error) {
	r.exam = &input
	return uuid.New(), nil
}
func (r *repoStub) GetExam(_ context.Context, id uuid.UUID) (*entity.ExamDetail, error) {
	return &entity.ExamDetail{ID: id}, nil
}
func (r *repoStub) CreateSchool(_ context.Context, _ uuid.UUID, input entity.SchoolInput) (uuid.UUID, error) {
	r.school = &input
	return uuid.New(), nil
}
func (r *repoStub) GetSchool(_ context.Context, id uuid.UUID) (*entity.SchoolDetail, error) {
	return &entity.SchoolDetail{ID: id}, nil
}
func (r *repoStub) PublishExamResults(_ context.Context, _, examID uuid.UUID) (*entity.ResultPublication, error) {
	r.published = true
	return &entity.ResultPublication{ExamID: examID}, nil
}

func validExam() ExamRequest {
	return ExamRequest{
		Code: "TS10-2027", Name: "Tuyển sinh lớp 10", AcademicYearID: uuid.New().String(),
		EducationStage: "upper_secondary", ApplicationOpensAt: "2027-05-01T00:00:00+07:00",
		ApplicationClosesAt: "2027-05-15T17:00:00+07:00", ExamDate: "2027-06-05",
	}
}

func TestCreateExamValidatesInput(t *testing.T) {
	repo := &repoStub{}
	useCase := NewProvinceManagementUseCase(provinceStub{}, repo)
	if _, err := useCase.CreateExam(context.Background(), uuid.New(), validExam()); err != nil {
		t.Fatal(err)
	}
	if repo.exam.Status != "draft" || *repo.exam.EducationStage != "upper_secondary" || repo.exam.ExamDate.Day() != 5 {
		t.Fatalf("stored exam = %+v", repo.exam)
	}

	for name, mutate := range map[string]func(*ExamRequest){
		"bad code":       func(r *ExamRequest) { r.Code = "a b" },
		"missing name":   func(r *ExamRequest) { r.Name = " " },
		"missing year":   func(r *ExamRequest) { r.AcademicYearID = "" },
		"unknown stage":  func(r *ExamRequest) { r.EducationStage = "university" },
		"closes before":  func(r *ExamRequest) { r.ApplicationClosesAt = "2027-04-01T00:00:00+07:00" },
		"bad time":       func(r *ExamRequest) { r.ApplicationOpensAt = "01/05/2027" },
		"bad exam date":  func(r *ExamRequest) { r.ExamDate = "2027-13-40" },
		"unknown status": func(r *ExamRequest) { r.Status = "archived" },
	} {
		t.Run(name, func(t *testing.T) {
			request := validExam()
			mutate(&request)
			if _, err := useCase.CreateExam(context.Background(), uuid.New(), request); err == nil {
				t.Fatal("invalid exam accepted")
			} else if _, ok := IsValidationError(err); !ok {
				t.Fatalf("error = %v, want validation error", err)
			}
		})
	}
}

func TestCreateSchoolAcceptsPreschool(t *testing.T) {
	repo := &repoStub{}
	useCase := NewProvinceManagementUseCase(provinceStub{}, repo)
	_, err := useCase.CreateSchool(context.Background(), uuid.New(), SchoolRequest{
		Code: "MN-HOA-SEN", Name: "Trường Mầm non Hoa Sen", Type: "preschool",
		ContactEmail: "mnhoasen@example.com", Phone: "024 3825 1234", IsActive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if repo.school.Type != "preschool" || repo.school.DistrictID != nil || *repo.school.Phone != "024 3825 1234" {
		t.Fatalf("stored school = %+v", repo.school)
	}

	for _, request := range []SchoolRequest{
		{Code: "X1", Name: "x", Type: "university"},
		{Code: "X1", Name: "x", Type: "primary", DistrictID: "not-a-uuid"},
		{Code: "X1", Name: "x", Type: "primary", ContactEmail: "nope"},
	} {
		if _, err := useCase.CreateSchool(context.Background(), uuid.New(), request); err == nil {
			t.Fatalf("invalid school %+v accepted", request)
		}
	}
}

func TestOnlyAssignedProvinceAdminsWrite(t *testing.T) {
	repo := &repoStub{}
	useCase := NewProvinceManagementUseCase(provinceStub{err: repository.ErrProvinceAdminNotFound}, repo)
	if _, err := useCase.PublishResults(context.Background(), uuid.New(), uuid.New()); !errors.Is(err, ErrNotProvinceAdmin) {
		t.Fatalf("error = %v, want ErrNotProvinceAdmin", err)
	}
	if repo.published {
		t.Fatal("results published without an assignment")
	}
}
