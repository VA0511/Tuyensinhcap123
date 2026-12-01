package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/tuyensinhcap123/backend/internal/domain/entity"
)

var (
	ErrDistrictAdminNotFound  = errors.New("district admin assignment not found")
	ErrAmbiguousDistrictAdmin = errors.New("account is assigned to multiple districts")
)

func (r *studentRepository) GetDistrictIDForAccount(ctx context.Context, accountID uuid.UUID) (uuid.UUID, error) {
	rows, err := r.db.Query(ctx, `
		SELECT assignment.district_id
		FROM admissions.local_account_assignments assignment
		JOIN admissions.districts district
		  ON district.id = assignment.district_id AND district.is_active = TRUE
		WHERE assignment.account_id = $1 AND assignment.role_code = 'district_admin'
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
		return uuid.Nil, ErrDistrictAdminNotFound
	}
	var districtID uuid.UUID
	if err := rows.Scan(&districtID); err != nil {
		return uuid.Nil, err
	}
	if rows.Next() {
		return uuid.Nil, ErrAmbiguousDistrictAdmin
	}
	if err := rows.Err(); err != nil {
		return uuid.Nil, err
	}
	return districtID, nil
}

func (r *studentRepository) GetDistrictDashboardStats(ctx context.Context, districtID uuid.UUID) (*entity.DistrictDashboardStats, error) {
	stats := new(entity.DistrictDashboardStats)
	err := r.db.QueryRow(ctx, `
		SELECT
			(SELECT district_name FROM admissions.districts WHERE id = $1),
			(SELECT COUNT(*) FROM admissions.schools s WHERE s.district_id = $1),
			(SELECT COUNT(*) FROM admissions.schools s WHERE s.district_id = $1 AND s.is_active = TRUE),
			(SELECT COUNT(DISTINCT a.id)
			 FROM admissions.applications a
			 JOIN admissions.application_choices c ON c.application_id = a.id
			 JOIN admissions.schools s ON s.id = c.school_id
			 WHERE s.district_id = $1 AND a.status NOT IN ('draft', 'withdrawn')),
			(SELECT COUNT(DISTINCT a.id)
			 FROM admissions.applications a
			 JOIN admissions.application_choices c ON c.application_id = a.id
			 JOIN admissions.schools s ON s.id = c.school_id
			 WHERE s.district_id = $1 AND a.status IN ('submitted', 'under_review')),
			(SELECT COUNT(DISTINCT a.id)
			 FROM admissions.applications a
			 JOIN admissions.application_choices c ON c.application_id = a.id
			 JOIN admissions.schools s ON s.id = c.school_id
			 WHERE s.district_id = $1 AND a.status = 'approved'),
			(SELECT COALESCE(SUM(q.allocated_seats), 0)
			 FROM admissions.school_quotas q
			 JOIN admissions.schools s ON s.id = q.school_id
			 WHERE s.district_id = $1),
			(SELECT COUNT(DISTINCT assignment.account_id)
			 FROM admissions.local_account_assignments assignment
			 WHERE assignment.is_active = TRUE
			   AND assignment.role_code IN ('district_admin', 'school_admin')
			   AND (assignment.expires_at IS NULL OR assignment.expires_at > NOW())
			   AND (assignment.district_id = $1 OR assignment.school_id IN (
			       SELECT id FROM admissions.schools WHERE district_id = $1
			   )))
	`, districtID).Scan(
		&stats.DistrictName, &stats.TotalSchools, &stats.ActiveSchools, &stats.TotalApplications,
		&stats.PendingApplications, &stats.ApprovedApplications, &stats.TotalQuota,
		&stats.TotalAccounts,
	)
	if err != nil {
		return nil, err
	}
	return stats, nil
}

func (r *studentRepository) ListDistrictSchools(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictSchool, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.school_code, s.school_name, s.school_type,
		       d.district_name, COALESCE(s.address, ''), COALESCE(s.contact_email, ''),
		       COALESCE(s.phone, ''), s.is_active, COALESCE(applications.application_count, 0),
		       COALESCE(quotas.allocated_seats, 0), COALESCE(quotas.used_seats, 0)
		FROM admissions.schools s
		JOIN admissions.districts d ON d.id = s.district_id
		LEFT JOIN LATERAL (
			SELECT COUNT(DISTINCT a.id) AS application_count
			FROM admissions.application_choices c
			JOIN admissions.applications a ON a.id = c.application_id
			WHERE c.school_id = s.id AND a.status NOT IN ('draft', 'withdrawn')
		) applications ON TRUE
		LEFT JOIN LATERAL (
			SELECT SUM(q.allocated_seats) AS allocated_seats, SUM(q.used_seats) AS used_seats
			FROM admissions.school_quotas q WHERE q.school_id = s.id
		) quotas ON TRUE
		WHERE s.district_id = $1
		ORDER BY s.school_name
	`, districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	schools := make([]entity.DistrictSchool, 0)
	for rows.Next() {
		var school entity.DistrictSchool
		if err := rows.Scan(
			&school.ID, &school.Code, &school.Name, &school.Type, &school.DistrictName,
			&school.Address, &school.Email, &school.Phone, &school.IsActive,
			&school.ApplicationCount, &school.AllocatedSeats, &school.UsedSeats,
		); err != nil {
			return nil, err
		}
		schools = append(schools, school)
	}
	return schools, rows.Err()
}

func (r *studentRepository) ListDistrictExams(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictExam, error) {
	rows, err := r.db.Query(ctx, `
		SELECT e.id, e.exam_code, e.exam_name, e.exam_date, e.status,
		       COALESCE(applications.application_count, 0),
		       COALESCE(quotas.allocated_seats, 0), COALESCE(quotas.used_seats, 0)
		FROM admissions.entrance_exams e
		JOIN LATERAL (
			SELECT SUM(q.allocated_seats) AS allocated_seats, SUM(q.used_seats) AS used_seats
			FROM admissions.school_quotas q
			JOIN admissions.schools s ON s.id = q.school_id
			WHERE q.exam_id = e.id AND s.district_id = $1
		) quotas ON quotas.allocated_seats IS NOT NULL
		LEFT JOIN LATERAL (
			SELECT COUNT(DISTINCT a.id) AS application_count
			FROM admissions.applications a
			JOIN admissions.application_choices c ON c.application_id = a.id
			JOIN admissions.schools s ON s.id = c.school_id
			WHERE a.exam_id = e.id AND s.district_id = $1 AND a.status NOT IN ('draft', 'withdrawn')
		) applications ON TRUE
		ORDER BY e.exam_date DESC NULLS LAST, e.created_at DESC
	`, districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	exams := make([]entity.DistrictExam, 0)
	for rows.Next() {
		var exam entity.DistrictExam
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

func (r *studentRepository) ListDistrictApplications(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictApplication, error) {
	rows, err := r.db.Query(ctx, `
		SELECT a.id, a.application_no, CONCAT_WS(' ', st.last_name, st.first_name),
		       st.student_code, st.date_of_birth, s.school_name, c.choice_number,
		       a.status, a.submitted_at
		FROM admissions.applications a
		JOIN admissions.students st ON st.id = a.student_id
		JOIN admissions.application_choices c ON c.application_id = a.id
		JOIN admissions.schools s ON s.id = c.school_id
		WHERE s.district_id = $1 AND a.status NOT IN ('draft', 'withdrawn')
		ORDER BY a.created_at DESC, c.choice_number
	`, districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	applications := make([]entity.DistrictApplication, 0)
	for rows.Next() {
		var application entity.DistrictApplication
		if err := rows.Scan(
			&application.ID, &application.ApplicationNo, &application.StudentName,
			&application.StudentCode, &application.DateOfBirth, &application.SchoolName,
			&application.Wish, &application.Status, &application.SubmittedAt,
		); err != nil {
			return nil, err
		}
		applications = append(applications, application)
	}
	return applications, rows.Err()
}

func (r *studentRepository) ListDistrictAccountAssignments(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictAccountAssignment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT assignment.account_id, assignment.role_code,
		       (assignment.is_active AND (assignment.expires_at IS NULL OR assignment.expires_at > NOW()))
		FROM admissions.local_account_assignments assignment
		WHERE assignment.role_code IN ('district_admin', 'school_admin')
		  AND (assignment.district_id = $1
		       OR assignment.school_id IN (SELECT id FROM admissions.schools WHERE district_id = $1))
		ORDER BY assignment.role_code, assignment.account_id
	`, districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	assignments := make([]entity.DistrictAccountAssignment, 0)
	for rows.Next() {
		var assignment entity.DistrictAccountAssignment
		if err := rows.Scan(&assignment.AccountID, &assignment.RoleCode, &assignment.IsActive); err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	return assignments, rows.Err()
}

func (r *studentRepository) ListDistrictReports(ctx context.Context, districtID uuid.UUID) ([]entity.DistrictReport, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, report_type, COALESCE(parameters->>'report_name', report_type),
		       COALESCE(parameters->>'period', ''), COALESCE(parameters->>'requested_by', ''),
		       status, created_at, completed_at
		FROM admissions.report_runs
		WHERE parameters->>'district_id' = $1
		ORDER BY created_at DESC
	`, districtID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	reports := make([]entity.DistrictReport, 0)
	for rows.Next() {
		var report entity.DistrictReport
		if err := rows.Scan(
			&report.ID, &report.ReportType, &report.ReportName, &report.Period,
			&report.RequestedBy, &report.Status, &report.CreatedAt, &report.CompletedAt,
		); err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}
	return reports, rows.Err()
}
