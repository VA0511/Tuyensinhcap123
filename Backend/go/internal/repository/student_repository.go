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
	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
)

var (
	ErrStudentNotFound     = errors.New("student not found")
	ErrApplicationNotFound = errors.New("application not found")
	ErrResultNotFound      = errors.New("published result not found")
	ErrExamUnavailable     = errors.New("admission exam is unavailable")
	ErrApplicationExists   = errors.New("an application already exists for this exam")
	ErrInvalidSchoolChoice = errors.New("one or more selected schools are unavailable")
)

type StudentApplicationChoiceInput struct {
	SchoolID    uuid.UUID
	ProgramCode *string
}

type StudentRepository interface {
	GetProfile(ctx context.Context, accountID uuid.UUID) (*entity.StudentProfile, error)
	ListApplications(ctx context.Context, accountID uuid.UUID) ([]entity.StudentApplication, error)
	GetApplication(ctx context.Context, accountID, applicationID uuid.UUID) (*entity.StudentApplication, error)
	CreateApplication(ctx context.Context, accountID, examID uuid.UUID, choices []StudentApplicationChoiceInput) (*entity.StudentApplication, error)
	GetAdmissionOptions(ctx context.Context, examID *uuid.UUID) (*entity.StudentAdmissionOptions, error)
	ListResults(ctx context.Context, accountID uuid.UUID) ([]entity.StudentAdmissionResult, error)
	GetResult(ctx context.Context, accountID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error)

	// Parent-specific methods
	GetChildrenByParent(ctx context.Context, accountID uuid.UUID) ([]entity.StudentProfile, error)
	ListApplicationsByStudent(ctx context.Context, studentID uuid.UUID) ([]entity.StudentApplication, error)
	GetApplicationByStudent(ctx context.Context, studentID, applicationID uuid.UUID) (*entity.StudentApplication, error)
	CreateApplicationForStudent(ctx context.Context, studentID, accountID, examID uuid.UUID, choices []StudentApplicationChoiceInput) (*entity.StudentApplication, error)
	ListResultsByStudent(ctx context.Context, studentID uuid.UUID) ([]entity.StudentAdmissionResult, error)
	GetResultByStudent(ctx context.Context, studentID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error)

	// School Admin methods
	GetSchoolIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error)
	GetSchoolDashboardStats(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolDashboardStats, error)
	ListSchoolApplications(ctx context.Context, schoolID uuid.UUID, filters ApplicationFilters) ([]entity.SchoolApplication, error)
	GetSchoolApplication(ctx context.Context, schoolID, applicationID uuid.UUID) (*entity.SchoolApplication, error)
	UpdateApplicationStatus(ctx context.Context, schoolID, applicationID, accountID uuid.UUID, status string, reviewNote *string) (*entity.SchoolApplication, error)
	BulkUpdateApplicationStatus(ctx context.Context, schoolID, accountID uuid.UUID, applicationIDs []uuid.UUID, status string, reviewNote *string) (int, error)
	ListSchoolQuotas(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolQuota, error)
	UpdateSchoolQuota(ctx context.Context, schoolID, examID uuid.UUID, programCode string, allocatedSeats int) error
	ListSchoolClasses(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolClass, error)
	ListSchoolClassStudents(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolClassStudent, error)
	AssignStudentToClass(ctx context.Context, schoolID, studentID, classID uuid.UUID) error
	ListSchoolEntranceExams(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolEntranceExam, error)
	ListSchoolAnnouncements(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolAnnouncement, error)
	CreateSchoolAnnouncement(ctx context.Context, schoolID, accountID uuid.UUID, input CreateAnnouncementInput) (*entity.SchoolAnnouncement, error)
	UpdateSchoolAnnouncement(ctx context.Context, schoolID, announcementID uuid.UUID, input UpdateAnnouncementInput) (*entity.SchoolAnnouncement, error)
	DeleteSchoolAnnouncement(ctx context.Context, schoolID, announcementID uuid.UUID) error
	ListSchoolReports(ctx context.Context, schoolID uuid.UUID) ([]entity.SchoolReport, error)
	GetSchoolSettings(ctx context.Context, schoolID uuid.UUID) (*entity.SchoolSettings, error)
	UpdateSchoolSettings(ctx context.Context, schoolID uuid.UUID, input UpdateSchoolSettingsInput) (*entity.SchoolSettings, error)

	// District Admin methods
	GetDistrictIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error)
	GetDistrictDashboardStats(ctx context.Context, districtID uuid.UUID) (*entity.DistrictDashboardStats, error)
	ListDistrictSchools(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictSchool, error)
	ListDistrictExams(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictExam, error)
	ListDistrictApplications(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictApplication, error)
	ListDistrictAccountAssignments(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictAccountAssignment, error)
	ListDistrictReports(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictReport, error)

	// Province and department admin methods
	GetProvinceAdminAssignment(ctx context.Context, accountID uuid.UUID) error
	GetDepartmentIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error)
	GetProvinceAdminStats(ctx context.Context) (*entity.ProvinceAdminStats, error)
	ListProvinceAdminUnits(ctx context.Context) ([]entity.AdminUnit, error)
	ListProvinceAdminSchools(ctx context.Context) ([]entity.AdminSchool, error)
	ListProvinceAdminExams(ctx context.Context) ([]entity.AdminExam, error)
	ListProvinceAdminApplications(ctx context.Context) ([]entity.AdminApplication, error)
	ListProvinceAdminQuotas(ctx context.Context) ([]entity.ProvinceAdminQuota, error)
	ListProvinceAdminAssignments(ctx context.Context) ([]entity.AdminAccountAssignment, error)
	ListProvinceAdminReports(ctx context.Context) ([]entity.AdminReport, error)
	GetDepartmentAdminStats(ctx context.Context, departmentID uuid.UUID) (*entity.DepartmentAdminStats, error)
	ListDepartmentAdminSchools(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminSchool, error)
	ListDepartmentAdminApplications(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminApplication, error)
	ListDepartmentAdminQuotas(ctx context.Context, departmentID uuid.UUID) ([]entity.DepartmentAdminQuota, error)
	ListDepartmentAdminInspections(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminInspection, error)
	ListDepartmentAdminReports(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminReport, error)
	ListDepartmentAdminAssignments(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminAccountAssignment, error)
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

type studentRepository struct {
	db postgresql.Queryer
}

func NewStudentRepository(db postgresql.Queryer) StudentRepository {
	return &studentRepository{db: db}
}

func (r *studentRepository) GetProfile(ctx context.Context, accountID uuid.UUID) (*entity.StudentProfile, error) {
	const query = `
		SELECT s.id, s.student_code, s.first_name, s.last_name, s.date_of_birth,
		       s.gender, s.address, s.status, sch.school_name, sch.school_type,
		       d.district_name, cl.class_name, cl.year_name,
		       g.full_name, g.phone, g.email, g.relationship, g.occupation, g.address
		FROM admissions.students s
		LEFT JOIN admissions.schools sch ON sch.id = s.current_school_id
		LEFT JOIN admissions.districts d ON d.id = sch.district_id
		LEFT JOIN LATERAL (
			SELECT c.class_name, ay.display_name AS year_name
			FROM admissions.classes c
			JOIN admissions.academic_years ay ON ay.id = c.academic_year_id
			LEFT JOIN admissions.class_students cs
			       ON cs.class_id = c.id AND cs.student_id = s.id
			WHERE c.id = s.current_class_id
			   OR (s.current_class_id IS NULL AND cs.student_id IS NOT NULL)
			ORDER BY (c.id = s.current_class_id) DESC NULLS LAST,
			         ay.is_current DESC, ay.starts_on DESC
			LIMIT 1
		) cl ON TRUE
		LEFT JOIN admissions.student_guardians sg
		       ON sg.student_id = s.id AND sg.is_primary = TRUE
		LEFT JOIN admissions.guardians g ON g.id = sg.guardian_id
		WHERE s.account_id = $1
	`
	var profile entity.StudentProfile
	var guardianName *string
	var guardianPhone, guardianEmail, guardianOccupation, guardianAddress *string
	var guardianRelationship *string
	err := r.db.QueryRow(ctx, query, accountID).Scan(
		&profile.ID, &profile.StudentCode, &profile.FirstName, &profile.LastName,
		&profile.DateOfBirth, &profile.Gender, &profile.Address, &profile.Status,
		&profile.SchoolName, &profile.SchoolType, &profile.DistrictName,
		&profile.ClassName, &profile.ClassYearName, &guardianName, &guardianPhone,
		&guardianEmail, &guardianRelationship, &guardianOccupation, &guardianAddress,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStudentNotFound
		}
		return nil, err
	}
	profile.FullName = profile.LastName + " " + profile.FirstName
	if guardianName != nil {
		relationship := "guardian"
		if guardianRelationship != nil {
			relationship = *guardianRelationship
		}
		profile.Guardian = &entity.StudentGuardian{
			FullName: *guardianName, Phone: guardianPhone, Email: guardianEmail,
			Relationship: relationship, Occupation: guardianOccupation, Address: guardianAddress,
		}
	}
	return &profile, nil
}

const applicationSelect = `
	SELECT a.id, a.application_no, e.id, e.exam_code, e.exam_name,
	       ay.year_code, ay.display_name, a.status, a.current_school_name,
	       a.submitted_at, a.reviewed_at, a.review_note, a.created_at
	FROM admissions.applications a
	JOIN admissions.students s ON s.id = a.student_id
	JOIN admissions.entrance_exams e ON e.id = a.exam_id
	JOIN admissions.academic_years ay ON ay.id = e.academic_year_id
`

func (r *studentRepository) ListApplications(ctx context.Context, accountID uuid.UUID) ([]entity.StudentApplication, error) {
	rows, err := r.db.Query(ctx, applicationSelect+` WHERE s.account_id = $1 ORDER BY a.created_at DESC`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applications := make([]entity.StudentApplication, 0)
	for rows.Next() {
		application, err := scanStudentApplication(rows)
		if err != nil {
			return nil, err
		}
		applications = append(applications, application)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range applications {
		if err := r.loadApplicationChoices(ctx, &applications[i]); err != nil {
			return nil, err
		}
	}
	return applications, nil
}

func (r *studentRepository) GetApplication(ctx context.Context, accountID, applicationID uuid.UUID) (*entity.StudentApplication, error) {
	application, err := scanStudentApplication(r.db.QueryRow(
		ctx, applicationSelect+` WHERE s.account_id = $1 AND a.id = $2`, accountID, applicationID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrApplicationNotFound
		}
		return nil, err
	}
	if err := r.loadApplicationChoices(ctx, &application); err != nil {
		return nil, err
	}
	return &application, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanStudentApplication(row rowScanner) (entity.StudentApplication, error) {
	var application entity.StudentApplication
	err := row.Scan(
		&application.ID, &application.ApplicationNo, &application.ExamID,
		&application.ExamCode, &application.ExamName, &application.AcademicYearCode,
		&application.AcademicYearName, &application.Status, &application.CurrentSchoolName,
		&application.SubmittedAt, &application.ReviewedAt, &application.ReviewNote, &application.CreatedAt,
	)
	return application, err
}

func (r *studentRepository) loadApplicationChoices(ctx context.Context, application *entity.StudentApplication) error {
	rows, err := r.db.Query(ctx, `
		SELECT ac.choice_number, sch.id, sch.school_code, sch.school_name,
		       sch.school_type, d.district_name, ac.program_code, q.program_name
		FROM admissions.application_choices ac
		JOIN admissions.applications a ON a.id = ac.application_id
		JOIN admissions.schools sch ON sch.id = ac.school_id
		LEFT JOIN admissions.districts d ON d.id = sch.district_id
		LEFT JOIN admissions.school_quotas q
		       ON q.exam_id = a.exam_id
		      AND q.school_id = ac.school_id
		      AND q.program_code = ac.program_code
		WHERE ac.application_id = $1
		ORDER BY ac.choice_number
	`, application.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	application.Choices = make([]entity.StudentApplicationChoice, 0)
	for rows.Next() {
		var choice entity.StudentApplicationChoice
		if err := rows.Scan(
			&choice.ChoiceNumber, &choice.SchoolID, &choice.SchoolCode,
			&choice.SchoolName, &choice.SchoolType, &choice.DistrictName,
			&choice.ProgramCode, &choice.ProgramName,
		); err != nil {
			return err
		}
		application.Choices = append(application.Choices, choice)
	}
	return rows.Err()
}

func (r *studentRepository) CreateApplication(
	ctx context.Context,
	accountID, examID uuid.UUID,
	choices []StudentApplicationChoiceInput,
) (*entity.StudentApplication, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var studentID uuid.UUID
	var currentSchoolName *string
	err = tx.QueryRow(ctx, `
		SELECT s.id, sch.school_name
		FROM admissions.students s
		LEFT JOIN admissions.schools sch ON sch.id = s.current_school_id
		WHERE s.account_id = $1
		FOR SHARE OF s
	`, accountID).Scan(&studentID, &currentSchoolName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStudentNotFound
		}
		return nil, err
	}

	var examExists bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM admissions.entrance_exams e
			WHERE e.id = $1
			  AND e.status IN ('published', 'open')
			  AND (e.application_opens_at IS NULL OR e.application_opens_at <= NOW())
			  AND (e.application_closes_at IS NULL OR e.application_closes_at > NOW())
		)
	`, examID).Scan(&examExists)
	if err != nil {
		return nil, err
	}
	if !examExists {
		return nil, ErrExamUnavailable
	}

	code := fmt.Sprintf("HS%d-%s", time.Now().Year(), strings.ToUpper(uuid.NewString()))
	var application entity.StudentApplication
	err = tx.QueryRow(ctx, `
		INSERT INTO admissions.applications (
			application_no, exam_id, student_id, submitted_by_account_id,
			status, current_school_name, submitted_at
		)
		VALUES ($1, $2, $3, $4, 'submitted', $5, NOW())
		RETURNING id, application_no, exam_id, status, current_school_name,
		          submitted_at, created_at
	`, code, examID, studentID, accountID, currentSchoolName).Scan(
		&application.ID, &application.ApplicationNo, &application.ExamID,
		&application.Status, &application.CurrentSchoolName, &application.SubmittedAt,
		&application.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrApplicationExists
		}
		return nil, err
	}
	for i, choice := range choices {
		var validSchoolChoice bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM admissions.schools s
				JOIN admissions.school_quotas q ON q.school_id = s.id
				WHERE s.id = $1 AND q.exam_id = $2 AND q.program_code = $3
				  AND s.is_active = TRUE
			)
		`, choice.SchoolID, examID, choice.ProgramCode).Scan(&validSchoolChoice); err != nil {
			return nil, err
		}
		if !validSchoolChoice {
			return nil, ErrInvalidSchoolChoice
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO admissions.application_choices (application_id, choice_number, school_id, program_code)
			VALUES ($1, $2, $3, $4)
		`, application.ID, i+1, choice.SchoolID, choice.ProgramCode)
		if err != nil {
			return nil, err
		}
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO admissions.application_status_history
			(application_id, from_status, to_status, changed_by_account_id)
		VALUES ($1, NULL, 'submitted', $2)
	`, application.ID, accountID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetApplication(ctx, accountID, application.ID)
}

func (r *studentRepository) GetAdmissionOptions(ctx context.Context, examID *uuid.UUID) (*entity.StudentAdmissionOptions, error) {
	options := &entity.StudentAdmissionOptions{
		Exams:   make([]entity.StudentAdmissionExam, 0),
		Schools: make([]entity.StudentAdmissionSchool, 0),
	}
	examRows, err := r.db.Query(ctx, `
		SELECT e.id, e.exam_code, e.exam_name, ay.year_code, ay.display_name,
		       e.application_opens_at, e.application_closes_at, e.exam_date
		FROM admissions.entrance_exams e
		JOIN admissions.academic_years ay ON ay.id = e.academic_year_id
		WHERE e.status IN ('published', 'open')
		  AND (e.application_opens_at IS NULL OR e.application_opens_at <= NOW())
		  AND (e.application_closes_at IS NULL OR e.application_closes_at > NOW())
		ORDER BY ay.starts_on DESC, e.exam_name
	`)
	if err != nil {
		return nil, err
	}
	for examRows.Next() {
		var exam entity.StudentAdmissionExam
		if err := examRows.Scan(
			&exam.ID, &exam.ExamCode, &exam.ExamName, &exam.AcademicYearCode,
			&exam.AcademicYearName, &exam.ApplicationOpensAt,
			&exam.ApplicationClosesAt, &exam.ExamDate,
		); err != nil {
			examRows.Close()
			return nil, err
		}
		options.Exams = append(options.Exams, exam)
	}
	if err := examRows.Err(); err != nil {
		examRows.Close()
		return nil, err
	}
	examRows.Close()
	if examID == nil {
		return options, nil
	}

	schoolRows, err := r.db.Query(ctx, `
		SELECT s.id, s.school_code, s.school_name, s.school_type, d.district_name,
		       q.program_code, q.program_name
		FROM admissions.school_quotas q
		JOIN admissions.entrance_exams e ON e.id = q.exam_id
		JOIN admissions.schools s ON s.id = q.school_id
		LEFT JOIN admissions.districts d ON d.id = s.district_id
		WHERE e.id = $1 AND s.is_active = TRUE
		  AND e.status IN ('published', 'open')
		  AND (e.application_opens_at IS NULL OR e.application_opens_at <= NOW())
		  AND (e.application_closes_at IS NULL OR e.application_closes_at > NOW())
		ORDER BY s.school_name, q.program_name
	`, examID)
	if err != nil {
		return nil, err
	}
	defer schoolRows.Close()
	for schoolRows.Next() {
		var school entity.StudentAdmissionSchool
		if err := schoolRows.Scan(
			&school.ID, &school.SchoolCode, &school.SchoolName, &school.SchoolType,
			&school.DistrictName, &school.ProgramCode, &school.ProgramName,
		); err != nil {
			return nil, err
		}
		options.Schools = append(options.Schools, school)
	}
	return options, schoolRows.Err()
}

const resultSelect = `
	SELECT a.id, a.application_no, e.exam_name, ar.result_code,
	       ar.score::DOUBLE PRECISION, ar.priority_score::DOUBLE PRECISION,
	       ar.total_score::DOUBLE PRECISION, ar.admission_method,
	       ar.priority_category, sch.school_name, sch.school_type, d.district_name,
	       ar.admitted_program_code,
	       ar.published_at, a.submitted_at
	FROM admissions.admission_results ar
	JOIN admissions.applications a ON a.id = ar.application_id
	JOIN admissions.students s ON s.id = a.student_id
	JOIN admissions.entrance_exams e ON e.id = a.exam_id
	LEFT JOIN admissions.schools sch ON sch.id = ar.admitted_school_id
	LEFT JOIN admissions.districts d ON d.id = sch.district_id
`

func (r *studentRepository) ListResults(ctx context.Context, accountID uuid.UUID) ([]entity.StudentAdmissionResult, error) {
	rows, err := r.db.Query(ctx, resultSelect+` WHERE s.account_id = $1 AND ar.published_at IS NOT NULL ORDER BY ar.published_at DESC`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := make([]entity.StudentAdmissionResult, 0)
	for rows.Next() {
		result, err := scanStudentResult(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, rows.Err()
}

func (r *studentRepository) GetResult(ctx context.Context, accountID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error) {
	result, err := scanStudentResult(r.db.QueryRow(
		ctx, resultSelect+` WHERE s.account_id = $1 AND ar.published_at IS NOT NULL AND a.application_no = $2`, accountID, applicationNo,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrResultNotFound
		}
		return nil, err
	}
	return &result, nil
}

func scanStudentResult(row rowScanner) (entity.StudentAdmissionResult, error) {
	var result entity.StudentAdmissionResult
	err := row.Scan(
		&result.ApplicationID, &result.ApplicationNo, &result.ExamName,
		&result.ResultCode, &result.Score, &result.PriorityScore, &result.TotalScore,
		&result.AdmissionMethod, &result.PriorityCategory, &result.AdmittedSchoolName,
		&result.AdmittedSchoolType, &result.AdmittedDistrictName, &result.AdmittedProgramCode,
		&result.PublishedAt, &result.SubmittedAt,
	)
	return result, err
}

// Parent-specific methods

func (r *studentRepository) GetChildrenByParent(ctx context.Context, accountID uuid.UUID) ([]entity.StudentProfile, error) {
	const query = `
		SELECT s.id, s.student_code, s.first_name, s.last_name, s.date_of_birth,
		       s.gender, s.address, s.status, sch.school_name, sch.school_type,
		       d.district_name, cl.class_name, cl.year_name,
		       g.full_name, g.phone, g.email, g.relationship, g.occupation, g.address
		FROM admissions.students s
		JOIN admissions.student_guardians sg ON sg.student_id = s.id
		JOIN admissions.guardians g ON g.id = sg.guardian_id
		LEFT JOIN admissions.schools sch ON sch.id = s.current_school_id
		LEFT JOIN admissions.districts d ON d.id = sch.district_id
		LEFT JOIN LATERAL (
			SELECT c.class_name, ay.display_name AS year_name
			FROM admissions.classes c
			JOIN admissions.academic_years ay ON ay.id = c.academic_year_id
			LEFT JOIN admissions.class_students cs
			       ON cs.class_id = c.id AND cs.student_id = s.id
			WHERE c.id = s.current_class_id
			   OR (s.current_class_id IS NULL AND cs.student_id IS NOT NULL)
			ORDER BY (c.id = s.current_class_id) DESC NULLS LAST,
			         ay.is_current DESC, ay.starts_on DESC
			LIMIT 1
		) cl ON TRUE
		WHERE g.account_id = $1 AND s.status = 'active'
		ORDER BY s.last_name, s.first_name
	`
	rows, err := r.db.Query(ctx, query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	children := make([]entity.StudentProfile, 0)
	for rows.Next() {
		var profile entity.StudentProfile
		var guardianName *string
		var guardianPhone, guardianEmail, guardianOccupation, guardianAddress *string
		var guardianRelationship *string
		err := rows.Scan(
			&profile.ID, &profile.StudentCode, &profile.FirstName, &profile.LastName,
			&profile.DateOfBirth, &profile.Gender, &profile.Address, &profile.Status,
			&profile.SchoolName, &profile.SchoolType, &profile.DistrictName,
			&profile.ClassName, &profile.ClassYearName, &guardianName, &guardianPhone,
			&guardianEmail, &guardianRelationship, &guardianOccupation, &guardianAddress,
		)
		if err != nil {
			return nil, err
		}
		profile.FullName = profile.LastName + " " + profile.FirstName
		if guardianName != nil {
			relationship := "guardian"
			if guardianRelationship != nil {
				relationship = *guardianRelationship
			}
			profile.Guardian = &entity.StudentGuardian{
				FullName: *guardianName, Phone: guardianPhone, Email: guardianEmail,
				Relationship: relationship, Occupation: guardianOccupation, Address: guardianAddress,
			}
		}
		children = append(children, profile)
	}
	return children, rows.Err()
}

func (r *studentRepository) ListApplicationsByStudent(ctx context.Context, studentID uuid.UUID) ([]entity.StudentApplication, error) {
	rows, err := r.db.Query(ctx, applicationSelect+` WHERE a.student_id = $1 ORDER BY a.created_at DESC`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applications := make([]entity.StudentApplication, 0)
	for rows.Next() {
		application, err := scanStudentApplication(rows)
		if err != nil {
			return nil, err
		}
		applications = append(applications, application)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	for i := range applications {
		if err := r.loadApplicationChoices(ctx, &applications[i]); err != nil {
			return nil, err
		}
	}
	return applications, nil
}

func (r *studentRepository) GetApplicationByStudent(ctx context.Context, studentID, applicationID uuid.UUID) (*entity.StudentApplication, error) {
	application, err := scanStudentApplication(r.db.QueryRow(
		ctx, applicationSelect+` WHERE a.student_id = $1 AND a.id = $2`, studentID, applicationID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrApplicationNotFound
		}
		return nil, err
	}
	if err := r.loadApplicationChoices(ctx, &application); err != nil {
		return nil, err
	}
	return &application, nil
}

func (r *studentRepository) CreateApplicationForStudent(
	ctx context.Context,
	studentID, accountID, examID uuid.UUID,
	choices []StudentApplicationChoiceInput,
) (*entity.StudentApplication, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var currentSchoolName *string
	err = tx.QueryRow(ctx, `
		SELECT sch.school_name
		FROM admissions.students s
		LEFT JOIN admissions.schools sch ON sch.id = s.current_school_id
		WHERE s.id = $1
		FOR SHARE OF s
	`, studentID).Scan(&currentSchoolName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrStudentNotFound
		}
		return nil, err
	}

	var examExists bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM admissions.entrance_exams e
			WHERE e.id = $1
			  AND e.status IN ('published', 'open')
			  AND (e.application_opens_at IS NULL OR e.application_opens_at <= NOW())
			  AND (e.application_closes_at IS NULL OR e.application_closes_at > NOW())
		)
	`, examID).Scan(&examExists)
	if err != nil {
		return nil, err
	}
	if !examExists {
		return nil, ErrExamUnavailable
	}

	code := fmt.Sprintf("HS%d-%s", time.Now().Year(), strings.ToUpper(uuid.NewString()))
	var application entity.StudentApplication
	err = tx.QueryRow(ctx, `
		INSERT INTO admissions.applications (
			application_no, exam_id, student_id, submitted_by_account_id,
			status, current_school_name, submitted_at
		)
		VALUES ($1, $2, $3, $4, 'submitted', $5, NOW())
		RETURNING id, application_no, exam_id, status, current_school_name,
		          submitted_at, created_at
	`, code, examID, studentID, accountID, currentSchoolName).Scan(
		&application.ID, &application.ApplicationNo, &application.ExamID,
		&application.Status, &application.CurrentSchoolName, &application.SubmittedAt,
		&application.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrApplicationExists
		}
		return nil, err
	}
	for i, choice := range choices {
		var validSchoolChoice bool
		if err := tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM admissions.schools s
				JOIN admissions.school_quotas q ON q.school_id = s.id
				WHERE s.id = $1 AND q.exam_id = $2 AND q.program_code = $3
				  AND s.is_active = TRUE
			)
		`, choice.SchoolID, examID, choice.ProgramCode).Scan(&validSchoolChoice); err != nil {
			return nil, err
		}
		if !validSchoolChoice {
			return nil, ErrInvalidSchoolChoice
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO admissions.application_choices (application_id, choice_number, school_id, program_code)
			VALUES ($1, $2, $3, $4)
		`, application.ID, i+1, choice.SchoolID, choice.ProgramCode)
		if err != nil {
			return nil, err
		}
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO admissions.application_status_history
			(application_id, from_status, to_status, changed_by_account_id)
		VALUES ($1, NULL, 'submitted', $2)
	`, application.ID, accountID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetApplicationByStudent(ctx, studentID, application.ID)
}

func (r *studentRepository) ListResultsByStudent(ctx context.Context, studentID uuid.UUID) ([]entity.StudentAdmissionResult, error) {
	rows, err := r.db.Query(ctx, resultSelect+` WHERE a.student_id = $1 AND ar.published_at IS NOT NULL ORDER BY ar.published_at DESC`, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := make([]entity.StudentAdmissionResult, 0)
	for rows.Next() {
		result, err := scanStudentResult(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, rows.Err()
}

func (r *studentRepository) GetResultByStudent(ctx context.Context, studentID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error) {
	result, err := scanStudentResult(r.db.QueryRow(
		ctx, resultSelect+` WHERE a.student_id = $1 AND ar.published_at IS NOT NULL AND a.application_no = $2`, studentID, applicationNo,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrResultNotFound
		}
		return nil, err
	}
	return &result, nil
}
