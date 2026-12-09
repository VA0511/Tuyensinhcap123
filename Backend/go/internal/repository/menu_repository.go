package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
)

// MenuRepository reads the menu catalog of the gateway.
type MenuRepository interface {
	// ListMenuItems returns the active items of the roles, by role and order.
	ListMenuItems(ctx context.Context, roleCodes []string) ([]entity.MenuItem, error)
}

type menuRepository struct {
	db *pgxpool.Pool
}

func NewMenuRepository(db *pgxpool.Pool) MenuRepository {
	return &menuRepository{db: db}
}

func (r *menuRepository) ListMenuItems(ctx context.Context, roleCodes []string) ([]entity.MenuItem, error) {
	items := make([]entity.MenuItem, 0)
	if len(roleCodes) == 0 {
		return items, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT role_code, item_key, label, path, COALESCE(icon, ''), permission_code
		FROM core.menu_items
		WHERE is_active = TRUE AND role_code = ANY($1)
		ORDER BY role_code, sort_order, item_key
	`, roleCodes)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var item entity.MenuItem
		if err := rows.Scan(&item.RoleCode, &item.Key, &item.Label, &item.Path, &item.Icon, &item.PermissionCode); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
