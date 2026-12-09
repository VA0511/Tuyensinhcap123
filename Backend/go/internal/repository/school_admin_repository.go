package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
)

var (
	ErrSchoolAdminNotFound        = errors.New("school admin assignment not found")
	ErrAmbiguousSchoolAdmin       = errors.New("account is assigned to multiple schools")
	ErrSchoolApplicationNotFound  = errors.New("school application not found")
	ErrSchoolQuotaNotFound        = errors.New("school quota not found")
	ErrSchoolClassNotFound        = errors.New("school class not found")
	ErrSchoolAnnouncementNotFound = errors.New("school announcement not found")
	ErrInvalidAnnouncementDate    = errors.New("invalid announcement timestamp")
	ErrQuotaBelowUsedSeats        = errors.New("allocated quota is lower than seats already used")
	ErrStudentNotAdmitted         = errors.New("student is not admitted to this school")
)

func (r *studentRepository) GetSchoolIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error) {
	return r.schoolIDForRole(ctx, accountID, "school_admin")
}

// GetTeacherSchoolIDForAccount returns the active school a teacher is assigned to.
func (r *studentRepository) GetTeacherSchoolIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error) {
	return r.schoolIDForRole(ctx, accountID, "teacher")
}

// schoolIDForRole returns the single active school where the account holds
// roleCode; ErrSchoolAdminNotFound when there is none and
// ErrAmbiguousSchoolAdmin when there are several.
func (r *studentRepository) schoolIDForRole(ctx context.Context, accountID uuid.UUID, roleCode string) (uuid.UUID, error) {
	rows, err := r.db.Query(ctx, `
		SELECT assignment.school_id
		FROM admissions.local_account_assignments assignment
		JOIN admissions.schools school ON school.id = assignment.school_id AND school.is_active = TRUE
		WHERE assignment.account_id = $1 AND assignment.role_code = $2
		  AND assignment.is_active = TRUE
		  AND (assignment.expires_at IS NULL OR assignment.expires_at > NOW())
		ORDER BY assignment.assigned_at DESC
		LIMIT 2
	`, accountID, roleCode)
	if err != nil {
		return uuid.Nil, err
	}
	defer rows.Close()

	var schoolID uuid.UUID
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return uuid.Nil, err
		}
		return uuid.Nil, ErrSchoolAdminNotFound
	}
	if err := rows.Scan(&schoolID); err != nil {
		return uuid.Nil, err
	}
	if rows.Next() {
		return uuid.Nil, ErrAmbiguousSchoolAdmin
	}
	if err := rows.Err(); err != nil {
		return uuid.Nil, err
	}
	return schoolID, nil
}

func (r *studentRepository) GetSchoolDashboardStats(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolDashboardStats, error) {
	stats := new(entity.SchoolDashboardStats)
	err := r.db.QueryRow(ctx, `
		SELECT
			COUNT(DISTINCT a.id),
			COUNT(DISTINCT a.id) FILTER (WHERE a.status IN ('submitted', 'under_review')),
			COUNT(DISTINCT a.id) FILTER (WHERE a.status = 'approved'),
			COUNT(DISTINCT a.id) FILTER (WHERE a.status = 'rejected'),
			COALESCE((SELECT SUM(q.allocated_seats - q.used_seats)
				FROM admissions.school_quotas q WHERE q.school_id = $1), 0),
			COALESCE((SELECT SUM(q.allocated_seats)
				FROM admissions.school_quotas q WHERE q.school_id = $1), 0)
		FROM admissions.application_choices c
		JOIN admissions.applications a ON a.id = c.application_id
		WHERE c.school_id = $1 AND a.status NOT IN ('draft', 'withdrawn')
	`, schoolID).Scan(
		&stats.TotalApplications, &stats.PendingReview, &stats.Approved,
		&stats.Rejected, &stats.RemainingQuota, &stats.TotalQuota,
	)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

const schoolApplicationSelect = `
	SELECT a.id, a.application_no, st.id,
	       CONCAT_WS(' ', st.last_name, st.first_name), st.student_code, st.date_of_birth,
	       a.current_school_name, c.choice_number, sch.school_name, c.program_code,
	       q.program_name, a.status, a.submitted_at, a.reviewed_at, a.review_note, a.created_at,
	       cl.class_name
	FROM admissions.applications a
	JOIN admissions.students st ON st.id = a.student_id
	JOIN admissions.application_choices c ON c.application_id = a.id
	JOIN admissions.schools sch ON sch.id = c.school_id
	LEFT JOIN admissions.classes cl ON cl.id = st.current_class_id AND cl.school_id = c.school_id
	LEFT JOIN admissions.school_quotas q
	  ON q.exam_id = a.exam_id AND q.school_id = c.school_id
	 AND q.program_code IS NOT DISTINCT FROM c.program_code
`

func (r *studentRepository) ListSchoolApplications(ctx context.Context, schoolID uuid.UUID, filters ApplicationFilters) ([]entity.SchoolApplication, error) {
	where := []string{"c.school_id = $1", "a.status NOT IN ('draft', 'withdrawn')"}
	args := []interface{}{schoolID}
	addFilter := func(clause string, value interface{}) {
		args = append(args, value)
		where = append(where, fmt.Sprintf(clause, len(args)))
	}
	if filters.Status != "" {
		switch filters.Status {
		case "pending":
			where = append(where, "a.status IN ('submitted', 'under_review')")
		default:
			addFilter("a.status = $%d", filters.Status)
		}
	}
	if filters.Wish != "" {
		addFilter("c.choice_number::text = $%d", filters.Wish)
	}
	if filters.Class != "" {
		addFilter("COALESCE(cl.class_name, cl.class_code, '') ILIKE $%d", "%"+filters.Class+"%")
	}
	if value := strings.TrimSpace(filters.SearchQuery); value != "" {
		args = append(args, "%"+value+"%")
		placeholder := fmt.Sprintf("$%d", len(args))
		where = append(where, fmt.Sprintf(
			"(a.application_no ILIKE %s OR st.student_code ILIKE %s OR CONCAT_WS(' ', st.last_name, st.first_name) ILIKE %s)",
			placeholder, placeholder, placeholder,
		))
	}

	query := schoolApplicationSelect + " WHERE " + strings.Join(where, " AND ") +
		" ORDER BY a.created_at DESC, a.id"
	if filters.PageSize > 0 {
		args = append(args, filters.PageSize)
		query += fmt.Sprintf(" LIMIT $%d", len(args))
		if filters.Page > 1 {
			args = append(args, (filters.Page-1)*filters.PageSize)
			query += fmt.Sprintf(" OFFSET $%d", len(args))
		}
	}
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applications := make([]entity.SchoolApplication, 0)
	for rows.Next() {
		application, err := scanSchoolApplication(rows)
		if err != nil {
			return nil, err
		}
		applications = append(applications, application)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return applications, nil
}

func (r *studentRepository) GetSchoolApplication(ctx context.Context, schoolID, applicationID uuid.UUID) (*entity.SchoolApplication, error) {
	application, err := scanSchoolApplication(r.db.QueryRow(ctx,
		schoolApplicationSelect+` WHERE c.school_id = $1 AND a.id = $2`, schoolID, applicationID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSchoolApplicationNotFound
		}
		return nil, err
	}
	application.Choices = make([]entity.SchoolApplicationChoice, 0)
	rows, err := r.db.Query(ctx, `
		SELECT c.choice_number, sch.id, sch.school_code, sch.school_name, sch.school_type,
		       d.district_name, c.program_code, q.program_name
		FROM admissions.application_choices c
		JOIN admissions.schools sch ON sch.id = c.school_id
		LEFT JOIN admissions.districts d ON d.id = sch.district_id
		LEFT JOIN admissions.school_quotas q
		  ON q.exam_id = (SELECT exam_id FROM admissions.applications WHERE id = c.application_id)
		 AND q.school_id = c.school_id AND q.program_code IS NOT DISTINCT FROM c.program_code
		WHERE c.application_id = $1
		ORDER BY c.choice_number
	`, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var choice entity.SchoolApplicationChoice
		if err := rows.Scan(
			&choice.ChoiceNumber, &choice.SchoolID, &choice.SchoolCode, &choice.SchoolName,
			&choice.SchoolType, &choice.DistrictName, &choice.ProgramCode, &choice.ProgramName,
		); err != nil {
			return nil, err
		}
		application.Choices = append(application.Choices, choice)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &application, nil
}

func scanSchoolApplication(row pgx.Row) (entity.SchoolApplication, error) {
	application := entity.SchoolApplication{Choices: make([]entity.SchoolApplicationChoice, 0)}
	err := row.Scan(
		&application.ID, &application.ApplicationNo, &application.StudentID,
		&application.StudentName, &application.StudentCode, &application.DateOfBirth,
		&application.CurrentSchoolName, &application.Wish, &application.SchoolName,
		&application.ProgramCode, &application.ProgramName, &application.Status,
		&application.SubmittedAt, &application.ReviewedAt, &application.ReviewNote,
		&application.CreatedAt, &application.CurrentClassName,
	)
	return application, err
}

func (r *studentRepository) UpdateApplicationStatus(ctx context.Context, schoolID, applicationID, accountID uuid.UUID, status string, reviewNote *string) (*entity.SchoolApplication, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := updateSchoolApplicationStatus(ctx, tx, schoolID, applicationID, accountID, status, reviewNote); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetSchoolApplication(ctx, schoolID, applicationID)
}

func (r *studentRepository) BulkUpdateApplicationStatus(ctx context.Context, schoolID, accountID uuid.UUID, applicationIDs []uuid.UUID, status string, reviewNote *string) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	updated := 0
	for _, id := range applicationIDs {
		didUpdate, err := updateSchoolApplicationStatus(ctx, tx, schoolID, id, accountID, status, reviewNote)
		if err != nil {
			return 0, err
		}
		if didUpdate {
			updated++
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return updated, nil
}

func updateSchoolApplicationStatus(ctx context.Context, tx pgx.Tx, schoolID, applicationID, accountID uuid.UUID, status string, reviewNote *string) (bool, error) {
	return updateApplicationStatusInScope(ctx, tx, schoolApplicationScope, []any{schoolID}, applicationID, accountID, status, reviewNote)
}

// Conditions on the application "a" limiting the applications an administrator
// may review; $2 is the unit ID.
const (
	schoolApplicationScope = `EXISTS (SELECT 1 FROM admissions.application_choices c
	              WHERE c.application_id = a.id AND c.school_id = $2)`
	districtApplicationScope = `EXISTS (SELECT 1 FROM admissions.application_choices c
	              JOIN admissions.schools s ON s.id = c.school_id
	              WHERE c.application_id = a.id AND s.district_id = $2)`
	departmentApplicationScope = `EXISTS (SELECT 1 FROM admissions.application_choices c
	              JOIN admissions.department_quotas dq
	                ON dq.exam_id = a.exam_id AND dq.department_id = $2 AND dq.program_code = c.program_code
	              WHERE c.application_id = a.id)`
	provinceApplicationScope = `TRUE`
)

// updateApplicationStatusInScope records a review of one application when it
// satisfies scope (see the *ApplicationScope conditions, scopeArgs filling
// their placeholders from $2), and its status history.
func updateApplicationStatusInScope(ctx context.Context, tx pgx.Tx, scope string, scopeArgs []any, applicationID, accountID uuid.UUID, status string, reviewNote *string) (bool, error) {
	var previous string
	err := tx.QueryRow(ctx, `
		SELECT a.status
		FROM admissions.applications a
		WHERE a.id = $1 AND a.status NOT IN ('draft', 'withdrawn')
		  AND `+scope+`
		FOR UPDATE
	`, append([]any{applicationID}, scopeArgs...)...).Scan(&previous)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, ErrSchoolApplicationNotFound
	}
	if err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `
		UPDATE admissions.applications
		SET status = $2, review_note = $3, reviewed_by_account_id = $4,
		    reviewed_at = NOW(), updated_at = NOW()
		WHERE id = $1
	`, applicationID, status, reviewNote, accountID)
	if err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO admissions.application_status_history
			(application_id, from_status, to_status, changed_by_account_id, note)
		VALUES ($1, $2, $3, $4, $5)
	`, applicationID, previous, status, accountID, reviewNote)
	return err == nil, err
}

// ApplicationScope is the unit whose applications an administrator reviews.
type ApplicationScope struct {
	// Level is ScopeProvince, ScopeDepartment or ScopeDistrict.
	Level string
	// UnitID is the department or district; unused for the province.
	UnitID uuid.UUID
}

const (
	ScopeProvince   = "province"
	ScopeDepartment = "department"
	ScopeDistrict   = "district"
)

// ErrInvalidApplicationScope is returned for an unknown scope level.
var ErrInvalidApplicationScope = errors.New("invalid application scope")

// ReviewApplications sets the status of applications within scope, all or
// none: an application outside the scope returns ErrSchoolApplicationNotFound.
func (r *studentRepository) ReviewApplications(ctx context.Context, scope ApplicationScope, accountID uuid.UUID, applicationIDs []uuid.UUID, status string, reviewNote *string) (int, error) {
	var condition string
	var args []any
	switch scope.Level {
	case ScopeProvince:
		condition = provinceApplicationScope
	case ScopeDepartment:
		condition, args = departmentApplicationScope, []any{scope.UnitID}
	case ScopeDistrict:
		condition, args = districtApplicationScope, []any{scope.UnitID}
	default:
		return 0, ErrInvalidApplicationScope
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	updated := 0
	for _, id := range applicationIDs {
		didUpdate, err := updateApplicationStatusInScope(ctx, tx, condition, args, id, accountID, status, reviewNote)
		if err != nil {
			return 0, err
		}
		if didUpdate {
			updated++
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return updated, nil
}

func (r *studentRepository) ListSchoolQuotas(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolQuota, error) {
	rows, err := r.db.Query(ctx, `
		SELECT q.id, q.exam_id, e.exam_name, q.program_code, q.program_name,
		       q.allocated_seats, q.used_seats, q.allocated_seats - q.used_seats,
		       CASE WHEN q.used_seats >= q.allocated_seats THEN 'full'
		            WHEN q.allocated_seats = 0 THEN 'unallocated' ELSE 'available' END
		FROM admissions.school_quotas q
		JOIN admissions.entrance_exams e ON e.id = q.exam_id
		WHERE q.school_id = $1
		ORDER BY e.created_at DESC, q.program_code
	`, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	quotas := make([]entity.SchoolQuota, 0)
	for rows.Next() {
		var quota entity.SchoolQuota
		if err := rows.Scan(&quota.ID, &quota.ExamID, &quota.ExamName,
			&quota.ProgramCode, &quota.ProgramName, &quota.AllocatedSeats,
			&quota.UsedSeats, &quota.RemainingSeats, &quota.Status); err != nil {
			return nil, err
		}
		quotas = append(quotas, quota)
	}
	return quotas, rows.Err()
}

func (r *studentRepository) UpdateSchoolQuota(ctx context.Context, schoolID, examID uuid.UUID, programCode string, allocatedSeats int) error {
	result, err := r.db.Exec(ctx, `
		UPDATE admissions.school_quotas
		SET allocated_seats = $4, updated_at = NOW()
		WHERE school_id = $1 AND exam_id = $2 AND program_code = $3
		  AND allocated_seats >= used_seats
	`, schoolID, examID, programCode, allocatedSeats)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" {
			return ErrQuotaBelowUsedSeats
		}
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrSchoolQuotaNotFound
	}
	return nil
}

func (r *studentRepository) ListSchoolClasses(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolClass, error) {
	rows, err := r.db.Query(ctx, `
		SELECT cl.id, cl.class_code, cl.class_name, cl.grade_level, ay.id, ay.display_name,
		       (SELECT COUNT(*) FROM (
		           SELECT student_id FROM admissions.class_students WHERE class_id = cl.id
		           UNION
		           SELECT id FROM admissions.students WHERE current_class_id = cl.id
		       ) enrolled_students)
		FROM admissions.classes cl
		JOIN admissions.academic_years ay ON ay.id = cl.academic_year_id
		WHERE cl.school_id = $1
		ORDER BY ay.starts_on DESC, cl.grade_level, cl.class_code
	`, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	classes := make([]entity.SchoolClass, 0)
	for rows.Next() {
		var class entity.SchoolClass
		if err := rows.Scan(&class.ID, &class.ClassCode, &class.ClassName, &class.GradeLevel,
			&class.AcademicYearID, &class.AcademicYearName, &class.StudentCount); err != nil {
			return nil, err
		}
		classes = append(classes, class)
	}
	return classes, rows.Err()
}

func (r *studentRepository) ListSchoolClassStudents(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolClassStudent, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.student_code, CONCAT_WS(' ', s.last_name, s.first_name),
		       current_class.class_name, current_school.school_name
		FROM admissions.students s
		LEFT JOIN admissions.classes current_class
		    ON current_class.id = s.current_class_id
		LEFT JOIN admissions.schools current_school
		    ON current_school.id = current_class.school_id
		WHERE EXISTS (
		    SELECT 1
		    FROM admissions.applications application
		    JOIN admissions.admission_results result
		        ON result.application_id = application.id
		    WHERE application.student_id = s.id
		      AND result.admitted_school_id = $1
		      AND result.result_code = 'admitted'
		)
		  AND s.status = 'active'
		ORDER BY s.last_name, s.first_name, s.student_code
	`, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	students := make([]entity.SchoolClassStudent, 0)
	for rows.Next() {
		var student entity.SchoolClassStudent
		if err := rows.Scan(
			&student.ID,
			&student.StudentCode,
			&student.FullName,
			&student.CurrentClassName,
			&student.CurrentSchoolName,
		); err != nil {
			return nil, err
		}
		students = append(students, student)
	}
	return students, rows.Err()
}

func (r *studentRepository) AssignStudentToClass(ctx context.Context, schoolID, studentID, classID uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var isAdmitted bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM admissions.admission_results
			WHERE admitted_school_id = $1 AND application_id IN (
				SELECT id FROM admissions.applications WHERE student_id = $2
			) AND result_code = 'admitted'
		)
	`, schoolID, studentID).Scan(&isAdmitted); err != nil {
		return err
	}
	if !isAdmitted {
		return ErrStudentNotAdmitted
	}
	var classExists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM admissions.classes WHERE id = $1 AND school_id = $2)
	`, classID, schoolID).Scan(&classExists); err != nil {
		return err
	}
	if !classExists {
		return ErrSchoolClassNotFound
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM admissions.class_students
		WHERE student_id = $1
	`, studentID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO admissions.class_students (class_id, student_id)
		VALUES ($1, $2) ON CONFLICT (class_id, student_id) DO NOTHING
	`, classID, studentID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE admissions.students SET current_class_id = $2, updated_at = NOW()
		WHERE id = $1 AND EXISTS (
			SELECT 1 FROM admissions.admission_results ar
			JOIN admissions.applications a ON a.id = ar.application_id
			WHERE a.student_id = $1 AND ar.admitted_school_id = $3 AND ar.result_code = 'admitted'
		)
	`, studentID, classID, schoolID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *studentRepository) ListSchoolEntranceExams(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolEntranceExam, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT e.id, e.exam_code, e.exam_name, e.application_opens_at,
		       e.application_closes_at, e.exam_date, e.status,
		       COUNT(DISTINCT a.id)
		FROM admissions.entrance_exams e
		JOIN admissions.school_quotas q ON q.exam_id = e.id AND q.school_id = $1
		LEFT JOIN admissions.application_choices c ON c.school_id = $1
		LEFT JOIN admissions.applications a ON a.id = c.application_id AND a.exam_id = e.id
		GROUP BY e.id
		ORDER BY e.exam_date DESC NULLS LAST, e.created_at DESC
	`, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	exams := make([]entity.SchoolEntranceExam, 0)
	for rows.Next() {
		var exam entity.SchoolEntranceExam
		if err := rows.Scan(&exam.ID, &exam.ExamCode, &exam.ExamName, &exam.ApplicationOpensAt,
			&exam.ApplicationClosesAt, &exam.ExamDate, &exam.Status, &exam.ApplicantCount); err != nil {
			return nil, err
		}
		exams = append(exams, exam)
	}
	return exams, rows.Err()
}

func (r *studentRepository) ListSchoolAnnouncements(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolAnnouncement, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, title, body, target_type, target_id, published_at, expires_at, created_at, updated_at
		FROM admissions.announcements
		WHERE target_type = 'school' AND target_id = $1
		ORDER BY created_at DESC
	`, schoolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	announcements := make([]entity.SchoolAnnouncement, 0)
	for rows.Next() {
		var announcement entity.SchoolAnnouncement
		if err := rows.Scan(&announcement.ID, &announcement.Title, &announcement.Body,
			&announcement.TargetType, &announcement.TargetID, &announcement.PublishedAt,
			&announcement.ExpiresAt, &announcement.CreatedAt, &announcement.UpdatedAt); err != nil {
			return nil, err
		}
		announcements = append(announcements, announcement)
	}
	return announcements, rows.Err()
}

func (r *studentRepository) CreateSchoolAnnouncement(ctx context.Context, schoolID, accountID uuid.UUID, input CreateAnnouncementInput) (*entity.SchoolAnnouncement, error) {
	publishedAt, err := parseOptionalTimestamp(input.PublishedAt)
	if err != nil {
		return nil, err
	}
	expiresAt, err := parseOptionalTimestamp(input.ExpiresAt)
	if err != nil {
		return nil, err
	}
	var announcement entity.SchoolAnnouncement
	err = r.db.QueryRow(ctx, `
		INSERT INTO admissions.announcements
			(title, body, target_type, target_id, author_account_id, published_at, expires_at)
		VALUES ($1, $2, 'school', $3, $4, $5, $6)
		RETURNING id, title, body, target_type, target_id, published_at, expires_at, created_at, updated_at
	`, strings.TrimSpace(input.Title), strings.TrimSpace(input.Body), schoolID, accountID, publishedAt, expiresAt).Scan(
		&announcement.ID, &announcement.Title, &announcement.Body, &announcement.TargetType,
		&announcement.TargetID, &announcement.PublishedAt, &announcement.ExpiresAt,
		&announcement.CreatedAt, &announcement.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &announcement, nil
}

func (r *studentRepository) UpdateSchoolAnnouncement(ctx context.Context, schoolID, announcementID uuid.UUID, input UpdateAnnouncementInput) (*entity.SchoolAnnouncement, error) {
	publishedAt, err := parseOptionalTimestamp(input.PublishedAt)
	if err != nil {
		return nil, err
	}
	expiresAt, err := parseOptionalTimestamp(input.ExpiresAt)
	if err != nil {
		return nil, err
	}
	var announcement entity.SchoolAnnouncement
	err = r.db.QueryRow(ctx, `
		UPDATE admissions.announcements
		SET title = COALESCE($3, title), body = COALESCE($4, body),
		    published_at = COALESCE($5, published_at), expires_at = COALESCE($6, expires_at),
		    updated_at = NOW()
		WHERE id = $1 AND target_type = 'school' AND target_id = $2
		RETURNING id, title, body, target_type, target_id, published_at, expires_at, created_at, updated_at
	`, announcementID, schoolID, input.Title, input.Body, publishedAt, expiresAt).Scan(
		&announcement.ID, &announcement.Title, &announcement.Body, &announcement.TargetType,
		&announcement.TargetID, &announcement.PublishedAt, &announcement.ExpiresAt,
		&announcement.CreatedAt, &announcement.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSchoolAnnouncementNotFound
	}
	if err != nil {
		return nil, err
	}
	return &announcement, nil
}

func (r *studentRepository) DeleteSchoolAnnouncement(ctx context.Context, schoolID, announcementID uuid.UUID) error {
	result, err := r.db.Exec(ctx, `
		DELETE FROM admissions.announcements
		WHERE id = $1 AND target_type = 'school' AND target_id = $2
	`, announcementID, schoolID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrSchoolAnnouncementNotFound
	}
	return nil
}

func (r *studentRepository) ListSchoolReports(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolReport, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, report_type, COALESCE(parameters->>'report_name', report_type),
		       COALESCE(parameters->>'period', ''), COALESCE(parameters->>'requested_by', ''),
		       status, created_at, completed_at
		FROM admissions.report_runs
		WHERE parameters->>'school_id' = $1
		ORDER BY created_at DESC
	`, schoolID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	reports := make([]entity.SchoolReport, 0)
	for rows.Next() {
		var report entity.SchoolReport
		if err := rows.Scan(&report.ID, &report.ReportType, &report.ReportName, &report.Period,
			&report.RequestedBy, &report.Status, &report.CreatedAt, &report.CompletedAt); err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, rows.Err()
}

func (r *studentRepository) GetSchoolSettings(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolSettings, error) {
	var settings entity.SchoolSettings
	err := r.db.QueryRow(ctx, `
		SELECT id, school_name, school_code, COALESCE(address, ''), COALESCE(contact_email, ''),
		       COALESCE(phone, ''), updated_at
		FROM admissions.schools WHERE id = $1
	`, schoolID).Scan(&settings.ID, &settings.Name, &settings.Code, &settings.Address,
		&settings.Email, &settings.Phone, &settings.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSchoolAdminNotFound
	}
	if err != nil {
		return nil, err
	}
	return &settings, nil
}

func (r *studentRepository) UpdateSchoolSettings(ctx context.Context, schoolID uuid.UUID, input UpdateSchoolSettingsInput) (*entity.SchoolSettings, error) {
	_, err := r.db.Exec(ctx, `
		UPDATE admissions.schools
		SET school_name = $2, school_code = $3, address = $4, contact_email = $5,
		    phone = $6, updated_at = NOW()
		WHERE id = $1
	`, schoolID, strings.TrimSpace(input.Name), strings.TrimSpace(input.Code),
		strings.TrimSpace(input.Address), strings.TrimSpace(input.Email), strings.TrimSpace(input.Phone))
	if err != nil {
		return nil, err
	}
	return r.GetSchoolSettings(ctx, schoolID)
}

func parseOptionalTimestamp(value *string) (*time.Time, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(*value))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidAnnouncementDate, err)
	}
	return &parsed, nil
}
