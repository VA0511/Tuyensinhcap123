package school_admin_usecase

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type schoolAdminRepositoryStub struct {
	repository.StudentRepository
	status    string
	accountID uuid.UUID
}

func (r *schoolAdminRepositoryStub) UpdateApplicationStatus(
	_ context.Context,
	_, _, accountID uuid.UUID,
	status string,
	_ *string,
) (*entity.SchoolApplication, error) {
	r.status = status
	r.accountID = accountID
	return &entity.SchoolApplication{}, nil
}

func TestUpdateApplicationStatusMapsSupplementToDatabaseStatus(t *testing.T) {
	repo := &schoolAdminRepositoryStub{}
	useCase := NewSchoolAdminUseCase(repo)
	schoolID, applicationID, accountID := uuid.New(), uuid.New(), uuid.New()

	_, err := useCase.UpdateApplicationStatus(context.Background(), schoolID, UpdateApplicationStatusInput{
		ApplicationID: applicationID,
		AccountID:     accountID,
		Status:        "supplement",
	})
	if err != nil {
		t.Fatalf("UpdateApplicationStatus returned error: %v", err)
	}
	if repo.status != "needs_correction" {
		t.Fatalf("repository status = %q, want needs_correction", repo.status)
	}
	if repo.accountID != accountID {
		t.Fatalf("repository account ID = %q, want %q", repo.accountID, accountID)
	}
}
