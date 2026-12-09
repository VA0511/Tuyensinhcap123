package district_admin_usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type DistrictAdminUseCase interface {
	GetDistrictIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error)
	GetDashboardStats(ctx context.Context, districtID uuid.UUID) (*entity.DistrictDashboardStats, error)
	ListSchools(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictSchool, error)
	ListExams(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictExam, error)
	ListApplications(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictApplication, error)
	ListAccounts(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictAccount, error)
	ListReports(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictReport, error)
	// ReviewApplications approves or rejects applications to the district's schools.
	ReviewApplications(ctx context.Context, districtID, accountID uuid.UUID, review entity.ApplicationReview) (int, error)
}

type districtAdminUseCase struct {
	studentRepo repository.StudentRepository
	accountRepo repository.AccountRepository
}

func NewDistrictAdminUseCase(
	studentRepo repository.StudentRepository,
	accountRepo repository.AccountRepository,
) DistrictAdminUseCase {
	return &districtAdminUseCase{studentRepo: studentRepo, accountRepo: accountRepo}
}

func (u *districtAdminUseCase) GetDistrictIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error) {
	return u.studentRepo.GetDistrictIDForAccount(ctx, accountID)
}

func (u *districtAdminUseCase) GetDashboardStats(ctx context.Context, districtID uuid.UUID) (*entity.DistrictDashboardStats, error) {
	return u.studentRepo.GetDistrictDashboardStats(ctx, districtID)
}

func (u *districtAdminUseCase) ListSchools(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictSchool, error) {
	return u.studentRepo.ListDistrictSchools(ctx, districtID)
}

func (u *districtAdminUseCase) ListExams(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictExam, error) {
	return u.studentRepo.ListDistrictExams(ctx, districtID)
}

func (u *districtAdminUseCase) ListApplications(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictApplication, error) {
	return u.studentRepo.ListDistrictApplications(ctx, districtID)
}

func (u *districtAdminUseCase) ListAccounts(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictAccount, error) {
	assignments, err := u.studentRepo.ListDistrictAccountAssignments(ctx, districtID)
	if err != nil {
		return nil, err
	}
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
		return nil, errors.New("district assignments reference missing central accounts")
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

func (u *districtAdminUseCase) ListReports(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictReport, error) {
	return u.studentRepo.ListDistrictReports(ctx, districtID)
}

func (u *districtAdminUseCase) ReviewApplications(ctx context.Context, districtID, accountID uuid.UUID, review entity.ApplicationReview) (int, error) {
	if err := review.Validate(); err != nil {
		return 0, err
	}
	return u.studentRepo.ReviewApplications(ctx, repository.ApplicationScope{Level: repository.ScopeDistrict, UnitID: districtID},
		accountID, review.ApplicationIDs, review.Status, review.ReviewNote)
}
