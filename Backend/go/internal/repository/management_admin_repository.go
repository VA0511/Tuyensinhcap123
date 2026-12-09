package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
)

var (
	ErrProvinceAdminNotFound    = errors.New("province admin assignment not found")
	ErrAmbiguousProvinceAdmin   = errors.New("account has multiple province admin assignments")
	ErrDepartmentAdminNotFound  = errors.New("department admin assignment not found")
	ErrAmbiguousDepartmentAdmin = errors.New("account has multiple department admin assignments")
)

func (r *studentRepository) GetProvinceAdminAssignment(ctx context.Context, accountID uuid.UUID) error {
	rows, err := r.db.Query(ctx, `
		SELECT assignment.id
		FROM admissions.local_account_assignments assignment
		WHERE assignment.account_id = $1 AND assignment.role_code = 'province_admin'
		  AND assignment.is_active = TRUE
		  AND (assignment.expires_at IS NULL OR assignment.expires_at > NOW())
		LIMIT 2
	`, accountID)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return ErrProvinceAdminNotFound
	}
	if err := rows.Scan(new(uuid.UUID)); err != nil {
		return err
	}
	if rows.Next() {
		return ErrAmbiguousProvinceAdmin
	}
	return rows.Err()
}

func (r *studentRepository) GetDepartmentIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error) {
	rows, err := r.db.Query(ctx, `
		SELECT assignment.department_id
		FROM admissions.local_account_assignments assignment
		JOIN admissions.departments department
		  ON department.id = assignment.department_id AND department.is_active = TRUE
		WHERE assignment.account_id = $1 AND assignment.role_code = 'department_admin'
		  AND assignment.is_active = TRUE
		  AND (assignment.expires_at IS NULL OR assignment.expires_at > NOW())
		ORDER BY assignment.assigned_at DESC
		LIMIT 2
	`, accountID)
	if err != nil {
		return uuid.Nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return uuid.Nil, err
		}
		return uuid.Nil, ErrDepartmentAdminNotFound
	}
	var departmentID uuid.UUID
	if err := rows.Scan(&departmentID); err != nil {
		return uuid.Nil, err
	}
	if rows.Next() {
		return uuid.Nil, ErrAmbiguousDepartmentAdmin
	}
	if err := rows.Err(); err != nil {
		return uuid.Nil, err
	}
	return departmentID, nil
}

func (r *studentRepository) GetProvinceAdminStats(ctx context.Context) (*entity.ProvinceAdminStats, error) {
	stats := new(entity.ProvinceAdminStats)
	err := r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM admissions.districts),
			(SELECT COUNT(*) FROM admissions.departments),
			(SELECT COUNT(*) FROM admissions.schools),
			(SELECT COUNT(DISTINCT a.id)
			 FROM admissions.applications a
			 JOIN admissions.application_choices c ON c.application_id = a.id
			 WHERE a.status NOT IN ('draft', 'withdrawn')),
			(SELECT COUNT(DISTINCT a.id)
			 FROM admissions.applications a
			 WHERE a.status IN ('submitted', 'under_review')),
			(SELECT COALESCE(SUM(q.allocated_seats), 0) FROM admissions.school_quotas q),
			(SELECT COUNT(*) FROM admissions.entrance_exams e WHERE e.status IN ('published', 'open'))
	`).Scan(
		&stats.Districts, &stats.Departments, &stats.Schools, &stats.Applications,
		&stats.Pending, &stats.TotalQuota, &stats.ActiveExams,
	)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *studentRepository) ListProvinceAdminUnits(ctx context.Context) ([]entity.AdminUnit, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, code, name, type, school_count, student_count, is_active, created_at
		FROM (
			SELECT d.id, d.district_code AS code, d.district_name AS name, 'district'::text AS type,
			       COUNT(DISTINCT s.id)::int AS school_count,
			       COUNT(DISTINCT st.id)::int AS student_count,
			       d.is_active, d.created_at
			FROM admissions.districts d
			LEFT JOIN admissions.schools s ON s.district_id = d.id
			LEFT JOIN admissions.students st ON st.current_school_id = s.id
			GROUP BY d.id
			UNION ALL
			SELECT d.id, d.department_code, d.department_name, 'department'::text,
			       COUNT(DISTINCT s.id)::int, COUNT(DISTINCT st.id)::int,
			       d.is_active, d.created_at
			FROM admissions.departments d
			LEFT JOIN admissions.department_quotas dq ON dq.department_id = d.id
			LEFT JOIN admissions.school_quotas sq
			  ON sq.exam_id = dq.exam_id AND sq.program_code = dq.program_code
			LEFT JOIN admissions.schools s ON s.id = sq.school_id
			LEFT JOIN admissions.students st ON st.current_school_id = s.id
			GROUP BY d.id
		) units
		ORDER BY type, name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	units := make([]entity.AdminUnit, 0)
	for rows.Next() {
		var unit entity.AdminUnit
		if err := rows.Scan(
			&unit.ID, &unit.Code, &unit.Name, &unit.Type, &unit.SchoolCount,
			&unit.StudentCount, &unit.IsActive, &unit.CreatedAt,
		); err != nil {
			return nil, err
		}
		units = append(units, unit)
	}
	return units, rows.Err()
}

func (r *studentRepository) ListProvinceAdminSchools(ctx context.Context) ([]entity.AdminSchool, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.school_code, s.school_name, s.school_type,
		       COALESCE(d.district_name, ''), COALESCE(apps.application_count, 0),
		       COALESCE(quotas.allocated_seats, 0), COALESCE(quotas.used_seats, 0), s.is_active
		FROM admissions.schools s
		LEFT JOIN admissions.districts d ON d.id = s.district_id
		LEFT JOIN LATERAL (
			SELECT COUNT(DISTINCT a.id)::int AS application_count
			FROM admissions.application_choices c
			JOIN admissions.applications a ON a.id = c.application_id
			WHERE c.school_id = s.id AND a.status NOT IN ('draft', 'withdrawn')
		) apps ON TRUE
		LEFT JOIN LATERAL (
			SELECT SUM(q.allocated_seats)::int AS allocated_seats,
			       SUM(q.used_seats)::int AS used_seats
			FROM admissions.school_quotas q WHERE q.school_id = s.id
		) quotas ON TRUE
		ORDER BY s.school_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	schools := make([]entity.AdminSchool, 0)
	for rows.Next() {
		var school entity.AdminSchool
		if err := rows.Scan(
			&school.ID, &school.Code, &school.Name, &school.Type, &school.DistrictName,
			&school.ApplicationCount, &school.AllocatedSeats, &school.UsedSeats, &school.IsActive,
		); err != nil {
			return nil, err
		}
		schools = append(schools, school)
	}
	return schools, rows.Err()
}

func (r *studentRepository) ListProvinceAdminExams(ctx context.Context) ([]entity.AdminExam, error) {
	rows, err := r.db.Query(ctx, `
		SELECT e.id, e.exam_code, e.exam_name, e.exam_date, e.status,
		       COALESCE(apps.application_count, 0), COALESCE(quotas.allocated_seats, 0),
		       COALESCE(quotas.used_seats, 0)
		FROM admissions.entrance_exams e
		LEFT JOIN LATERAL (
			SELECT COUNT(*)::int AS application_count
			FROM admissions.applications a
			WHERE a.exam_id = e.id AND a.status NOT IN ('draft', 'withdrawn')
		) apps ON TRUE
		LEFT JOIN LATERAL (
			SELECT SUM(q.allocated_seats)::int AS allocated_seats,
			       SUM(q.used_seats)::int AS used_seats
			FROM admissions.school_quotas q WHERE q.exam_id = e.id
		) quotas ON TRUE
		ORDER BY e.exam_date DESC NULLS LAST, e.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	exams := make([]entity.AdminExam, 0)
	for rows.Next() {
		var exam entity.AdminExam
		if err := rows.Scan(
			&exam.ID, &exam.Code, &exam.Name, &exam.ExamDate, &exam.Status,
			&exam.ApplicationCount, &exam.AllocatedSeats, &exam.UsedSeats,
		); err != nil {
			return nil, err
		}
		exams = append(exams, exam)
	}
	return exams, rows.Err()
}

// GetDepartmentUnit returns the code and name of a department.
func (r *studentRepository) GetDepartmentUnit(ctx context.Context, departmentID uuid.UUID) (code, name string, err error) {
	err = r.db.QueryRow(ctx, `
		SELECT department_code, department_name FROM admissions.departments WHERE id = $1
	`, departmentID).Scan(&code, &name)
	return code, name, err
}

// ListDepartmentAdminExams lists, read-only, the exams in which the department
// has quotas, with the department's applications and seats.
func (r *studentRepository) ListDepartmentAdminExams(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminExam, error) {
	rows, err := r.db.Query(ctx, `
		SELECT e.id, e.exam_code, e.exam_name, e.exam_date, e.status,
		       COALESCE(apps.application_count, 0), COALESCE(quotas.allocated_seats, 0),
		       COALESCE(quotas.used_seats, 0)
		FROM admissions.entrance_exams e
		JOIN LATERAL (
			SELECT SUM(dq.allocated_seats)::int AS allocated_seats,
			       SUM(dq.used_seats)::int AS used_seats
			FROM admissions.department_quotas dq
			WHERE dq.exam_id = e.id AND dq.department_id = $1
			HAVING COUNT(*) > 0
		) quotas ON TRUE
		LEFT JOIN LATERAL (
			SELECT COUNT(DISTINCT a.id)::int AS application_count
			FROM admissions.applications a
			JOIN admissions.application_choices c ON c.application_id = a.id
			JOIN admissions.department_quotas dq
			  ON dq.exam_id = a.exam_id AND dq.department_id = $1 AND dq.program_code = c.program_code
			WHERE a.exam_id = e.id AND a.status NOT IN ('draft', 'withdrawn')
		) apps ON TRUE
		ORDER BY e.exam_date DESC NULLS LAST, e.created_at DESC
	`, departmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	exams := make([]entity.AdminExam, 0)
	for rows.Next() {
		var exam entity.AdminExam
		if err := rows.Scan(
			&exam.ID, &exam.Code, &exam.Name, &exam.ExamDate, &exam.Status,
			&exam.ApplicationCount, &exam.AllocatedSeats, &exam.UsedSeats,
		); err != nil {
			return nil, err
		}
		exams = append(exams, exam)
	}
	return exams, rows.Err()
}

func (r *studentRepository) ListProvinceAdminApplications(ctx context.Context) ([]entity.AdminApplication, error) {
	rows, err := r.db.Query(ctx, `
		SELECT a.id, a.application_no, CONCAT_WS(' ', st.last_name, st.first_name),
		       st.student_code, s.school_name, COALESCE(d.district_name, ''),
		       c.choice_number, a.status, a.submitted_at
		FROM admissions.applications a
		JOIN admissions.students st ON st.id = a.student_id
		JOIN admissions.application_choices c ON c.application_id = a.id
		JOIN admissions.schools s ON s.id = c.school_id
		LEFT JOIN admissions.districts d ON d.id = s.district_id
		WHERE a.status NOT IN ('draft', 'withdrawn')
		ORDER BY a.created_at DESC, c.choice_number
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	applications := make([]entity.AdminApplication, 0)
	for rows.Next() {
		var application entity.AdminApplication
		if err := rows.Scan(
			&application.ID, &application.ApplicationNo, &application.StudentName,
			&application.StudentCode, &application.SchoolName, &application.DistrictName,
			&application.ChoiceNumber, &application.Status, &application.SubmittedAt,
		); err != nil {
			return nil, err
		}
		applications = append(applications, application)
	}
	return applications, rows.Err()
}

func (r *studentRepository) ListProvinceAdminQuotas(ctx context.Context) ([]entity.ProvinceAdminQuota, error) {
	rows, err := r.db.Query(ctx, `
		SELECT q.id, e.id, e.exam_name, s.id, s.school_code, s.school_name, s.school_type,
		       q.program_code, q.program_name, q.allocated_seats, q.used_seats
		FROM admissions.school_quotas q
		JOIN admissions.entrance_exams e ON e.id = q.exam_id
		JOIN admissions.schools s ON s.id = q.school_id
		ORDER BY e.exam_date DESC NULLS LAST, s.school_name, q.program_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	quotas := make([]entity.ProvinceAdminQuota, 0)
	for rows.Next() {
		var quota entity.ProvinceAdminQuota
		if err := rows.Scan(
			&quota.ID, &quota.ExamID, &quota.ExamName, &quota.SchoolID, &quota.SchoolCode,
			&quota.SchoolName, &quota.SchoolType, &quota.ProgramCode, &quota.ProgramName,
			&quota.AllocatedSeats, &quota.UsedSeats,
		); err != nil {
			return nil, err
		}
		quotas = append(quotas, quota)
	}
	return quotas, rows.Err()
}

func (r *studentRepository) ListProvinceAdminAssignments(ctx context.Context) ([]entity.AdminAccountAssignment, error) {
	return listAdminAssignments(ctx, r.db, `
		SELECT DISTINCT account_id, role_code,
		       (is_active AND (expires_at IS NULL OR expires_at > NOW()))
		FROM admissions.local_account_assignments
		WHERE role_code IN ('province_admin', 'department_admin', 'district_admin', 'school_admin')
		ORDER BY role_code, account_id
	`)
}

func (r *studentRepository) ListProvinceAdminReports(ctx context.Context) ([]entity.AdminReport, error) {
	return listAdminReports(ctx, r.db, `TRUE`)
}

func (r *studentRepository) GetDepartmentAdminStats(ctx context.Context, departmentID uuid.UUID) (*entity.DepartmentAdminStats, error) {
	stats := new(entity.DepartmentAdminStats)
	err := r.db.QueryRow(ctx, `
		WITH scoped_programs AS (
			SELECT DISTINCT exam_id, program_code
			FROM admissions.department_quotas
			WHERE department_id = $1
		),
		scoped_schools AS (
			SELECT DISTINCT q.school_id
			FROM admissions.school_quotas q
			JOIN scoped_programs p ON p.exam_id = q.exam_id AND p.program_code = q.program_code
		)
		SELECT
			(SELECT department_name FROM admissions.departments WHERE id = $1),
			(SELECT COUNT(*) FROM scoped_schools),
			(SELECT COUNT(DISTINCT a.id)
			 FROM admissions.applications a
			 JOIN admissions.application_choices c ON c.application_id = a.id
			 JOIN scoped_programs p ON p.exam_id = a.exam_id AND p.program_code = c.program_code
			 WHERE a.status NOT IN ('draft', 'withdrawn')),
			(SELECT COUNT(DISTINCT a.id)
			 FROM admissions.applications a
			 JOIN admissions.application_choices c ON c.application_id = a.id
			 JOIN scoped_programs p ON p.exam_id = a.exam_id AND p.program_code = c.program_code
			 WHERE a.status IN ('submitted', 'under_review')),
			(SELECT COALESCE(SUM(allocated_seats), 0) FROM admissions.department_quotas WHERE department_id = $1),
			(SELECT COALESCE(SUM(used_seats), 0) FROM admissions.department_quotas WHERE department_id = $1),
			(SELECT COUNT(DISTINCT i.id)
			 FROM admissions.inspections i
			 JOIN scoped_programs p ON p.exam_id = i.exam_id
			 JOIN admissions.school_quotas q
			   ON q.school_id = i.school_id AND q.exam_id = p.exam_id AND q.program_code = p.program_code)
	`, departmentID).Scan(
		&stats.Name, &stats.Schools, &stats.Applications, &stats.Pending,
		&stats.TotalQuota, &stats.UsedQuota, &stats.Inspections,
	)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *studentRepository) ListDepartmentAdminSchools(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminSchool, error) {
	rows, err := r.db.Query(ctx, `
		WITH scoped_programs AS (
			SELECT DISTINCT exam_id, program_code FROM admissions.department_quotas WHERE department_id = $1
		),
		scoped_schools AS (
			SELECT q.school_id, SUM(q.allocated_seats)::int AS allocated_seats,
			       SUM(q.used_seats)::int AS used_seats
			FROM admissions.school_quotas q
			JOIN scoped_programs p ON p.exam_id = q.exam_id AND p.program_code = q.program_code
			GROUP BY q.school_id
		)
		SELECT s.id, s.school_code, s.school_name, s.school_type,
		       COALESCE(d.district_name, ''), COALESCE(apps.application_count, 0),
		       scoped_schools.allocated_seats, scoped_schools.used_seats, s.is_active
		FROM scoped_schools
		JOIN admissions.schools s ON s.id = scoped_schools.school_id
		LEFT JOIN admissions.districts d ON d.id = s.district_id
		LEFT JOIN LATERAL (
			SELECT COUNT(DISTINCT a.id)::int AS application_count
			FROM admissions.application_choices c
			JOIN admissions.applications a ON a.id = c.application_id
			JOIN scoped_programs p ON p.exam_id = a.exam_id AND p.program_code = c.program_code
			WHERE c.school_id = s.id AND a.status NOT IN ('draft', 'withdrawn')
		) apps ON TRUE
		ORDER BY s.school_name
	`, departmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	schools := make([]entity.AdminSchool, 0)
	for rows.Next() {
		var school entity.AdminSchool
		if err := rows.Scan(
			&school.ID, &school.Code, &school.Name, &school.Type, &school.DistrictName,
			&school.ApplicationCount, &school.AllocatedSeats, &school.UsedSeats, &school.IsActive,
		); err != nil {
			return nil, err
		}
		schools = append(schools, school)
	}
	return schools, rows.Err()
}

func (r *studentRepository) ListDepartmentAdminApplications(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminApplication, error) {
	rows, err := r.db.Query(ctx, `
		SELECT a.id, a.application_no, CONCAT_WS(' ', st.last_name, st.first_name),
		       st.student_code, s.school_name, COALESCE(d.district_name, ''),
		       c.choice_number, a.status, a.submitted_at
		FROM admissions.applications a
		JOIN admissions.students st ON st.id = a.student_id
		JOIN admissions.application_choices c ON c.application_id = a.id
		JOIN admissions.schools s ON s.id = c.school_id
		LEFT JOIN admissions.districts d ON d.id = s.district_id
		JOIN admissions.department_quotas dq
		  ON dq.exam_id = a.exam_id AND dq.department_id = $1 AND dq.program_code = c.program_code
		WHERE a.status NOT IN ('draft', 'withdrawn')
		ORDER BY a.created_at DESC, c.choice_number
	`, departmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	applications := make([]entity.AdminApplication, 0)
	for rows.Next() {
		var application entity.AdminApplication
		if err := rows.Scan(
			&application.ID, &application.ApplicationNo, &application.StudentName,
			&application.StudentCode, &application.SchoolName, &application.DistrictName,
			&application.ChoiceNumber, &application.Status, &application.SubmittedAt,
		); err != nil {
			return nil, err
		}
		applications = append(applications, application)
	}
	return applications, rows.Err()
}

func (r *studentRepository) ListDepartmentAdminQuotas(ctx context.Context, departmentID uuid.UUID) ([]entity.DepartmentAdminQuota, error) {
	rows, err := r.db.Query(ctx, `
		SELECT q.id, e.id, e.exam_name, q.program_code, q.program_name,
		       q.allocated_seats, q.used_seats
		FROM admissions.department_quotas q
		JOIN admissions.entrance_exams e ON e.id = q.exam_id
		WHERE q.department_id = $1
		ORDER BY e.exam_date DESC NULLS LAST, q.program_name
	`, departmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	quotas := make([]entity.DepartmentAdminQuota, 0)
	for rows.Next() {
		var quota entity.DepartmentAdminQuota
		if err := rows.Scan(
			&quota.ID, &quota.ExamID, &quota.ExamName, &quota.ProgramCode,
			&quota.ProgramName, &quota.AllocatedSeats, &quota.UsedSeats,
		); err != nil {
			return nil, err
		}
		quotas = append(quotas, quota)
	}
	return quotas, rows.Err()
}

func (r *studentRepository) ListDepartmentAdminInspections(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminInspection, error) {
	rows, err := r.db.Query(ctx, `
		WITH scoped_programs AS (
			SELECT DISTINCT exam_id, program_code FROM admissions.department_quotas WHERE department_id = $1
		)
		SELECT i.id, s.school_name, e.exam_name, i.inspection_type, i.status,
		       i.scheduled_at, i.completed_at, i.findings
		FROM admissions.inspections i
		JOIN scoped_programs p ON p.exam_id = i.exam_id
		JOIN admissions.school_quotas q
		  ON q.school_id = i.school_id AND q.exam_id = p.exam_id AND q.program_code = p.program_code
		JOIN admissions.schools s ON s.id = i.school_id
		LEFT JOIN admissions.entrance_exams e ON e.id = i.exam_id
		ORDER BY i.scheduled_at DESC NULLS LAST, i.created_at DESC
	`, departmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	inspections := make([]entity.AdminInspection, 0)
	for rows.Next() {
		var inspection entity.AdminInspection
		if err := rows.Scan(
			&inspection.ID, &inspection.SchoolName, &inspection.ExamName,
			&inspection.InspectionType, &inspection.Status, &inspection.ScheduledAt,
			&inspection.CompletedAt, &inspection.Findings,
		); err != nil {
			return nil, err
		}
		inspections = append(inspections, inspection)
	}
	return inspections, rows.Err()
}

func (r *studentRepository) ListDepartmentAdminReports(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminReport, error) {
	return listAdminReports(ctx, r.db, `parameters->>'department_id' = $1`, departmentID.String())
}

func (r *studentRepository) ListDepartmentAdminAssignments(ctx context.Context, departmentID uuid.UUID) ([]entity.AdminAccountAssignment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT account_id, role_code,
		       (is_active AND (expires_at IS NULL OR expires_at > NOW()))
		FROM admissions.local_account_assignments
		WHERE department_id = $1 AND role_code = 'department_admin'
		ORDER BY role_code, account_id
	`, departmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	assignments := make([]entity.AdminAccountAssignment, 0)
	for rows.Next() {
		var assignment entity.AdminAccountAssignment
		if err := rows.Scan(&assignment.AccountID, &assignment.RoleCode, &assignment.IsActive); err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	return assignments, rows.Err()
}

func listAdminAssignments(ctx context.Context, db postgresql.Queryer, query string) ([]entity.AdminAccountAssignment, error) {
	rows, err := db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	assignments := make([]entity.AdminAccountAssignment, 0)
	for rows.Next() {
		var assignment entity.AdminAccountAssignment
		if err := rows.Scan(&assignment.AccountID, &assignment.RoleCode, &assignment.IsActive); err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	return assignments, rows.Err()
}

func listAdminReports(ctx context.Context, db postgresql.Queryer, scope string, args ...any) ([]entity.AdminReport, error) {
	rows, err := db.Query(ctx, `
		SELECT id, report_type, COALESCE(parameters->>'report_name', report_type),
		       COALESCE(parameters->>'period', ''), status, created_at, completed_at
		FROM admissions.report_runs
		WHERE `+scope+`
		ORDER BY created_at DESC
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	reports := make([]entity.AdminReport, 0)
	for rows.Next() {
		var report entity.AdminReport
		if err := rows.Scan(
			&report.ID, &report.ReportType, &report.ReportName, &report.Period,
			&report.Status, &report.CreatedAt, &report.CompletedAt,
		); err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, rows.Err()
}
