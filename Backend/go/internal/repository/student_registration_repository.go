package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
)

// ErrStudentRecordExists is returned when the account already has a student
// record in the province database.
var ErrStudentRecordExists = errors.New("account already has a student record")

// NewGuardianRecord is the parent or guardian entered at registration. There
// is no parent account: the guardian is contact information of the student.
type NewGuardianRecord struct {
	FullName     string
	Relationship string // mother, father, guardian or other
	Phone        *string
	Email        *string
	Occupation   *string
	Address      *string
}

// NewStudentRecord is the provincial student record of a self-registered
// student account. The school and class are assigned later by the school.
type NewStudentRecord struct {
	AccountID   uuid.UUID
	FirstName   string
	LastName    string
	DateOfBirth time.Time
	Gender      *string
	// Guardian, when set, becomes the student's primary guardian.
	Guardian *NewGuardianRecord
}

// StudentRegistrationRepository writes the student record of a new account
// to the province database selected by the request context.
type StudentRegistrationRepository interface {
	CreateStudentRecord(ctx context.Context, record NewStudentRecord) (studentCode string, err error)
	// UpdateStudentRecord updates the personal details of the account's student
	// record and, when record.Guardian is set, its primary guardian. It returns
	// ErrStudentNotFound when the province node has no record of the account.
	UpdateStudentRecord(ctx context.Context, record NewStudentRecord) error
}

type studentRegistrationRepository struct {
	db postgresql.Queryer
}

func NewStudentRegistrationRepository(db postgresql.Queryer) StudentRegistrationRepository {
	return &studentRegistrationRepository{db: db}
}

const studentCodeAttempts = 5

func (r *studentRegistrationRepository) CreateStudentRecord(ctx context.Context, record NewStudentRecord) (string, error) {
	for attempt := 0; attempt < studentCodeAttempts; attempt++ {
		code, err := newStudentCode()
		if err != nil {
			return "", err
		}
		err = r.insertStudent(ctx, record, code)
		switch {
		case err == nil:
			return code, nil
		case IsUniqueViolation(err, "students_student_code_key"):
			continue // generated code collided; try another
		case IsUniqueViolation(err, "students_account_id_key"):
			return "", ErrStudentRecordExists
		default:
			return "", err
		}
	}
	return "", errors.New("unable to generate a unique student code")
}

// insertStudent writes the student and its primary guardian atomically.
func (r *studentRegistrationRepository) insertStudent(ctx context.Context, record NewStudentRecord, code string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var studentID uuid.UUID
	if err := tx.QueryRow(ctx, `
		INSERT INTO admissions.students
			(account_id, student_code, first_name, last_name, date_of_birth, gender, status)
		VALUES ($1, $2, $3, $4, $5, $6, 'active')
		RETURNING id
	`, record.AccountID, code, record.FirstName, record.LastName, record.DateOfBirth, record.Gender).Scan(&studentID); err != nil {
		return err
	}

	if guardian := record.Guardian; guardian != nil {
		if err := insertPrimaryGuardian(ctx, tx, studentID, guardian); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func insertPrimaryGuardian(ctx context.Context, tx pgx.Tx, studentID uuid.UUID, guardian *NewGuardianRecord) error {
	var guardianID uuid.UUID
	if err := tx.QueryRow(ctx, `
		INSERT INTO admissions.guardians
			(full_name, relationship, phone, email, occupation, address)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, guardian.FullName, guardian.Relationship, guardian.Phone, guardian.Email,
		guardian.Occupation, guardian.Address).Scan(&guardianID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO admissions.student_guardians (student_id, guardian_id, is_primary)
		VALUES ($1, $2, TRUE)
	`, studentID, guardianID)
	return err
}

func (r *studentRegistrationRepository) UpdateStudentRecord(ctx context.Context, record NewStudentRecord) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var studentID uuid.UUID
	err = tx.QueryRow(ctx, `
		UPDATE admissions.students
		SET first_name = $2, last_name = $3, date_of_birth = $4, gender = $5, updated_at = NOW()
		WHERE account_id = $1
		RETURNING id
	`, record.AccountID, record.FirstName, record.LastName, record.DateOfBirth, record.Gender).Scan(&studentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrStudentNotFound
	}
	if err != nil {
		return err
	}

	if guardian := record.Guardian; guardian != nil {
		if err := updatePrimaryGuardian(ctx, tx, studentID, guardian); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// updatePrimaryGuardian writes the student's primary guardian. A guardian row
// shared with other students is left to them: this student gets its own row.
func updatePrimaryGuardian(ctx context.Context, tx pgx.Tx, studentID uuid.UUID, guardian *NewGuardianRecord) error {
	var guardianID uuid.UUID
	var sharedWith int
	err := tx.QueryRow(ctx, `
		SELECT link.guardian_id,
		       (SELECT COUNT(*) FROM admissions.student_guardians other
		        WHERE other.guardian_id = link.guardian_id AND other.student_id <> link.student_id)
		FROM admissions.student_guardians link
		WHERE link.student_id = $1 AND link.is_primary = TRUE
		FOR UPDATE OF link
	`, studentID).Scan(&guardianID, &sharedWith)
	if errors.Is(err, pgx.ErrNoRows) {
		return insertPrimaryGuardian(ctx, tx, studentID, guardian)
	}
	if err != nil {
		return err
	}
	if sharedWith > 0 {
		if _, err := tx.Exec(ctx, `
			DELETE FROM admissions.student_guardians WHERE student_id = $1 AND guardian_id = $2
		`, studentID, guardianID); err != nil {
			return err
		}
		return insertPrimaryGuardian(ctx, tx, studentID, guardian)
	}
	_, err = tx.Exec(ctx, `
		UPDATE admissions.guardians
		SET full_name = $2, relationship = $3, phone = $4, email = $5,
		    occupation = $6, address = $7, updated_at = NOW()
		WHERE id = $1
	`, guardianID, guardian.FullName, guardian.Relationship, guardian.Phone,
		guardian.Email, guardian.Occupation, guardian.Address)
	return err
}

// newStudentCode returns a code such as HS2026-3F9A1C7B.
func newStudentCode() (string, error) {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("HS%d-%s", time.Now().Year(), strings.ToUpper(hex.EncodeToString(buf))), nil
}
