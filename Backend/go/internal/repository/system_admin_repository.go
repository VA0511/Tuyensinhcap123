package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
)

var (
	ErrManagedProvinceNotFound = errors.New("province not found")
	ErrManagedProvinceExists   = errors.New("province already exists")
	ErrDatabaseNodeNotFound    = errors.New("database node not found")
	ErrDatabaseNodeExists      = errors.New("database node already exists")
	ErrDatabaseNodeInUse       = errors.New("database node is used by a route")
	ErrAcademicYearNotFound    = errors.New("academic year not found")
	ErrAcademicYearExists      = errors.New("academic year already exists")
	ErrRouteNotFound           = errors.New("route not found")
	ErrRouteReferenceMissing   = errors.New("route references an unknown province, year or node")
)

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
	pgCheckViolation      = "23514"
)

// SystemAdminRepository manages gateway configuration in the central database.
type SystemAdminRepository interface {
	GetOverview(ctx context.Context) (*entity.SystemOverview, error)

	ListProvinces(ctx context.Context) ([]entity.ManagedProvince, error)
	CreateProvince(ctx context.Context, code, name string, isActive bool) error
	UpdateProvince(ctx context.Context, code, name string, isActive bool) error

	ListNodes(ctx context.Context) ([]entity.DatabaseNode, error)
	GetNode(ctx context.Context, code string) (*entity.DatabaseNode, error)
	CreateNode(ctx context.Context, node entity.DatabaseNode) error
	UpdateNode(ctx context.Context, node entity.DatabaseNode) error
	DeleteNode(ctx context.Context, code string) error

	ListAcademicYears(ctx context.Context) ([]entity.ManagedAcademicYear, error)
	CreateAcademicYear(ctx context.Context, year entity.ManagedAcademicYear) error
	SetCurrentAcademicYear(ctx context.Context, code string) error

	ListRoutes(ctx context.Context) ([]entity.ProvinceYearRoute, error)
	UpsertRoute(ctx context.Context, provinceCode, yearCode, nodeCode string, isActive bool) error
	DeleteRoute(ctx context.Context, provinceCode, yearCode string) error
}

type systemAdminRepository struct {
	db *pgxpool.Pool
}

func NewSystemAdminRepository(db *pgxpool.Pool) SystemAdminRepository {
	return &systemAdminRepository{db: db}
}

func (r *systemAdminRepository) GetOverview(ctx context.Context) (*entity.SystemOverview, error) {
	overview := entity.SystemOverview{UnroutedProvinces: []string{}}
	var currentYear *string
	err := r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM core.provinces),
			(SELECT COUNT(*) FROM core.provinces WHERE is_active),
			(SELECT COUNT(*) FROM core.database_nodes),
			(SELECT COUNT(*) FROM core.database_nodes WHERE status = 'active'),
			(SELECT COUNT(*) FROM core.province_year_routes),
			(SELECT COUNT(*) FROM core.accounts),
			(SELECT COUNT(DISTINCT account_id) FROM core.account_roles
			  WHERE role_code = 'province_admin'
			    AND (expires_at IS NULL OR expires_at > NOW())),
			(SELECT year_code FROM core.academic_years WHERE is_current LIMIT 1)
	`).Scan(
		&overview.ProvinceCount, &overview.ActiveProvinceCount,
		&overview.NodeCount, &overview.ActiveNodeCount,
		&overview.RouteCount, &overview.AccountCount,
		&overview.ProvinceAdminCount, &currentYear,
	)
	if err != nil {
		return nil, err
	}
	if currentYear != nil {
		overview.CurrentYearCode = *currentYear
	}

	rows, err := r.db.Query(ctx, `
		SELECT province.province_name
		FROM core.provinces province
		WHERE province.is_active
		  AND NOT EXISTS (
			SELECT 1
			FROM core.province_year_routes route
			JOIN core.database_nodes node ON node.node_code = route.node_code
			JOIN core.academic_years ay ON ay.year_code = route.year_code
			WHERE route.province_code = province.province_code
			  AND route.is_active
			  AND node.status = 'active'
			  AND ay.is_current
		  )
		ORDER BY province.province_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		overview.UnroutedProvinces = append(overview.UnroutedProvinces, name)
	}
	return &overview, rows.Err()
}

func (r *systemAdminRepository) ListProvinces(ctx context.Context) ([]entity.ManagedProvince, error) {
	rows, err := r.db.Query(ctx, `
		SELECT province.province_code, province.province_name, province.is_active,
		       province.created_at, province.updated_at,
		       (SELECT COUNT(*) FROM core.province_year_routes route
		         WHERE route.province_code = province.province_code),
		       (SELECT route.node_code
		          FROM core.province_year_routes route
		          JOIN core.academic_years ay ON ay.year_code = route.year_code
		         WHERE route.province_code = province.province_code
		           AND route.is_active AND ay.is_current
		         LIMIT 1),
		       (SELECT COUNT(DISTINCT role.account_id) FROM core.account_roles role
		         WHERE role.province_code = province.province_code
		           AND role.role_code = 'province_admin'
		           AND (role.expires_at IS NULL OR role.expires_at > NOW())),
		       (SELECT COUNT(DISTINCT role.account_id) FROM core.account_roles role
		         WHERE role.province_code = province.province_code
		           AND (role.expires_at IS NULL OR role.expires_at > NOW()))
		FROM core.provinces province
		ORDER BY province.province_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	provinces := make([]entity.ManagedProvince, 0)
	for rows.Next() {
		var province entity.ManagedProvince
		if err := rows.Scan(
			&province.Code, &province.Name, &province.IsActive,
			&province.CreatedAt, &province.UpdatedAt,
			&province.RouteCount, &province.CurrentNode,
			&province.AdminCount, &province.AccountCount,
		); err != nil {
			return nil, err
		}
		provinces = append(provinces, province)
	}
	return provinces, rows.Err()
}

func (r *systemAdminRepository) CreateProvince(ctx context.Context, code, name string, isActive bool) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO core.provinces (province_code, province_name, is_active)
		VALUES ($1, $2, $3)
	`, code, name, isActive)
	if isPgError(err, pgUniqueViolation) {
		return ErrManagedProvinceExists
	}
	return err
}

func (r *systemAdminRepository) UpdateProvince(ctx context.Context, code, name string, isActive bool) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE core.provinces
		SET province_name = $2, is_active = $3, updated_at = NOW()
		WHERE province_code = $1
	`, code, name, isActive)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrManagedProvinceNotFound
	}
	return nil
}

const nodeColumns = `
	node.node_code, node.node_name, node.connection_env, node.status, node.description,
	node.created_at, node.updated_at,
	(SELECT COUNT(*) FROM core.province_year_routes route WHERE route.node_code = node.node_code)
`

func scanNode(row pgx.Row) (*entity.DatabaseNode, error) {
	var node entity.DatabaseNode
	err := row.Scan(
		&node.Code, &node.Name, &node.ConnectionEnv, &node.Status, &node.Description,
		&node.CreatedAt, &node.UpdatedAt, &node.RouteCount,
	)
	return &node, err
}

func (r *systemAdminRepository) ListNodes(ctx context.Context) ([]entity.DatabaseNode, error) {
	rows, err := r.db.Query(ctx, `SELECT `+nodeColumns+` FROM core.database_nodes node ORDER BY node.node_code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	nodes := make([]entity.DatabaseNode, 0)
	for rows.Next() {
		node, err := scanNode(rows)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, *node)
	}
	return nodes, rows.Err()
}

func (r *systemAdminRepository) GetNode(ctx context.Context, code string) (*entity.DatabaseNode, error) {
	node, err := scanNode(r.db.QueryRow(ctx,
		`SELECT `+nodeColumns+` FROM core.database_nodes node WHERE node.node_code = $1`, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDatabaseNodeNotFound
	}
	if err != nil {
		return nil, err
	}
	return node, nil
}

func (r *systemAdminRepository) CreateNode(ctx context.Context, node entity.DatabaseNode) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO core.database_nodes (node_code, node_name, connection_env, status, description)
		VALUES ($1, $2, $3, $4, $5)
	`, node.Code, node.Name, node.ConnectionEnv, node.Status, node.Description)
	if isPgError(err, pgUniqueViolation) {
		return ErrDatabaseNodeExists
	}
	return err
}

func (r *systemAdminRepository) UpdateNode(ctx context.Context, node entity.DatabaseNode) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE core.database_nodes
		SET node_name = $2, connection_env = $3, status = $4, description = $5, updated_at = NOW()
		WHERE node_code = $1
	`, node.Code, node.Name, node.ConnectionEnv, node.Status, node.Description)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrDatabaseNodeNotFound
	}
	return nil
}

func (r *systemAdminRepository) DeleteNode(ctx context.Context, code string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM core.database_nodes WHERE node_code = $1`, code)
	if isPgError(err, pgForeignKeyViolation) {
		return ErrDatabaseNodeInUse
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrDatabaseNodeNotFound
	}
	return nil
}

func (r *systemAdminRepository) ListAcademicYears(ctx context.Context) ([]entity.ManagedAcademicYear, error) {
	rows, err := r.db.Query(ctx, `
		SELECT ay.year_code, ay.display_name, ay.starts_on, ay.ends_on, ay.is_current,
		       (SELECT COUNT(*) FROM core.province_year_routes route WHERE route.year_code = ay.year_code)
		FROM core.academic_years ay
		ORDER BY ay.starts_on DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	years := make([]entity.ManagedAcademicYear, 0)
	for rows.Next() {
		var year entity.ManagedAcademicYear
		if err := rows.Scan(
			&year.Code, &year.DisplayName, &year.StartsOn, &year.EndsOn, &year.IsCurrent, &year.RouteCount,
		); err != nil {
			return nil, err
		}
		years = append(years, year)
	}
	return years, rows.Err()
}

func (r *systemAdminRepository) CreateAcademicYear(ctx context.Context, year entity.ManagedAcademicYear) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO core.academic_years (year_code, display_name, starts_on, ends_on, is_current)
		VALUES ($1, $2, $3, $4, FALSE)
	`, year.Code, year.DisplayName, dateOnly(year.StartsOn), dateOnly(year.EndsOn))
	if isPgError(err, pgUniqueViolation) {
		return ErrAcademicYearExists
	}
	return err
}

func (r *systemAdminRepository) SetCurrentAcademicYear(ctx context.Context, code string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM core.academic_years WHERE year_code = $1)`, code,
	).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrAcademicYearNotFound
	}
	// Clear the old flag first: a partial unique index allows only one current year.
	if _, err := tx.Exec(ctx, `
		UPDATE core.academic_years SET is_current = FALSE, updated_at = NOW()
		WHERE is_current AND year_code <> $1
	`, code); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE core.academic_years SET is_current = TRUE, updated_at = NOW()
		WHERE year_code = $1
	`, code); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *systemAdminRepository) ListRoutes(ctx context.Context) ([]entity.ProvinceYearRoute, error) {
	rows, err := r.db.Query(ctx, `
		SELECT route.province_code, province.province_name,
		       route.year_code, ay.display_name, ay.is_current,
		       route.node_code, node.node_name, node.status,
		       route.is_active, route.updated_at
		FROM core.province_year_routes route
		JOIN core.provinces province ON province.province_code = route.province_code
		JOIN core.academic_years ay ON ay.year_code = route.year_code
		JOIN core.database_nodes node ON node.node_code = route.node_code
		ORDER BY ay.starts_on DESC, province.province_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	routes := make([]entity.ProvinceYearRoute, 0)
	for rows.Next() {
		var route entity.ProvinceYearRoute
		if err := rows.Scan(
			&route.ProvinceCode, &route.ProvinceName,
			&route.YearCode, &route.YearName, &route.IsCurrent,
			&route.NodeCode, &route.NodeName, &route.NodeStatus,
			&route.IsActive, &route.UpdatedAt,
		); err != nil {
			return nil, err
		}
		routes = append(routes, route)
	}
	return routes, rows.Err()
}

func (r *systemAdminRepository) UpsertRoute(ctx context.Context, provinceCode, yearCode, nodeCode string, isActive bool) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO core.province_year_routes (province_code, year_code, node_code, is_active)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (province_code, year_code) DO UPDATE SET
			node_code = EXCLUDED.node_code,
			is_active = EXCLUDED.is_active,
			updated_at = NOW()
	`, provinceCode, yearCode, nodeCode, isActive)
	if isPgError(err, pgForeignKeyViolation) {
		return ErrRouteReferenceMissing
	}
	return err
}

func (r *systemAdminRepository) DeleteRoute(ctx context.Context, provinceCode, yearCode string) error {
	tag, err := r.db.Exec(ctx, `
		DELETE FROM core.province_year_routes WHERE province_code = $1 AND year_code = $2
	`, provinceCode, yearCode)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrRouteNotFound
	}
	return nil
}

func isPgError(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

func dateOnly(value time.Time) string {
	return value.Format(time.DateOnly)
}
