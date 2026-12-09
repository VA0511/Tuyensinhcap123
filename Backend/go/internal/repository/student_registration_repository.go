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
		if _, err := tx.Exec(ctx, `
			INSERT INTO admissions.student_guardians (student_id, guardian_id, is_primary)
			VALUES ($1, $2, TRUE)
		`, studentID, guardianID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// newStudentCode returns a code such as HS2026-3F9A1C7B.
func newStudentCode() (string, error) {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("HS%d-%s", time.Now().Year(), strings.ToUpper(hex.EncodeToString(buf))), nil
}
