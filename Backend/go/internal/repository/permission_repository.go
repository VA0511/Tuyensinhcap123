package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PermissionRepository reads the role -> permission matrix (core.role_permissions).
type PermissionRepository interface {
	ListRolePermissions(ctx context.Context, roleCodes []string) ([]string, error)
}

type permissionRepository struct {
	db *pgxpool.Pool
}

func NewPermissionRepository(db *pgxpool.Pool) PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) ListRolePermissions(ctx context.Context, roleCodes []string) ([]string, error) {
	permissions := make([]string, 0)
	if len(roleCodes) == 0 {
		return permissions, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT permission_code
		FROM core.role_permissions
		WHERE role_code = ANY($1)
		ORDER BY permission_code
	`, roleCodes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var permission string
		if err := rows.Scan(&permission); err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}
	return permissions, rows.Err()
}
