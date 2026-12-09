// Package admission_settings_usecase manages a province's admission settings:
// the contact details and notice shown to students and the number of school
// choices an application may list.
package admission_settings_usecase

import (
	"context"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

// ValidationError reports invalid settings; its message is safe to return to clients.
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

const maxNoticeLength = 1000

var (
	emailPattern   = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	hotlinePattern = regexp.MustCompile(`^[0-9+ .()-]{3,20}$`)
)

type UseCase interface {
	// Get returns the settings of the session's province.
	Get(ctx context.Context) (*entity.AdmissionSettings, error)
	// Update validates and saves the settings of the session's province.
	Update(ctx context.Context, accountID uuid.UUID, settings entity.AdmissionSettings) (*entity.AdmissionSettings, error)
}

type useCase struct {
	repo repository.AdmissionSettingsRepository
}

func New(repo repository.AdmissionSettingsRepository) UseCase {
	return &useCase{repo: repo}
}

func (u *useCase) Get(ctx context.Context) (*entity.AdmissionSettings, error) {
	return u.repo.GetAdmissionSettings(ctx)
}

func (u *useCase) Update(ctx context.Context, accountID uuid.UUID, settings entity.AdmissionSettings) (*entity.AdmissionSettings, error) {
	settings.SupportEmail = strings.TrimSpace(settings.SupportEmail)
	settings.Hotline = strings.TrimSpace(settings.Hotline)
	settings.Notice = strings.TrimSpace(settings.Notice)
	switch {
	case settings.SupportEmail != "" && (len(settings.SupportEmail) > 320 || !emailPattern.MatchString(settings.SupportEmail)):
		return nil, &ValidationError{"Support email is invalid"}
	case settings.Hotline != "" && !hotlinePattern.MatchString(settings.Hotline):
		return nil, &ValidationError{"Hotline is invalid"}
	case utf8.RuneCountInString(settings.Notice) > maxNoticeLength:
		return nil, &ValidationError{"The notice is at most 1000 characters"}
	case settings.MaxApplicationChoices < 1 || settings.MaxApplicationChoices > entity.MaxApplicationChoicesLimit:
		return nil, &ValidationError{"The number of choices must be between 1 and 5"}
	}
	if err := u.repo.SaveAdmissionSettings(ctx, settings, accountID); err != nil {
		return nil, err
	}
	return u.repo.GetAdmissionSettings(ctx)
}
