package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/postgresql"
)

var (
	ErrAssignmentExists = errors.New("account is already assigned to this unit")
	// ErrProvinceDatabaseUnavailable is returned when no node serves the province.
	ErrProvinceDatabaseUnavailable = postgresql.ErrProvinceDatabaseUnavailable
)

// AuditEntry is one row of core.audit_logs. A nil ActorAccountID (uuid.Nil)
// records an anonymous event such as a failed sign-in.
type AuditEntry struct {
	ActorAccountID uuid.UUID
	ProvinceCode   *string
	Action         string
	EntityType     string
	EntityID       string
	IPAddress      string
	Details        map[string]any
}

// UserManagementRepository holds the central-database operations used to
// manage accounts. Account creation and role assignment reuse AccountRepository.
type UserManagementRepository interface {
	CountActiveProvinceRole(ctx context.Context, roleCode, provinceCode string) (int, error)
	// ListProvinceRoleUsers lists accounts holding one of roles; an empty
	// provinceCode lists every province.
	ListProvinceRoleUsers(ctx context.Context, provinceCode string, roles []string) ([]entity.ManagedUser, error)
	SetAccountStatus(ctx context.Context, accountID uuid.UUID, status string) error
	DeleteAccount(ctx context.Context, accountID uuid.UUID) error
	WriteAuditLog(ctx context.Context, entry AuditEntry) error
}

type userManagementRepository struct {
	db *pgxpool.Pool
}

func NewUserManagementRepository(db *pgxpool.Pool) UserManagementRepository {
	return &userManagementRepository{db: db}
}

func (r *userManagementRepository) CountActiveProvinceRole(ctx context.Context, roleCode, provinceCode string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(DISTINCT role.account_id)
		FROM core.account_roles role
		JOIN core.accounts account ON account.id = role.account_id
		WHERE role.role_code = $1 AND role.province_code = $2
		  AND (role.expires_at IS NULL OR role.expires_at > NOW())
		  AND account.status IN ('active', 'pending')
	`, roleCode, provinceCode).Scan(&count)
	return count, err
}

func (r *userManagementRepository) ListProvinceRoleUsers(ctx context.Context, provinceCode string, roles []string) ([]entity.ManagedUser, error) {
	rows, err := r.db.Query(ctx, `
		SELECT account.id, account.username, account.display_name, account.email, account.phone,
		       account.status, account.created_at, account.last_login_at,
		       role.role_code, role.province_code, province.province_name
		FROM core.account_roles role
		JOIN core.accounts account ON account.id = role.account_id
		JOIN core.provinces province ON province.province_code = role.province_code
		WHERE role.scope = 'province'
		  AND role.role_code = ANY($1)
		  AND ($2 = '' OR role.province_code = $2)
		  AND (role.expires_at IS NULL OR role.expires_at > NOW())
		ORDER BY province.province_name, role.role_code, account.display_name
	`, roles, provinceCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]entity.ManagedUser, 0)
	for rows.Next() {
		var user entity.ManagedUser
		if err := rows.Scan(
			&user.ID, &user.Username, &user.DisplayName, &user.Email, &user.Phone,
			&user.Status, &user.CreatedAt, &user.LastLoginAt,
			&user.RoleCode, &user.ProvinceCode, &user.ProvinceName,
		); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *userManagementRepository) SetAccountStatus(ctx context.Context, accountID uuid.UUID, status string) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE core.accounts SET status = $2, updated_at = NOW() WHERE id = $1
	`, accountID, status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrAccountNotFound
	}
	return nil
}

// DeleteAccount removes an account and, by cascade, its roles and sessions.
// It is used only to roll back an account whose creation did not complete.
func (r *userManagementRepository) DeleteAccount(ctx context.Context, accountID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM core.accounts WHERE id = $1`, accountID)
	return err
}

func (r *userManagementRepository) WriteAuditLog(ctx context.Context, entry AuditEntry) error {
	details := entry.Details
	if details == nil {
		details = map[string]any{}
	}
	payload, err := json.Marshal(details)
	if err != nil {
		return err
	}
	var actor *uuid.UUID
	if entry.ActorAccountID != uuid.Nil {
		actor = &entry.ActorAccountID
	}
	var province *string
	if entry.ProvinceCode != nil && *entry.ProvinceCode != "" {
		province = entry.ProvinceCode
	}
	_, err = r.db.Exec(ctx, `
		INSERT INTO core.audit_logs
			(actor_account_id, province_code, action, entity_type, entity_id, ip_address, details)
		VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), NULLIF($6, '')::inet, $7::jsonb)
	`, actor, province, entry.Action, entry.EntityType, entry.EntityID, entry.IPAddress, string(payload))
	return err
}

// IsUniqueViolation reports whether err is a PostgreSQL unique violation on
// the named constraint or index (any constraint when name is empty).
func IsUniqueViolation(err error, name string) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != pgUniqueViolation {
		return false
	}
	return name == "" || pgErr.ConstraintName == name
}

// AccountAssignmentRepository writes and reads account-to-unit assignments in
// the province database selected by the request context.
type AccountAssignmentRepository interface {
	CreateAssignment(ctx context.Context, assignment entity.NewUnitAssignment) error
	ListAssignments(ctx context.Context, roles []string) ([]entity.UnitAssignment, error)
}

type accountAssignmentRepository struct {
	db postgresql.Queryer
}

func NewAccountAssignmentRepository(db postgresql.Queryer) AccountAssignmentRepository {
	return &accountAssignmentRepository{db: db}
}

func (r *accountAssignmentRepository) CreateAssignment(ctx context.Context, assignment entity.NewUnitAssignment) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO admissions.local_account_assignments
			(account_id, role_code, department_id, district_id, school_id)
		VALUES ($1, $2, $3, $4, $5)
	`, assignment.AccountID, assignment.RoleCode, assignment.DepartmentID, assignment.DistrictID, assignment.SchoolID)
	if IsUniqueViolation(err, "") {
		return ErrAssignmentExists
	}
	return err
}

func (r *accountAssignmentRepository) ListAssignments(ctx context.Context, roles []string) ([]entity.UnitAssignment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT assignment.account_id, assignment.role_code,
		       CASE
		           WHEN assignment.school_id IS NOT NULL THEN 'school'
		           WHEN assignment.district_id IS NOT NULL THEN 'district'
		           WHEN assignment.department_id IS NOT NULL THEN 'department'
		           ELSE 'province'
		       END,
		       COALESCE(assignment.school_id, assignment.district_id, assignment.department_id),
		       COALESCE(school.school_name, district.district_name, department.department_name, ''),
		       (assignment.is_active AND (assignment.expires_at IS NULL OR assignment.expires_at > NOW()))
		FROM admissions.local_account_assignments assignment
		LEFT JOIN admissions.schools school ON school.id = assignment.school_id
		LEFT JOIN admissions.districts district ON district.id = assignment.district_id
		LEFT JOIN admissions.departments department ON department.id = assignment.department_id
		WHERE assignment.role_code = ANY($1)
		ORDER BY assignment.assigned_at DESC
	`, roles)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assignments := make([]entity.UnitAssignment, 0)
	for rows.Next() {
		var assignment entity.UnitAssignment
		if err := rows.Scan(
			&assignment.AccountID, &assignment.RoleCode, &assignment.UnitType,
			&assignment.UnitID, &assignment.UnitName, &assignment.IsActive,
		); err != nil {
			return nil, err
		}
		assignments = append(assignments, assignment)
	}
	return assignments, rows.Err()
}
