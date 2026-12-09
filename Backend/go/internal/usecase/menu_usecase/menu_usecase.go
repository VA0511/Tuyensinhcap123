// Package menu_usecase builds a session's menu from the gateway catalog: the
// items of the roles active in the session whose permission it holds.
package menu_usecase

import (
	"context"
	"strings"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

// SessionRole is a role of the signed-in account.
type SessionRole struct {
	RoleCode     string
	Scope        string
	ProvinceCode string
}

// Session is what the menu depends on: the account's roles, the session's
// province and the permissions granted in it.
type Session struct {
	Roles        []SessionRole
	ProvinceCode string
	Permissions  []string
}

type UseCase interface {
	Menu(ctx context.Context, session Session) ([]entity.MenuItem, error)
}

type useCase struct {
	repo repository.MenuRepository
}

func New(repo repository.MenuRepository) UseCase {
	return &useCase{repo: repo}
}

func (u *useCase) Menu(ctx context.Context, session Session) ([]entity.MenuItem, error) {
	active := map[string]bool{}
	for _, role := range session.Roles {
		if role.Scope == entity.RoleScopeGlobal ||
			(session.ProvinceCode != "" && strings.EqualFold(role.ProvinceCode, session.ProvinceCode)) {
			active[role.RoleCode] = true
		}
	}
	// A system administrator working in a province uses the province pages.
	if active[entity.RoleSystemAdmin] && session.ProvinceCode != "" {
		active[entity.RoleProvinceAdmin] = true
	}
	roleCodes := make([]string, 0, len(active))
	for code := range active {
		roleCodes = append(roleCodes, code)
	}

	items, err := u.repo.ListMenuItems(ctx, roleCodes)
	if err != nil {
		return nil, err
	}
	granted := make(map[string]bool, len(session.Permissions))
	for _, permission := range session.Permissions {
		granted[permission] = true
	}
	menu := make([]entity.MenuItem, 0, len(items))
	for _, item := range items {
		if item.PermissionCode == nil || granted[*item.PermissionCode] {
			menu = append(menu, item)
		}
	}
	return menu, nil
}
