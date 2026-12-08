package district_admin_usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type districtRepositoryStub struct {
	repository.StudentRepository
	districtID    uuid.UUID
	assignments   []entity.DistrictAccountAssignment
	assignmentErr error
	calls         map[string]int
}

func (r *districtRepositoryStub) record(name string) {
	if r.calls == nil {
		r.calls = make(map[string]int)
	}
	r.calls[name]++
}

func (r *districtRepositoryStub) GetDistrictIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	r.record("assignment")
	return r.districtID, r.assignmentErr
}

func (r *districtRepositoryStub) GetDistrictDashboardStats(context.Context, uuid.UUID) (*entity.DistrictDashboardStats, error) {
	r.record("dashboard")
	return &entity.DistrictDashboardStats{TotalSchools: 1}, nil
}

func (r *districtRepositoryStub) ListDistrictSchools(context.Context, uuid.UUID) ([]entity.DistrictSchool, error) {
	r.record("schools")
	return []entity.DistrictSchool{}, nil
}

func (r *districtRepositoryStub) ListDistrictExams(context.Context, uuid.UUID) ([]entity.DistrictExam, error) {
	r.record("exams")
	return []entity.DistrictExam{}, nil
}

func (r *districtRepositoryStub) ListDistrictApplications(context.Context, uuid.UUID) ([]entity.DistrictApplication, error) {
	r.record("applications")
	return []entity.DistrictApplication{}, nil
}

func (r *districtRepositoryStub) ListDistrictAccountAssignments(context.Context, uuid.UUID) ([]entity.DistrictAccountAssignment, error) {
	r.record("account-assignments")
	return r.assignments, r.assignmentErr
}

func (r *districtRepositoryStub) ListDistrictReports(context.Context, uuid.UUID) ([]entity.DistrictReport, error) {
	r.record("reports")
	return []entity.DistrictReport{}, nil
}

type accountRepositoryStub struct {
	repository.AccountRepository
	ids   []uuid.UUID
	items []entity.Account
	err   error
	calls int
}

func (r *accountRepositoryStub) GetByIDs(_ context.Context, ids []uuid.UUID) ([]entity.Account, error) {
	r.calls++
	r.ids = append([]uuid.UUID(nil), ids...)
	return r.items, r.err
}

func TestDistrictAdminUseCaseScopesReadOperationsToAssignedDistrict(t *testing.T) {
	districtID, accountID := uuid.New(), uuid.New()
	repo := &districtRepositoryStub{districtID: districtID}
	useCase := NewDistrictAdminUseCase(repo, &accountRepositoryStub{})

	gotDistrictID, err := useCase.GetDistrictIDForAccount(context.Background(), accountID)
	if err != nil || gotDistrictID != districtID {
		t.Fatalf("GetDistrictIDForAccount() = %s, %v; want %s, nil", gotDistrictID, err, districtID)
	}
	if _, err := useCase.GetDashboardStats(context.Background(), districtID); err != nil {
		t.Fatalf("GetDashboardStats() error = %v", err)
	}
	if _, err := useCase.ListSchools(context.Background(), districtID); err != nil {
		t.Fatalf("ListSchools() error = %v", err)
	}
	if _, err := useCase.ListExams(context.Background(), districtID); err != nil {
		t.Fatalf("ListExams() error = %v", err)
	}
	if _, err := useCase.ListApplications(context.Background(), districtID); err != nil {
		t.Fatalf("ListApplications() error = %v", err)
	}
	if _, err := useCase.ListReports(context.Background(), districtID); err != nil {
		t.Fatalf("ListReports() error = %v", err)
	}

	for _, name := range []string{"assignment", "dashboard", "schools", "exams", "applications", "reports"} {
		if repo.calls[name] != 1 {
			t.Errorf("%s repository calls = %d, want 1", name, repo.calls[name])
		}
	}
}

func TestListAccountsDeduplicatesLookupsAndCombinesAssignmentStatus(t *testing.T) {
	activeID, lockedID := uuid.New(), uuid.New()
	email := "admin@example.invalid"
	districtRepo := &districtRepositoryStub{assignments: []entity.DistrictAccountAssignment{
		{AccountID: activeID, RoleCode: entity.RoleDistrictAdmin, IsActive: true},
		{AccountID: activeID, RoleCode: entity.RoleSchoolAdmin, IsActive: true},
		{AccountID: lockedID, RoleCode: entity.RoleSchoolAdmin, IsActive: false},
	}}
	accountsRepo := &accountRepositoryStub{items: []entity.Account{
		{ID: activeID, Username: "district-admin", DisplayName: "District Admin", Email: &email, Status: entity.AccountStatusActive},
		{ID: lockedID, Username: "school-admin", DisplayName: "School Admin", Status: entity.AccountStatusLocked},
	}}
	useCase := NewDistrictAdminUseCase(districtRepo, accountsRepo)

	accounts, err := useCase.ListAccounts(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("ListAccounts() error = %v", err)
	}
	if accountsRepo.calls != 1 || len(accountsRepo.ids) != 2 ||
		accountsRepo.ids[0] != activeID || accountsRepo.ids[1] != lockedID {
		t.Fatalf("GetByIDs calls=%d IDs=%v, want one lookup for each unique account", accountsRepo.calls, accountsRepo.ids)
	}
	if len(accounts) != 3 {
		t.Fatalf("ListAccounts() returned %d rows, want 3 role assignments", len(accounts))
	}
	if accounts[0].ID != activeID || accounts[0].RoleCode != entity.RoleDistrictAdmin ||
		accounts[0].Status != entity.AccountStatusActive || !accounts[0].IsActive || accounts[0].Email == nil {
		t.Fatalf("district admin account = %#v", accounts[0])
	}
	if accounts[1].ID != activeID || accounts[1].RoleCode != entity.RoleSchoolAdmin || !accounts[1].IsActive {
		t.Fatalf("second assignment = %#v", accounts[1])
	}
	if accounts[2].ID != lockedID || accounts[2].IsActive {
		t.Fatalf("inactive account = %#v", accounts[2])
	}
}

func TestListAccountsReturnsEmptyListWhenDistrictHasNoAssignments(t *testing.T) {
	accountsRepo := &accountRepositoryStub{}
	useCase := NewDistrictAdminUseCase(&districtRepositoryStub{}, accountsRepo)

	accounts, err := useCase.ListAccounts(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("ListAccounts() error = %v", err)
	}
	if accounts == nil || len(accounts) != 0 {
		t.Fatalf("ListAccounts() = %#v, want an empty list", accounts)
	}
	if accountsRepo.calls != 1 || len(accountsRepo.ids) != 0 {
		t.Fatalf("GetByIDs calls=%d IDs=%v, want one empty lookup", accountsRepo.calls, accountsRepo.ids)
	}
}

func TestListAccountsReturnsErrorsForBrokenAssignmentsAndAccountLookup(t *testing.T) {
	lookupErr := errors.New("central account database unavailable")
	accountID := uuid.New()
	tests := []struct {
		name         string
		districtRepo *districtRepositoryStub
		accountsRepo *accountRepositoryStub
		wantErr      string
	}{
		{
			name:         "assignment lookup error",
			districtRepo: &districtRepositoryStub{assignmentErr: errors.New("district database unavailable")},
			accountsRepo: &accountRepositoryStub{},
			wantErr:      "district database unavailable",
		},
		{
			name:         "central account lookup error",
			districtRepo: &districtRepositoryStub{assignments: []entity.DistrictAccountAssignment{{AccountID: accountID, RoleCode: entity.RoleSchoolAdmin, IsActive: true}}},
			accountsRepo: &accountRepositoryStub{err: lookupErr},
			wantErr:      lookupErr.Error(),
		},
		{
			name:         "assignment references missing central account",
			districtRepo: &districtRepositoryStub{assignments: []entity.DistrictAccountAssignment{{AccountID: accountID, RoleCode: entity.RoleSchoolAdmin, IsActive: true}}},
			accountsRepo: &accountRepositoryStub{},
			wantErr:      "district assignments reference missing central accounts",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			useCase := NewDistrictAdminUseCase(test.districtRepo, test.accountsRepo)
			_, err := useCase.ListAccounts(context.Background(), uuid.New())
			if err == nil || err.Error() != test.wantErr {
				t.Fatalf("ListAccounts() error = %v, want %q", err, test.wantErr)
			}
		})
	}
}
