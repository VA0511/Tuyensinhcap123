package repository

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
)

// Keys of admissions.system_settings holding the admission settings.
const (
	settingSupportEmail = "admission.support_email"
	settingHotline      = "admission.hotline"
	settingNotice       = "admission.notice"
	settingMaxChoices   = "admission.max_application_choices"
)

// AdmissionSettingsRepository reads and writes the admission settings of the
// province node selected by the request context.
type AdmissionSettingsRepository interface {
	GetAdmissionSettings(ctx context.Context) (*entity.AdmissionSettings, error)
	SaveAdmissionSettings(ctx context.Context, settings entity.AdmissionSettings, accountID uuid.UUID) error
}

type admissionSettingsRepository struct {
	db postgresql.Queryer
}

func NewAdmissionSettingsRepository(db postgresql.Queryer) AdmissionSettingsRepository {
	return &admissionSettingsRepository{db: db}
}

func (r *admissionSettingsRepository) GetAdmissionSettings(ctx context.Context) (*entity.AdmissionSettings, error) {
	settings := &entity.AdmissionSettings{MaxApplicationChoices: entity.DefaultMaxApplicationChoices}
	rows, err := r.db.Query(ctx, `
		SELECT setting_key, setting_value, updated_at
		FROM admissions.system_settings
		WHERE setting_key = ANY($1)
	`, []string{settingSupportEmail, settingHotline, settingNotice, settingMaxChoices})
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var value []byte
		var updatedAt time.Time
		if err := rows.Scan(&key, &value, &updatedAt); err != nil {
			return nil, err
		}
		if settings.UpdatedAt == nil || updatedAt.After(*settings.UpdatedAt) {
			settings.UpdatedAt = &updatedAt
		}
		switch key {
		case settingSupportEmail:
			_ = json.Unmarshal(value, &settings.SupportEmail)
		case settingHotline:
			_ = json.Unmarshal(value, &settings.Hotline)
		case settingNotice:
			_ = json.Unmarshal(value, &settings.Notice)
		case settingMaxChoices:
			var choices int
			if json.Unmarshal(value, &choices) == nil && choices >= 1 && choices <= entity.MaxApplicationChoicesLimit {
				settings.MaxApplicationChoices = choices
			}
		}
	}
	return settings, rows.Err()
}

func (r *admissionSettingsRepository) SaveAdmissionSettings(ctx context.Context, settings entity.AdmissionSettings, accountID uuid.UUID) error {
	values := []struct {
		key         string
		value       any
		description string
	}{
		{settingSupportEmail, settings.SupportEmail, "Email hỗ trợ tuyển sinh"},
		{settingHotline, settings.Hotline, "Hotline tuyển sinh"},
		{settingNotice, settings.Notice, "Thông báo cho thí sinh trên trang đăng ký tuyển sinh"},
		{settingMaxChoices, settings.MaxApplicationChoices, "Số nguyện vọng tối đa của một hồ sơ"},
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, setting := range values {
		encoded, err := json.Marshal(setting.value)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO admissions.system_settings (setting_key, setting_value, description, updated_by_account_id)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (setting_key) DO UPDATE SET
				setting_value = EXCLUDED.setting_value,
				description = EXCLUDED.description,
				updated_by_account_id = EXCLUDED.updated_by_account_id,
				updated_at = NOW()
		`, setting.key, encoded, setting.description, accountID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
