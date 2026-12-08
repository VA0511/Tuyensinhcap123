package school_admin_usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type schoolAdminRepositoryStub struct {
	repository.StudentRepository
	status                 string
	accountID              uuid.UUID
	applicationUpdateCalls int
	bulkUpdateCalls        int
	allocatedSeats         int
	quotaUpdateCalls       int
	announcementInput      repository.CreateAnnouncementInput
	announcementCalls      int
}

func (r *schoolAdminRepositoryStub) UpdateApplicationStatus(
	_ context.Context,
	_, _, accountID uuid.UUID,
	status string,
	_ *string,
) (*entity.SchoolApplication, error) {
	r.applicationUpdateCalls++
	r.status = status
	r.accountID = accountID
	return &entity.SchoolApplication{}, nil
}

func (r *schoolAdminRepositoryStub) BulkUpdateApplicationStatus(
	_ context.Context,
	_, _ uuid.UUID,
	_ []uuid.UUID,
	status string,
	_ *string,
) (int, error) {
	r.bulkUpdateCalls++
	r.status = status
	return 1, nil
}

func (r *schoolAdminRepositoryStub) UpdateSchoolQuota(
	_ context.Context,
	_, _ uuid.UUID,
	_ string,
	allocatedSeats int,
) error {
	r.quotaUpdateCalls++
	r.allocatedSeats = allocatedSeats
	return nil
}

func (r *schoolAdminRepositoryStub) CreateSchoolAnnouncement(
	_ context.Context,
	_, _ uuid.UUID,
	input repository.CreateAnnouncementInput,
) (*entity.SchoolAnnouncement, error) {
	r.announcementCalls++
	r.announcementInput = input
	return &entity.SchoolAnnouncement{}, nil
}

func TestUpdateApplicationStatusAcceptsOnlyReviewStatuses(t *testing.T) {
	for _, status := range []string{"approved", "rejected"} {
		t.Run(status, func(t *testing.T) {
			repo := &schoolAdminRepositoryStub{}
			useCase := NewSchoolAdminUseCase(repo)
			schoolID, applicationID, accountID := uuid.New(), uuid.New(), uuid.New()

			_, err := useCase.UpdateApplicationStatus(context.Background(), schoolID, UpdateApplicationStatusInput{
				ApplicationID: applicationID,
				AccountID:     accountID,
				Status:        status,
			})
			if err != nil {
				t.Fatalf("UpdateApplicationStatus error = %v, want nil", err)
			}
			if repo.applicationUpdateCalls != 1 || repo.status != status || repo.accountID != accountID {
				t.Fatalf("repository update = calls:%d status:%q account:%s", repo.applicationUpdateCalls, repo.status, repo.accountID)
			}
		})
	}
}

func TestUpdateApplicationStatusRejectsUnsupportedStatuses(t *testing.T) {
	for _, status := range []string{"", "pending", "supplement"} {
		t.Run(status, func(t *testing.T) {
			repo := &schoolAdminRepositoryStub{}
			useCase := NewSchoolAdminUseCase(repo)

			_, err := useCase.UpdateApplicationStatus(context.Background(), uuid.New(), UpdateApplicationStatusInput{
				ApplicationID: uuid.New(),
				AccountID:     uuid.New(),
				Status:        status,
			})
			if !errors.Is(err, ErrInvalidStatus) {
				t.Fatalf("UpdateApplicationStatus error = %v, want ErrInvalidStatus", err)
			}
			if repo.applicationUpdateCalls != 0 {
				t.Fatalf("repository update calls = %d, want 0", repo.applicationUpdateCalls)
			}
		})
	}
}

func TestBulkUpdateApplicationStatusRejectsUnsupportedStatus(t *testing.T) {
	repo := &schoolAdminRepositoryStub{}
	useCase := NewSchoolAdminUseCase(repo)

	_, err := useCase.BulkUpdateApplicationStatus(context.Background(), uuid.New(), uuid.New(), []uuid.UUID{uuid.New()}, "pending", nil)
	if !errors.Is(err, ErrInvalidStatus) {
		t.Fatalf("BulkUpdateApplicationStatus error = %v, want ErrInvalidStatus", err)
	}
	if repo.bulkUpdateCalls != 0 {
		t.Fatalf("repository bulk update calls = %d, want 0", repo.bulkUpdateCalls)
	}
}

func TestUpdateQuotaRejectsNegativeSeatsAndAcceptsZero(t *testing.T) {
	repo := &schoolAdminRepositoryStub{}
	useCase := NewSchoolAdminUseCase(repo)
	schoolID, examID := uuid.New(), uuid.New()

	if err := useCase.UpdateQuota(context.Background(), schoolID, examID, "GRADE-10", -1); err == nil {
		t.Fatal("UpdateQuota error = nil, want negative seat count to be rejected")
	}
	if repo.quotaUpdateCalls != 0 {
		t.Fatalf("repository quota update calls = %d, want 0", repo.quotaUpdateCalls)
	}

	if err := useCase.UpdateQuota(context.Background(), schoolID, examID, "GRADE-10", 0); err != nil {
		t.Fatalf("UpdateQuota with zero seats error = %v, want nil", err)
	}
	if repo.quotaUpdateCalls != 1 || repo.allocatedSeats != 0 {
		t.Fatalf("repository quota update = calls:%d seats:%d, want calls:1 seats:0", repo.quotaUpdateCalls, repo.allocatedSeats)
	}
}

func TestCreateAnnouncementRequiresTitleAndBody(t *testing.T) {
	for _, test := range []struct {
		name  string
		title string
		body  string
	}{
		{name: "missing title", body: "Announcement body"},
		{name: "blank title", title: " \t ", body: "Announcement body"},
		{name: "missing body", title: "Announcement title"},
		{name: "blank body", title: "Announcement title", body: " \t "},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &schoolAdminRepositoryStub{}
			useCase := NewSchoolAdminUseCase(repo)

			_, err := useCase.CreateAnnouncement(context.Background(), uuid.New(), uuid.New(), CreateAnnouncementInput{
				Title: test.title,
				Body:  test.body,
			})
			if !errors.Is(err, ErrInvalidAnnouncement) {
				t.Fatalf("CreateAnnouncement error = %v, want ErrInvalidAnnouncement", err)
			}
			if repo.announcementCalls != 0 {
				t.Fatalf("repository announcement calls = %d, want 0", repo.announcementCalls)
			}
		})
	}
}
