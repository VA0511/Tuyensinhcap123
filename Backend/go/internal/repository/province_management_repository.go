package repository

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
)

var (
	ErrExamNotFound          = errors.New("exam not found")
	ErrExamCodeExists        = errors.New("exam code already exists")
	ErrAcademicYearReference = errors.New("academic year does not exist")
	ErrManagedSchoolNotFound = errors.New("school not found")
	ErrSchoolCodeExists      = errors.New("school code already exists")
	ErrDistrictReference     = errors.New("district does not exist")
	ErrInvalidExamDates      = errors.New("application closing time must be after opening time")
)

// ProvinceManagementRepository writes province-level business configuration
// (exams, schools, results) to the province database selected by the request
// context. Every write is recorded in admissions.audit_logs in the same
// transaction.
type ProvinceManagementRepository interface {
	ListAcademicYears(ctx context.Context) ([]entity.ProvinceAcademicYear, error)
	GetExam(ctx context.Context, examID uuid.UUID) (*entity.ExamDetail, error)
	CreateExam(ctx context.Context, actorID uuid.UUID, input entity.ExamInput) (uuid.UUID, error)
	UpdateExam(ctx context.Context, actorID, examID uuid.UUID, input entity.ExamInput) error
	UpdateExamStatus(ctx context.Context, actorID, examID uuid.UUID, status string) error
	GetSchool(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolDetail, error)
	CreateSchool(ctx context.Context, actorID uuid.UUID, input entity.SchoolInput) (uuid.UUID, error)
	UpdateSchool(ctx context.Context, actorID, schoolID uuid.UUID, input entity.SchoolInput) error
	PublishExamResults(ctx context.Context, actorID, examID uuid.UUID) (*entity.ResultPublication, error)
}

type provinceManagementRepository struct {
	db postgresql.Queryer
}

func NewProvinceManagementRepository(db postgresql.Queryer) ProvinceManagementRepository {
	return &provinceManagementRepository{db: db}
}

func (r *provinceManagementRepository) ListAcademicYears(ctx context.Context) ([]entity.ProvinceAcademicYear, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, year_code, display_name, is_current
		FROM admissions.academic_years
		ORDER BY starts_on DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	years := make([]entity.ProvinceAcademicYear, 0)
	for rows.Next() {
		var year entity.ProvinceAcademicYear
		if err := rows.Scan(&year.ID, &year.Code, &year.Name, &year.IsCurrent); err != nil {
			return nil, err
		}
		years = append(years, year)
	}
	return years, rows.Err()
}

func (r *provinceManagementRepository) GetExam(ctx context.Context, examID uuid.UUID) (*entity.ExamDetail, error) {
	var exam entity.ExamDetail
	err := r.db.QueryRow(ctx, `
		SELECT e.id, e.exam_code, e.exam_name, e.academic_year_id, y.year_code, e.education_stage,
		       e.application_opens_at, e.application_closes_at, e.exam_date::timestamptz, e.status,
		       (SELECT COUNT(*) FROM admissions.applications a
		         WHERE a.exam_id = e.id AND a.status NOT IN ('draft', 'withdrawn')),
		       (SELECT COUNT(*) FROM admissions.admission_results r
		          JOIN admissions.applications a ON a.id = r.application_id
		         WHERE a.exam_id = e.id AND r.published_at IS NOT NULL)
		FROM admissions.entrance_exams e
		JOIN admissions.academic_years y ON y.id = e.academic_year_id
		WHERE e.id = $1
	`, examID).Scan(
		&exam.ID, &exam.Code, &exam.Name, &exam.AcademicYearID, &exam.AcademicYearCode, &exam.EducationStage,
		&exam.ApplicationOpensAt, &exam.ApplicationClosesAt, &exam.ExamDate, &exam.Status,
		&exam.ApplicationCount, &exam.PublishedResultCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrExamNotFound
	}
	if err != nil {
		return nil, err
	}
	return &exam, nil
}

func (r *provinceManagementRepository) CreateExam(ctx context.Context, actorID uuid.UUID, input entity.ExamInput) (uuid.UUID, error) {
	var examID uuid.UUID
	err := r.inTx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO admissions.entrance_exams
				(academic_year_id, exam_code, exam_name, education_stage, application_opens_at,
				 application_closes_at, exam_date, status, created_by_account_id)
			VALUES ($1, $2, $3, $4, $5, $6, $7::date, $8, $9)
			RETURNING id
		`, input.AcademicYearID, input.Code, input.Name, input.EducationStage, input.ApplicationOpensAt,
			input.ApplicationClosesAt, dateParam(input.ExamDate), input.Status, actorID,
		).Scan(&examID); err != nil {
			return mapExamError(err)
		}
		return writeProvinceAudit(ctx, tx, actorID, "exam.create", "entrance_exam", examID.String(),
			map[string]any{"code": input.Code, "status": input.Status})
	})
	return examID, err
}

func (r *provinceManagementRepository) UpdateExam(ctx context.Context, actorID, examID uuid.UUID, input entity.ExamInput) error {
	return r.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE admissions.entrance_exams
			SET academic_year_id = $2, exam_code = $3, exam_name = $4, education_stage = $5,
			    application_opens_at = $6, application_closes_at = $7, exam_date = $8::date,
			    status = $9, updated_at = NOW()
			WHERE id = $1
		`, examID, input.AcademicYearID, input.Code, input.Name, input.EducationStage,
			input.ApplicationOpensAt, input.ApplicationClosesAt, dateParam(input.ExamDate), input.Status)
		if err != nil {
			return mapExamError(err)
		}
		if tag.RowsAffected() == 0 {
			return ErrExamNotFound
		}
		return writeProvinceAudit(ctx, tx, actorID, "exam.update", "entrance_exam", examID.String(),
			map[string]any{"code": input.Code, "status": input.Status})
	})
}

func (r *provinceManagementRepository) UpdateExamStatus(ctx context.Context, actorID, examID uuid.UUID, status string) error {
	return r.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE admissions.entrance_exams SET status = $2, updated_at = NOW() WHERE id = $1
		`, examID, status)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrExamNotFound
		}
		return writeProvinceAudit(ctx, tx, actorID, "exam.status", "entrance_exam", examID.String(),
			map[string]any{"status": status})
	})
}

func mapExamError(err error) error {
	switch {
	case IsUniqueViolation(err, ""):
		return ErrExamCodeExists
	case isPgError(err, pgForeignKeyViolation):
		return ErrAcademicYearReference
	case isPgError(err, pgCheckViolation):
		return ErrInvalidExamDates
	}
	return err
}

func (r *provinceManagementRepository) GetSchool(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolDetail, error) {
	var school entity.SchoolDetail
	err := r.db.QueryRow(ctx, `
		SELECT s.id, s.school_code, s.school_name, s.school_type, s.district_id,
		       COALESCE(d.district_name, ''), s.address, s.contact_email, s.phone, s.is_active
		FROM admissions.schools s
		LEFT JOIN admissions.districts d ON d.id = s.district_id
		WHERE s.id = $1
	`, schoolID).Scan(
		&school.ID, &school.Code, &school.Name, &school.Type, &school.DistrictID,
		&school.DistrictName, &school.Address, &school.ContactEmail, &school.Phone, &school.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrManagedSchoolNotFound
	}
	if err != nil {
		return nil, err
	}
	return &school, nil
}

func (r *provinceManagementRepository) CreateSchool(ctx context.Context, actorID uuid.UUID, input entity.SchoolInput) (uuid.UUID, error) {
	var schoolID uuid.UUID
	err := r.inTx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO admissions.schools
				(district_id, school_code, school_name, school_type, address, contact_email, phone, is_active)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id
		`, input.DistrictID, input.Code, input.Name, input.Type, input.Address, input.ContactEmail,
			input.Phone, input.IsActive,
		).Scan(&schoolID); err != nil {
			return mapSchoolError(err)
		}
		return writeProvinceAudit(ctx, tx, actorID, "school.create", "school", schoolID.String(),
			map[string]any{"code": input.Code, "type": input.Type})
	})
	return schoolID, err
}

func (r *provinceManagementRepository) UpdateSchool(ctx context.Context, actorID, schoolID uuid.UUID, input entity.SchoolInput) error {
	return r.inTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE admissions.schools
			SET district_id = $2, school_code = $3, school_name = $4, school_type = $5,
			    address = $6, contact_email = $7, phone = $8, is_active = $9, updated_at = NOW()
			WHERE id = $1
		`, schoolID, input.DistrictID, input.Code, input.Name, input.Type, input.Address,
			input.ContactEmail, input.Phone, input.IsActive)
		if err != nil {
			return mapSchoolError(err)
		}
		if tag.RowsAffected() == 0 {
			return ErrManagedSchoolNotFound
		}
		return writeProvinceAudit(ctx, tx, actorID, "school.update", "school", schoolID.String(),
			map[string]any{"code": input.Code, "type": input.Type, "is_active": input.IsActive})
	})
}

func mapSchoolError(err error) error {
	switch {
	case IsUniqueViolation(err, ""):
		return ErrSchoolCodeExists
	case isPgError(err, pgForeignKeyViolation):
		return ErrDistrictReference
	}
	return err
}

type publishCandidate struct {
	applicationID    uuid.UUID
	status           string
	studentAccountID *uuid.UUID
	reviewerID       *uuid.UUID
	existingCode     *string
}

// PublishExamResults publishes the results of every reviewed application of
// the exam that has no published result yet:
//   - rejected applications become "not_admitted";
//   - approved applications are admitted to the reviewing school's choice
//     (or the first choice) while that program's quota has free seats,
//     otherwise they are "waitlisted";
//   - a result that was already entered (not "pending") is published as is.
//
// Applications still under review are counted as pending and left untouched,
// so the operation can be repeated once they are reviewed.
func (r *provinceManagementRepository) PublishExamResults(ctx context.Context, actorID, examID uuid.UUID) (*entity.ResultPublication, error) {
	summary := &entity.ResultPublication{ExamID: examID}
	err := r.inTx(ctx, func(tx pgx.Tx) error {
		var examName string
		if err := tx.QueryRow(ctx, `
			SELECT exam_name FROM admissions.entrance_exams WHERE id = $1 FOR UPDATE
		`, examID).Scan(&examName); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrExamNotFound
			}
			return err
		}
		if err := tx.QueryRow(ctx, `
			SELECT NOW(), COUNT(*) FILTER (WHERE status IN ('submitted', 'under_review'))
			FROM admissions.applications WHERE exam_id = $1
		`, examID).Scan(&summary.PublishedAt, &summary.Pending); err != nil {
			return err
		}

		candidates, err := loadPublishCandidates(ctx, tx, examID)
		if err != nil {
			return err
		}
		for _, candidate := range candidates {
			resultCode, schoolID, programCode, err := decideResult(ctx, tx, examID, candidate)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO admissions.admission_results
					(application_id, result_code, admitted_school_id, admitted_program_code, published_at)
				VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (application_id) DO UPDATE SET
					result_code = EXCLUDED.result_code,
					admitted_school_id = EXCLUDED.admitted_school_id,
					admitted_program_code = EXCLUDED.admitted_program_code,
					published_at = EXCLUDED.published_at,
					updated_at = NOW()
			`, candidate.applicationID, resultCode, schoolID, programCode, summary.PublishedAt); err != nil {
				return err
			}
			switch resultCode {
			case "admitted":
				summary.Admitted++
			case "waitlisted":
				summary.Waitlisted++
			default:
				summary.NotAdmitted++
			}
			if candidate.studentAccountID != nil {
				if _, err := tx.Exec(ctx, `
					INSERT INTO admissions.notifications
						(recipient_account_id, recipient_role, title, body, notification_type,
						 related_entity_type, related_entity_id)
					VALUES ($1, 'student', $2, $3, 'admission_result', 'application', $4)
				`, *candidate.studentAccountID, "Đã có kết quả tuyển sinh",
					"Kết quả "+examName+" đã được công bố. Vui lòng tra cứu kết quả trên hệ thống.",
					candidate.applicationID); err != nil {
					return err
				}
			}
		}
		return writeProvinceAudit(ctx, tx, actorID, "result.publish", "entrance_exam", examID.String(), map[string]any{
			"admitted": summary.Admitted, "waitlisted": summary.Waitlisted,
			"not_admitted": summary.NotAdmitted, "pending": summary.Pending,
		})
	})
	if err != nil {
		return nil, err
	}
	return summary, nil
}

func loadPublishCandidates(ctx context.Context, tx pgx.Tx, examID uuid.UUID) ([]publishCandidate, error) {
	rows, err := tx.Query(ctx, `
		SELECT a.id, a.status, s.account_id, a.reviewed_by_account_id, r.result_code
		FROM admissions.applications a
		JOIN admissions.students s ON s.id = a.student_id
		LEFT JOIN admissions.admission_results r ON r.application_id = a.id
		WHERE a.exam_id = $1
		  AND a.status IN ('approved', 'rejected')
		  AND (r.id IS NULL OR r.published_at IS NULL)
		ORDER BY a.reviewed_at NULLS LAST, a.submitted_at NULLS LAST, a.created_at
		FOR UPDATE OF a
	`, examID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	candidates := make([]publishCandidate, 0)
	for rows.Next() {
		var candidate publishCandidate
		if err := rows.Scan(
			&candidate.applicationID, &candidate.status, &candidate.studentAccountID,
			&candidate.reviewerID, &candidate.existingCode,
		); err != nil {
			return nil, err
		}
		candidates = append(candidates, candidate)
	}
	return candidates, rows.Err()
}

// decideResult returns the result code and admitted school/program.
func decideResult(ctx context.Context, tx pgx.Tx, examID uuid.UUID, candidate publishCandidate) (string, *uuid.UUID, *string, error) {
	if candidate.existingCode != nil && *candidate.existingCode != "pending" {
		// A result entered beforehand (e.g. with scores) is published unchanged.
		var schoolID *uuid.UUID
		var programCode *string
		err := tx.QueryRow(ctx, `
			SELECT admitted_school_id, admitted_program_code
			FROM admissions.admission_results WHERE application_id = $1
		`, candidate.applicationID).Scan(&schoolID, &programCode)
		return *candidate.existingCode, schoolID, programCode, err
	}
	if candidate.status == "rejected" {
		return "not_admitted", nil, nil, nil
	}

	// The school whose administrator approved the application admits it;
	// without such a reviewer the first choice is used.
	var schoolID uuid.UUID
	var programCode *string
	err := tx.QueryRow(ctx, `
		SELECT c.school_id, c.program_code
		FROM admissions.application_choices c
		WHERE c.application_id = $1
		ORDER BY (c.school_id IN (
		             SELECT assignment.school_id FROM admissions.local_account_assignments assignment
		             WHERE assignment.account_id = $2 AND assignment.role_code = 'school_admin'
		         )) DESC,
		         c.choice_number
		LIMIT 1
	`, candidate.applicationID, candidate.reviewerID).Scan(&schoolID, &programCode)
	if errors.Is(err, pgx.ErrNoRows) {
		return "waitlisted", nil, nil, nil
	}
	if err != nil {
		return "", nil, nil, err
	}

	if programCode != nil {
		var hasQuota bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM admissions.school_quotas
				WHERE exam_id = $1 AND school_id = $2 AND program_code = $3
			)
		`, examID, schoolID, *programCode).Scan(&hasQuota); err != nil {
			return "", nil, nil, err
		}
		if hasQuota {
			tag, err := tx.Exec(ctx, `
				UPDATE admissions.school_quotas
				SET used_seats = used_seats + 1, updated_at = NOW()
				WHERE exam_id = $1 AND school_id = $2 AND program_code = $3
				  AND used_seats < allocated_seats
			`, examID, schoolID, *programCode)
			if err != nil {
				return "", nil, nil, err
			}
			if tag.RowsAffected() == 0 {
				return "waitlisted", nil, nil, nil
			}
		}
	}
	return "admitted", &schoolID, programCode, nil
}

func (r *provinceManagementRepository) inTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// writeProvinceAudit records a business event in the province database.
func writeProvinceAudit(ctx context.Context, tx pgx.Tx, actorID uuid.UUID, action, entityType, entityID string, details map[string]any) error {
	payload, err := json.Marshal(details)
	if err != nil {
		return err
	}
	var actor *uuid.UUID
	if actorID != uuid.Nil {
		actor = &actorID
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO admissions.audit_logs (actor_account_id, action, entity_type, entity_id, details)
		VALUES ($1, $2, $3, $4, $5::jsonb)
	`, actor, action, entityType, entityID, string(payload))
	return err
}

func dateParam(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format(time.DateOnly)
	return &formatted
}
