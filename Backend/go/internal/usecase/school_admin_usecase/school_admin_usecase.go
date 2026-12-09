package school_admin_usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

var ErrInvalidApplication = errors.New("invalid application")
var ErrInvalidStatus = errors.New("invalid application status")
var ErrInvalidAnnouncement = errors.New("announcement title and body are required")

type CreateApplicationInput struct {
	ExamID  uuid.UUID
	Choices []repository.StudentApplicationChoiceInput
}

type UpdateApplicationStatusInput struct {
	ApplicationID uuid.UUID
	AccountID     uuid.UUID
	Status        string
	ReviewNote    *string
}

type SchoolAdminUseCase interface {
	GetSchoolIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error)
	// GetTeacherSchoolIDForAccount returns the school a teacher works in. Teachers
	// use the school-scoped operations that the /teacher routes expose.
	GetTeacherSchoolIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error)
	// Dashboard & Stats
	GetDashboardStats(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolDashboardStats, error)

	// Applications
	ListApplications(ctx context.Context, schoolID uuid.UUID, filters ApplicationFilters) ([]entity.SchoolApplication, error)
	GetApplication(ctx context.Context, schoolID, applicationID uuid.UUID) (*entity.SchoolApplication, error)
	UpdateApplicationStatus(ctx context.Context, schoolID uuid.UUID, input UpdateApplicationStatusInput) (*entity.SchoolApplication, error)
	BulkUpdateApplicationStatus(ctx context.Context, schoolID, accountID uuid.UUID, applicationIDs []uuid.UUID, status string, reviewNote *string) (int, error)

	// Quotas
	ListQuotas(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolQuota, error)
	UpdateQuota(ctx context.Context, schoolID uuid.UUID, examID uuid.UUID, programCode string, allocatedSeats int) error

	// Classes
	ListClasses(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolClass, error)
	ListClassStudents(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolClassStudent, error)
	AssignStudentToClass(ctx context.Context, schoolID, studentID, classID uuid.UUID) error

	// Entrance Exams
	ListEntranceExams(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolEntranceExam, error)

	// Announcements
	ListAnnouncements(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolAnnouncement, error)
	CreateAnnouncement(ctx context.Context, schoolID, accountID uuid.UUID, input CreateAnnouncementInput) (*entity.SchoolAnnouncement, error)
	UpdateAnnouncement(ctx context.Context, schoolID, announcementID uuid.UUID, input UpdateAnnouncementInput) (*entity.SchoolAnnouncement, error)
	DeleteAnnouncement(ctx context.Context, schoolID, announcementID uuid.UUID) error

	// Reports
	ListReports(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolReport, error)

	// Settings
	GetSchoolSettings(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolSettings, error)
	UpdateSchoolSettings(ctx context.Context, schoolID uuid.UUID, input UpdateSchoolSettingsInput) (*entity.SchoolSettings, error)
}

type ApplicationFilters struct {
	Status      string
	Wish        string
	Class       string
	SearchQuery string
	Page        int
	PageSize    int
}

type CreateAnnouncementInput struct {
	Title       string
	Body        string
	TargetType  string
	TargetID    *uuid.UUID
	PublishedAt *string
	ExpiresAt   *string
}

type UpdateAnnouncementInput struct {
	Title       *string
	Body        *string
	TargetType  *string
	TargetID    *uuid.UUID
	PublishedAt *string
	ExpiresAt   *string
}

type UpdateSchoolSettingsInput struct {
	Name    string
	Code    string
	Address string
	Email   string
	Phone   string
}

type schoolAdminUseCase struct {
	studentRepo repository.StudentRepository
}

func NewSchoolAdminUseCase(studentRepo repository.StudentRepository) SchoolAdminUseCase {
	return &schoolAdminUseCase{studentRepo: studentRepo}
}

func (u *schoolAdminUseCase) GetSchoolIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error) {
	return u.studentRepo.GetSchoolIDForAccount(ctx, accountID)
}

func (u *schoolAdminUseCase) GetTeacherSchoolIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error) {
	return u.studentRepo.GetTeacherSchoolIDForAccount(ctx, accountID)
}

func (u *schoolAdminUseCase) GetDashboardStats(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolDashboardStats, error) {
	return u.studentRepo.GetSchoolDashboardStats(ctx, schoolID)
}

func (u *schoolAdminUseCase) ListApplications(ctx context.Context, schoolID uuid.UUID, filters ApplicationFilters) ([]entity.SchoolApplication, error) {
	return u.studentRepo.ListSchoolApplications(ctx, schoolID, repository.ApplicationFilters{
		Status: filters.Status, Wish: filters.Wish, Class: filters.Class,
		SearchQuery: filters.SearchQuery, Page: filters.Page, PageSize: filters.PageSize,
	})
}

func (u *schoolAdminUseCase) GetApplication(ctx context.Context, schoolID, applicationID uuid.UUID) (*entity.SchoolApplication, error) {
	return u.studentRepo.GetSchoolApplication(ctx, schoolID, applicationID)
}

func (u *schoolAdminUseCase) UpdateApplicationStatus(ctx context.Context, schoolID uuid.UUID, input UpdateApplicationStatusInput) (*entity.SchoolApplication, error) {
	validStatuses := map[string]bool{
		"approved": true,
		"rejected": true,
	}
	if !validStatuses[input.Status] {
		return nil, ErrInvalidStatus
	}
	return u.studentRepo.UpdateApplicationStatus(ctx, schoolID, input.ApplicationID, input.AccountID, input.Status, input.ReviewNote)
}

func (u *schoolAdminUseCase) BulkUpdateApplicationStatus(ctx context.Context, schoolID, accountID uuid.UUID, applicationIDs []uuid.UUID, status string, reviewNote *string) (int, error) {
	validStatuses := map[string]bool{
		"approved": true,
		"rejected": true,
	}
	if !validStatuses[status] {
		return 0, ErrInvalidStatus
	}
	return u.studentRepo.BulkUpdateApplicationStatus(ctx, schoolID, accountID, applicationIDs, status, reviewNote)
}

func (u *schoolAdminUseCase) ListQuotas(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolQuota, error) {
	return u.studentRepo.ListSchoolQuotas(ctx, schoolID)
}

func (u *schoolAdminUseCase) UpdateQuota(ctx context.Context, schoolID uuid.UUID, examID uuid.UUID, programCode string, allocatedSeats int) error {
	if allocatedSeats < 0 {
		return errors.New("allocated seats must be non-negative")
	}
	return u.studentRepo.UpdateSchoolQuota(ctx, schoolID, examID, programCode, allocatedSeats)
}

func (u *schoolAdminUseCase) ListClasses(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolClass, error) {
	return u.studentRepo.ListSchoolClasses(ctx, schoolID)
}

func (u *schoolAdminUseCase) ListClassStudents(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolClassStudent, error) {
	return u.studentRepo.ListSchoolClassStudents(ctx, schoolID)
}

func (u *schoolAdminUseCase) AssignStudentToClass(ctx context.Context, schoolID, studentID, classID uuid.UUID) error {
	return u.studentRepo.AssignStudentToClass(ctx, schoolID, studentID, classID)
}

func (u *schoolAdminUseCase) ListEntranceExams(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolEntranceExam, error) {
	return u.studentRepo.ListSchoolEntranceExams(ctx, schoolID)
}

func (u *schoolAdminUseCase) ListAnnouncements(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolAnnouncement, error) {
	return u.studentRepo.ListSchoolAnnouncements(ctx, schoolID)
}

func (u *schoolAdminUseCase) CreateAnnouncement(ctx context.Context, schoolID, accountID uuid.UUID, input CreateAnnouncementInput) (*entity.SchoolAnnouncement, error) {
	if strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.Body) == "" {
		return nil, ErrInvalidAnnouncement
	}
	return u.studentRepo.CreateSchoolAnnouncement(ctx, schoolID, accountID, repository.CreateAnnouncementInput{
		Title: input.Title, Body: input.Body, TargetType: input.TargetType,
		TargetID: input.TargetID, PublishedAt: input.PublishedAt, ExpiresAt: input.ExpiresAt,
	})
}

func (u *schoolAdminUseCase) UpdateAnnouncement(ctx context.Context, schoolID, announcementID uuid.UUID, input UpdateAnnouncementInput) (*entity.SchoolAnnouncement, error) {
	if (input.Title != nil && strings.TrimSpace(*input.Title) == "") ||
		(input.Body != nil && strings.TrimSpace(*input.Body) == "") {
		return nil, ErrInvalidAnnouncement
	}
	return u.studentRepo.UpdateSchoolAnnouncement(ctx, schoolID, announcementID, repository.UpdateAnnouncementInput{
		Title: input.Title, Body: input.Body, TargetType: input.TargetType,
		TargetID: input.TargetID, PublishedAt: input.PublishedAt, ExpiresAt: input.ExpiresAt,
	})
}

func (u *schoolAdminUseCase) DeleteAnnouncement(ctx context.Context, schoolID, announcementID uuid.UUID) error {
	return u.studentRepo.DeleteSchoolAnnouncement(ctx, schoolID, announcementID)
}

func (u *schoolAdminUseCase) ListReports(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolReport, error) {
	return u.studentRepo.ListSchoolReports(ctx, schoolID)
}

func (u *schoolAdminUseCase) GetSchoolSettings(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolSettings, error) {
	return u.studentRepo.GetSchoolSettings(ctx, schoolID)
}

func (u *schoolAdminUseCase) UpdateSchoolSettings(ctx context.Context, schoolID uuid.UUID, input UpdateSchoolSettingsInput) (*entity.SchoolSettings, error) {
	return u.studentRepo.UpdateSchoolSettings(ctx, schoolID, repository.UpdateSchoolSettingsInput{
		Name: input.Name, Code: input.Code, Address: input.Address,
		Email: input.Email, Phone: input.Phone,
	})
}
