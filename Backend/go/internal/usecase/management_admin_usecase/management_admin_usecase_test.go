package management_admin_usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type provinceStudentRepositoryStub struct {
	repository.StudentRepository
	assignments               []entity.AdminAccountAssignment
	assignmentErr             error
	departmentID              uuid.UUID
	departmentIDErr           error
	departmentAssignments     []entity.AdminAccountAssignment
	departmentAssignmentErr   error
	requestedAccountID        uuid.UUID
	requestedAssignmentsForID uuid.UUID
}

func (r *provinceStudentRepositoryStub) GetProvinceAdminAssignment(context.Context, uuid.UUID) error {
	return r.assignmentErr
}

func (r *provinceStudentRepositoryStub) ListProvinceAdminAssignments(context.Context) ([]entity.AdminAccountAssignment, error) {
	return r.assignments, r.assignmentErr
}

func (r *provinceStudentRepositoryStub) GetDepartmentIDForAccount(_ context.Context, accountID uuid.UUID) (uuid.UUID, error) {
	r.requestedAccountID = accountID
	return r.departmentID, r.departmentIDErr
}

func (r *provinceStudentRepositoryStub) ListDepartmentAdminAssignments(_ context.Context, departmentID uuid.UUID) ([]entity.AdminAccountAssignment, error) {
	r.requestedAssignmentsForID = departmentID
	return r.departmentAssignments, r.departmentAssignmentErr
}

type provinceAccountRepositoryStub struct {
	repository.AccountRepository
	ids   []uuid.UUID
	items []entity.Account
	err   error
	calls int
}

func (r *provinceAccountRepositoryStub) GetByIDs(_ context.Context, ids []uuid.UUID) ([]entity.Account, error) {
	r.calls++
	r.ids = append([]uuid.UUID(nil), ids...)
	return r.items, r.err
}

func TestValidateProvinceAdminPropagatesAssignmentResult(t *testing.T) {
	accountID := uuid.New()
	tests := []struct {
		name string
		err  error
	}{
		{name: "active assignment", err: nil},
		{name: "missing assignment", err: repository.ErrProvinceAdminNotFound},
		{name: "ambiguous assignment", err: repository.ErrAmbiguousProvinceAdmin},
		{name: "repository failure", err: errors.New("province database unavailable")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			useCase := NewManagementAdminUseCase(
				&provinceStudentRepositoryStub{assignmentErr: test.err},
				&provinceAccountRepositoryStub{},
			)
			if err := useCase.ValidateProvinceAdmin(context.Background(), accountID); err != test.err {
				t.Fatalf("ValidateProvinceAdmin() error = %v, want %v", err, test.err)
			}
		})
	}
}

func TestListProvinceAccountsDeduplicatesLookupsAndCombinesAssignmentStatus(t *testing.T) {
	activeID, lockedID := uuid.New(), uuid.New()
	email := "admin@example.invalid"
	studentRepo := &provinceStudentRepositoryStub{assignments: []entity.AdminAccountAssignment{
		{AccountID: activeID, RoleCode: entity.RoleProvinceAdmin, IsActive: true},
		{AccountID: activeID, RoleCode: entity.RoleDepartmentAdmin, IsActive: true},
		{AccountID: lockedID, RoleCode: entity.RoleDistrictAdmin, IsActive: true},
	}}
	accountsRepo := &provinceAccountRepositoryStub{items: []entity.Account{
		{ID: activeID, Username: "province-admin", DisplayName: "Province Admin", Email: &email, Status: entity.AccountStatusActive},
		{ID: lockedID, Username: "district-admin", DisplayName: "District Admin", Status: entity.AccountStatusLocked},
	}}
	useCase := NewManagementAdminUseCase(studentRepo, accountsRepo)

	accounts, err := useCase.ListProvinceAccounts(context.Background())
	if err != nil {
		t.Fatalf("ListProvinceAccounts() error = %v", err)
	}
	if accountsRepo.calls != 1 || len(accountsRepo.ids) != 2 ||
		accountsRepo.ids[0] != activeID || accountsRepo.ids[1] != lockedID {
		t.Fatalf("GetByIDs calls=%d IDs=%v, want one lookup per unique account", accountsRepo.calls, accountsRepo.ids)
	}
	if len(accounts) != 3 {
		t.Fatalf("ListProvinceAccounts() returned %d rows, want 3 role assignments", len(accounts))
	}
	if accounts[0].ID != activeID || accounts[0].RoleCode != entity.RoleProvinceAdmin ||
		accounts[0].Status != entity.AccountStatusActive || !accounts[0].IsActive || accounts[0].Email == nil {
		t.Fatalf("province admin account = %#v", accounts[0])
	}
	if accounts[1].ID != activeID || accounts[1].RoleCode != entity.RoleDepartmentAdmin || !accounts[1].IsActive {
		t.Fatalf("second assignment = %#v", accounts[1])
	}
	if accounts[2].ID != lockedID || accounts[2].IsActive {
		t.Fatalf("locked account = %#v", accounts[2])
	}
}

func TestListProvinceAccountsHandlesEmptyAndBrokenAssignments(t *testing.T) {
	lookupErr := errors.New("central account database unavailable")
	accountID := uuid.New()
	tests := []struct {
		name         string
		studentRepo  *provinceStudentRepositoryStub
		accountsRepo *provinceAccountRepositoryStub
		wantErr      string
	}{
		{
			name:         "empty assignments",
			studentRepo:  &provinceStudentRepositoryStub{assignments: []entity.AdminAccountAssignment{}},
			accountsRepo: &provinceAccountRepositoryStub{items: []entity.Account{}},
		},
		{
			name:         "assignment lookup error",
			studentRepo:  &provinceStudentRepositoryStub{assignmentErr: errors.New("province database unavailable")},
			accountsRepo: &provinceAccountRepositoryStub{},
			wantErr:      "province database unavailable",
		},
		{
			name: "central account lookup error",
			studentRepo: &provinceStudentRepositoryStub{assignments: []entity.AdminAccountAssignment{
				{AccountID: accountID, RoleCode: entity.RoleDistrictAdmin, IsActive: true},
			}},
			accountsRepo: &provinceAccountRepositoryStub{err: lookupErr},
			wantErr:      lookupErr.Error(),
		},
		{
			name: "assignment references missing central account",
			studentRepo: &provinceStudentRepositoryStub{assignments: []entity.AdminAccountAssignment{
				{AccountID: accountID, RoleCode: entity.RoleDistrictAdmin, IsActive: true},
			}},
			accountsRepo: &provinceAccountRepositoryStub{items: []entity.Account{}},
			wantErr:      "admin assignments reference missing central accounts",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			useCase := NewManagementAdminUseCase(test.studentRepo, test.accountsRepo)
			accounts, err := useCase.ListProvinceAccounts(context.Background())
			if test.wantErr != "" {
				if err == nil || err.Error() != test.wantErr {
					t.Fatalf("ListProvinceAccounts() error = %v, want %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ListProvinceAccounts() error = %v", err)
			}
			if accounts == nil || len(accounts) != 0 {
				t.Fatalf("ListProvinceAccounts() = %#v, want an empty list", accounts)
			}
			if test.accountsRepo.calls != 1 || len(test.accountsRepo.ids) != 0 {
				t.Fatalf("GetByIDs calls=%d IDs=%v, want one empty lookup", test.accountsRepo.calls, test.accountsRepo.ids)
			}
		})
	}
}

func TestGetDepartmentIDForAccountPropagatesAssignmentResult(t *testing.T) {
	accountID, departmentID := uuid.New(), uuid.New()
	tests := []struct {
		name string
		id   uuid.UUID
		err  error
	}{
		{name: "active assignment", id: departmentID},
		{name: "missing assignment", err: repository.ErrDepartmentAdminNotFound},
		{name: "ambiguous assignment", err: repository.ErrAmbiguousDepartmentAdmin},
		{name: "repository failure", err: errors.New("province database unavailable")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			studentRepo := &provinceStudentRepositoryStub{departmentID: test.id, departmentIDErr: test.err}
			useCase := NewManagementAdminUseCase(studentRepo, &provinceAccountRepositoryStub{})
			gotID, err := useCase.GetDepartmentIDForAccount(context.Background(), accountID)
			if gotID != test.id || err != test.err {
				t.Fatalf("GetDepartmentIDForAccount() = %s, %v; want %s, %v", gotID, err, test.id, test.err)
			}
			if studentRepo.requestedAccountID != accountID {
				t.Fatalf("repository account ID = %s, want %s", studentRepo.requestedAccountID, accountID)
			}
		})
	}
}

func TestListDepartmentAccountsUsesAssignedDepartment(t *testing.T) {
	departmentID, accountID := uuid.New(), uuid.New()
	studentRepo := &provinceStudentRepositoryStub{
		departmentAssignments: []entity.AdminAccountAssignment{
			{AccountID: accountID, RoleCode: entity.RoleDepartmentAdmin, IsActive: true},
		},
	}
	accountsRepo := &provinceAccountRepositoryStub{items: []entity.Account{
		{ID: accountID, Username: "department-admin", DisplayName: "Department Admin", Status: entity.AccountStatusActive},
	}}
	useCase := NewManagementAdminUseCase(studentRepo, accountsRepo)

	accounts, err := useCase.ListDepartmentAccounts(context.Background(), departmentID)
	if err != nil {
		t.Fatalf("ListDepartmentAccounts() error = %v", err)
	}
	if studentRepo.requestedAssignmentsForID != departmentID {
		t.Fatalf("assignment query department ID = %s, want %s", studentRepo.requestedAssignmentsForID, departmentID)
	}
	if len(accounts) != 1 || accounts[0].ID != accountID || !accounts[0].IsActive {
		t.Fatalf("ListDepartmentAccounts() = %#v, want the active assigned account", accounts)
	}

	studentRepo.departmentAssignmentErr = errors.New("department assignments unavailable")
	if _, err := useCase.ListDepartmentAccounts(context.Background(), departmentID); err == nil ||
		err.Error() != studentRepo.departmentAssignmentErr.Error() {
		t.Fatalf("ListDepartmentAccounts() error = %v, want %v", err, studentRepo.departmentAssignmentErr)
	}
	if accountsRepo.calls != 1 {
		t.Fatalf("account lookups = %d, want no lookup after assignment failure", accountsRepo.calls)
	}
}
