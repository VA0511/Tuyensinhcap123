package management_admin_usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/actor"
)

type ManagementAdminUseCase interface {
	ValidateProvinceAdmin(ctx context.Context, accountID uuid.UUID) error
	GetDepartmentIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error)
	GetProvinceStats(ctx context.Context) (*entity.ProvinceAdminStats, error)
	ListProvinceUnits(ctx context.Context) ([]entity.AdminUnit, error)
	ListProvinceSchools(ctx context.Context) ([]entity.AdminSchool, error)
	ListProvinceExams(ctx context.Context) ([]entity.AdminExam, error)
	ListProvinceApplications(ctx context.Context) ([]entity.AdminApplication, error)
	ListProvinceQuotas(ctx context.Context) ([]entity.ProvinceAdminQuota, error)
	ListProvinceAccounts(ctx context.Context) ([]entity.DistrictAccount, error)
	ListProvinceReports(ctx context.Context) ([]entity.AdminReport, error)
	GetDepartmentStats(ctx context.Context, departmentID uuid.UUID) (*entity.DepartmentAdminStats, error)
	ListDepartmentSchools(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminSchool, error)
	ListDepartmentApplications(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminApplication, error)
	ListDepartmentQuotas(ctx context.Context, departmentID uuid.UUID) ([]entity.DepartmentAdminQuota, error)
	ListDepartmentInspections(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminInspection, error)
	ListDepartmentAccounts(ctx context.Context, departmentID uuid.UUID) ([]entity.DistrictAccount, error)
	ListDepartmentReports(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminReport, error)
	// GetDepartmentUnit returns the code and name of the department.
	GetDepartmentUnit(ctx context.Context, departmentID uuid.UUID) (code, name string, err error)
	// ListDepartmentExams lists, read-only, the exams the department has quotas in.
	ListDepartmentExams(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminExam, error)
	// ReviewProvinceApplications approves or rejects applications of the province.
	ReviewProvinceApplications(ctx context.Context, accountID uuid.UUID, review entity.ApplicationReview) (int, error)
	// ReviewDepartmentApplications approves or rejects applications for the
	// department's programs.
	ReviewDepartmentApplications(ctx context.Context, departmentID, accountID uuid.UUID, review entity.ApplicationReview) (int, error)
}

type managementAdminUseCase struct {
	studentRepo repository.StudentRepository
	accountRepo repository.AccountRepository
}

func NewManagementAdminUseCase(
	studentRepo repository.StudentRepository,
	accountRepo repository.AccountRepository,
) ManagementAdminUseCase {
	return &managementAdminUseCase{studentRepo: studentRepo, accountRepo: accountRepo}
}

// ValidateProvinceAdmin lets in the province administrator of the session's
// province, or a global system administrator working in that province.
func (u *managementAdminUseCase) ValidateProvinceAdmin(ctx context.Context, accountID uuid.UUID) error {
	if actor.IsSystemAdmin(ctx) {
		return nil
	}
	return u.studentRepo.GetProvinceAdminAssignment(ctx, accountID)
}

func (u *managementAdminUseCase) GetDepartmentIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error) {
	return u.studentRepo.GetDepartmentIDForAccount(ctx, accountID)
}

func (u *managementAdminUseCase) GetProvinceStats(ctx context.Context) (*entity.ProvinceAdminStats, error) {
	return u.studentRepo.GetProvinceAdminStats(ctx)
}

func (u *managementAdminUseCase) ListProvinceUnits(ctx context.Context) ([]entity.AdminUnit, error) {
	return u.studentRepo.ListProvinceAdminUnits(ctx)
}

func (u *managementAdminUseCase) ListProvinceSchools(ctx context.Context) ([]entity.AdminSchool, error) {
	return u.studentRepo.ListProvinceAdminSchools(ctx)
}

func (u *managementAdminUseCase) ListProvinceExams(ctx context.Context) ([]entity.AdminExam, error) {
	return u.studentRepo.ListProvinceAdminExams(ctx)
}

func (u *managementAdminUseCase) ListProvinceApplications(ctx context.Context) ([]entity.AdminApplication, error) {
	return u.studentRepo.ListProvinceAdminApplications(ctx)
}

func (u *managementAdminUseCase) ListProvinceQuotas(ctx context.Context) ([]entity.ProvinceAdminQuota, error) {
	return u.studentRepo.ListProvinceAdminQuotas(ctx)
}

func (u *managementAdminUseCase) ListProvinceAccounts(ctx context.Context) ([]entity.DistrictAccount, error) {
	assignments, err := u.studentRepo.ListProvinceAdminAssignments(ctx)
	if err != nil {
		return nil, err
	}
	return u.accountsForAssignments(ctx, assignments)
}

func (u *managementAdminUseCase) ListProvinceReports(ctx context.Context) ([]entity.AdminReport, error) {
	return u.studentRepo.ListProvinceAdminReports(ctx)
}

func (u *managementAdminUseCase) GetDepartmentStats(ctx context.Context, departmentID uuid.UUID) (*entity.DepartmentAdminStats, error) {
	return u.studentRepo.GetDepartmentAdminStats(ctx, departmentID)
}

func (u *managementAdminUseCase) ListDepartmentSchools(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminSchool, error) {
	return u.studentRepo.ListDepartmentAdminSchools(ctx, departmentID)
}

func (u *managementAdminUseCase) ListDepartmentApplications(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminApplication, error) {
	return u.studentRepo.ListDepartmentAdminApplications(ctx, departmentID)
}

func (u *managementAdminUseCase) ListDepartmentQuotas(ctx context.Context, departmentID uuid.UUID) ([]entity.DepartmentAdminQuota, error) {
	return u.studentRepo.ListDepartmentAdminQuotas(ctx, departmentID)
}

func (u *managementAdminUseCase) ListDepartmentInspections(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminInspection, error) {
	return u.studentRepo.ListDepartmentAdminInspections(ctx, departmentID)
}

func (u *managementAdminUseCase) ListDepartmentAccounts(ctx context.Context, departmentID uuid.UUID) ([]entity.DistrictAccount, error) {
	assignments, err := u.studentRepo.ListDepartmentAdminAssignments(ctx, departmentID)
	if err != nil {
		return nil, err
	}
	return u.accountsForAssignments(ctx, assignments)
}

func (u *managementAdminUseCase) ListDepartmentReports(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminReport, error) {
	return u.studentRepo.ListDepartmentAdminReports(ctx, departmentID)
}

func (u *managementAdminUseCase) accountsForAssignments(
	ctx context.Context,
	assignments []entity.AdminAccountAssignment,
) ([]entity.DistrictAccount, error) {
	accountIDs := make([]uuid.UUID, 0, len(assignments))
	seen := make(map[uuid.UUID]struct{}, len(assignments))
	for _, assignment := range assignments {
		if _, exists := seen[assignment.AccountID]; exists {
			continue
		}
		seen[assignment.AccountID] = struct{}{}
		accountIDs = append(accountIDs, assignment.AccountID)
	}
	accounts, err := u.accountRepo.GetByIDs(ctx, accountIDs)
	if err != nil {
		return nil, err
	}
	accountsByID := make(map[uuid.UUID]entity.Account, len(accounts))
	for _, account := range accounts {
		accountsByID[account.ID] = account
	}
	if len(accountsByID) != len(accountIDs) {
		return nil, errors.New("admin assignments reference missing central accounts")
	}
	result := make([]entity.DistrictAccount, 0, len(assignments))
	for _, assignment := range assignments {
		account := accountsByID[assignment.AccountID]
		result = append(result, entity.DistrictAccount{
			ID: account.ID, Username: account.Username, DisplayName: account.DisplayName,
			Email: account.Email, RoleCode: assignment.RoleCode, Status: account.Status,
			IsActive: assignment.IsActive && account.Status == entity.AccountStatusActive,
		})
	}
	return result, nil
}

func (u *managementAdminUseCase) GetDepartmentUnit(ctx context.Context, departmentID uuid.UUID) (string, string, error) {
	return u.studentRepo.GetDepartmentUnit(ctx, departmentID)
}

func (u *managementAdminUseCase) ListDepartmentExams(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminExam, error) {
	return u.studentRepo.ListDepartmentAdminExams(ctx, departmentID)
}

func (u *managementAdminUseCase) ReviewProvinceApplications(ctx context.Context, accountID uuid.UUID, review entity.ApplicationReview) (int, error) {
	if err := review.Validate(); err != nil {
		return 0, err
	}
	return u.studentRepo.ReviewApplications(ctx, repository.ApplicationScope{Level: repository.ScopeProvince},
		accountID, review.ApplicationIDs, review.Status, review.ReviewNote)
}

func (u *managementAdminUseCase) ReviewDepartmentApplications(ctx context.Context, departmentID, accountID uuid.UUID, review entity.ApplicationReview) (int, error) {
	if err := review.Validate(); err != nil {
		return 0, err
	}
	return u.studentRepo.ReviewApplications(ctx, repository.ApplicationScope{Level: repository.ScopeDepartment, UnitID: departmentID},
		accountID, review.ApplicationIDs, review.Status, review.ReviewNote)
}
