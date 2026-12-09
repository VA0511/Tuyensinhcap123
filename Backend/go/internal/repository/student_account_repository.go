package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrStudentIdentityNotFound is returned when a student account has no
// personal details in the gateway (accounts registered before they were kept).
var ErrStudentIdentityNotFound = errors.New("student identity not found")

// StudentIdentity is the personal details a student enters at registration.
// They are kept with the shared account in the gateway so the student record
// can be created in any province node.
type StudentIdentity struct {
	AccountID   uuid.UUID
	FirstName   string
	LastName    string
	DateOfBirth time.Time
	Gender      *string
	// Guardian is nil for accounts registered without one.
	Guardian *NewGuardianRecord
}

// StudentProvince is a province node holding a student record of the account.
type StudentProvince struct {
	ProvinceCode string
	StudentCode  *string
	EnrolledAt   time.Time
	LastUsedAt   time.Time
}

// StudentAccountRepository stores, in the gateway database, the details of
// shared student accounts: their identity and the provinces they applied in.
type StudentAccountRepository interface {
	SaveIdentity(ctx context.Context, identity StudentIdentity) error
	GetIdentity(ctx context.Context, accountID uuid.UUID) (*StudentIdentity, error)
	// ListProvinces returns the account's provinces, most recently used first.
	ListProvinces(ctx context.Context, accountID uuid.UUID) ([]StudentProvince, error)
	// SaveProvince records (or touches) the account's record in a province.
	// A nil studentCode keeps the code already stored.
	SaveProvince(ctx context.Context, accountID uuid.UUID, provinceCode string, studentCode *string) error
}

type studentAccountRepository struct {
	db *pgxpool.Pool
}

func NewStudentAccountRepository(db *pgxpool.Pool) StudentAccountRepository {
	return &studentAccountRepository{db: db}
}

func (r *studentAccountRepository) SaveIdentity(ctx context.Context, identity StudentIdentity) error {
	guardian := identity.Guardian
	if guardian == nil {
		guardian = &NewGuardianRecord{}
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO core.student_identities (
			account_id, first_name, last_name, date_of_birth, gender,
			guardian_full_name, guardian_relationship, guardian_phone,
			guardian_email, guardian_occupation, guardian_address
		)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), NULLIF($7, ''), $8, $9, $10, $11)
		ON CONFLICT (account_id) DO UPDATE SET
			first_name = EXCLUDED.first_name,
			last_name = EXCLUDED.last_name,
			date_of_birth = EXCLUDED.date_of_birth,
			gender = EXCLUDED.gender,
			guardian_full_name = EXCLUDED.guardian_full_name,
			guardian_relationship = EXCLUDED.guardian_relationship,
			guardian_phone = EXCLUDED.guardian_phone,
			guardian_email = EXCLUDED.guardian_email,
			guardian_occupation = EXCLUDED.guardian_occupation,
			guardian_address = EXCLUDED.guardian_address,
			updated_at = NOW()
	`, identity.AccountID, identity.FirstName, identity.LastName, identity.DateOfBirth, identity.Gender,
		guardian.FullName, guardian.Relationship, guardian.Phone,
		guardian.Email, guardian.Occupation, guardian.Address)
	return err
}

func (r *studentAccountRepository) GetIdentity(ctx context.Context, accountID uuid.UUID) (*StudentIdentity, error) {
	identity := StudentIdentity{AccountID: accountID}
	var guardianName, guardianRelationship *string
	guardian := NewGuardianRecord{}
	err := r.db.QueryRow(ctx, `
		SELECT first_name, last_name, date_of_birth, gender,
		       guardian_full_name, guardian_relationship, guardian_phone,
		       guardian_email, guardian_occupation, guardian_address
		FROM core.student_identities
		WHERE account_id = $1
	`, accountID).Scan(
		&identity.FirstName, &identity.LastName, &identity.DateOfBirth, &identity.Gender,
		&guardianName, &guardianRelationship, &guardian.Phone,
		&guardian.Email, &guardian.Occupation, &guardian.Address,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrStudentIdentityNotFound
	}
	if err != nil {
		return nil, err
	}
	if guardianName != nil && guardianRelationship != nil {
		guardian.FullName, guardian.Relationship = *guardianName, *guardianRelationship
		identity.Guardian = &guardian
	}
	return &identity, nil
}

func (r *studentAccountRepository) ListProvinces(ctx context.Context, accountID uuid.UUID) ([]StudentProvince, error) {
	rows, err := r.db.Query(ctx, `
		SELECT province_code, student_code, enrolled_at, last_used_at
		FROM core.student_provinces
		WHERE account_id = $1
		ORDER BY last_used_at DESC, province_code
	`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	provinces := make([]StudentProvince, 0)
	for rows.Next() {
		var province StudentProvince
		if err := rows.Scan(&province.ProvinceCode, &province.StudentCode, &province.EnrolledAt, &province.LastUsedAt); err != nil {
			return nil, err
		}
		provinces = append(provinces, province)
	}
	return provinces, rows.Err()
}

func (r *studentAccountRepository) SaveProvince(ctx context.Context, accountID uuid.UUID, provinceCode string, studentCode *string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO core.student_provinces (account_id, province_code, student_code)
		VALUES ($1, $2, $3)
		ON CONFLICT (account_id, province_code) DO UPDATE SET
			student_code = COALESCE(EXCLUDED.student_code, core.student_provinces.student_code),
			last_used_at = NOW()
	`, accountID, provinceCode, studentCode)
	return err
}
