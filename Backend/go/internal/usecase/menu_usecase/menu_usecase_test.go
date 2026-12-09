package menu_usecase

import (
	"context"
	"sort"
	"testing"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
)

type menuRepoStub struct{ requested []string }

func permission(code string) *string { return &code }

var catalog = []entity.MenuItem{
	{RoleCode: "province_admin", Key: "dashboard"},
	{RoleCode: "province_admin", Key: "users", PermissionCode: permission("account.manage")},
	{RoleCode: "province_admin", Key: "system", PermissionCode: permission("system.manage")},
	{RoleCode: "system_admin", Key: "dashboard"},
	{RoleCode: "system_admin", Key: "nodes", PermissionCode: permission("system.manage")},
	{RoleCode: "teacher", Key: "dashboard"},
	{RoleCode: "student", Key: "dashboard"},
}

func (r *menuRepoStub) ListMenuItems(_ context.Context, roleCodes []string) ([]entity.MenuItem, error) {
	r.requested = append([]string(nil), roleCodes...)
	sort.Strings(r.requested)
	wanted := map[string]bool{}
	for _, code := range roleCodes {
		wanted[code] = true
	}
	items := []entity.MenuItem{}
	for _, item := range catalog {
		if wanted[item.RoleCode] {
			items = append(items, item)
		}
	}
	return items, nil
}

func keys(items []entity.MenuItem) []string {
	out := []string{}
	for _, item := range items {
		out = append(out, item.RoleCode+"/"+item.Key)
	}
	return out
}

func TestMenuFollowsActiveRolesAndPermissions(t *testing.T) {
	for _, test := range []struct {
		name    string
		session Session
		want    []string
	}{
		{
			name:    "province admin without account.manage",
			session: Session{ProvinceCode: "HN", Roles: []SessionRole{{RoleCode: "province_admin", Scope: "province", ProvinceCode: "HN"}}},
			want:    []string{"province_admin/dashboard"},
		},
		{
			name: "province admin with account.manage",
			session: Session{ProvinceCode: "HN", Permissions: []string{"account.manage"},
				Roles: []SessionRole{{RoleCode: "province_admin", Scope: "province", ProvinceCode: "hn"}}},
			want: []string{"province_admin/dashboard", "province_admin/users"},
		},
		{
			name: "roles of another province are inactive",
			session: Session{ProvinceCode: "HN", Roles: []SessionRole{
				{RoleCode: "teacher", Scope: "province", ProvinceCode: "HN"},
				{RoleCode: "province_admin", Scope: "province", ProvinceCode: "HCM"},
			}},
			want: []string{"teacher/dashboard"},
		},
		{
			name:    "system admin at the gateway",
			session: Session{Permissions: []string{"system.manage"}, Roles: []SessionRole{{RoleCode: "system_admin", Scope: "global"}}},
			want:    []string{"system_admin/dashboard", "system_admin/nodes"},
		},
		{
			name: "system admin working in a province gets the province menu",
			session: Session{ProvinceCode: "HCM", Permissions: []string{"system.manage"},
				Roles: []SessionRole{{RoleCode: "system_admin", Scope: "global"}}},
			want: []string{"province_admin/dashboard", "province_admin/system", "system_admin/dashboard", "system_admin/nodes"},
		},
		{
			name:    "shared student before choosing a province",
			session: Session{Roles: []SessionRole{{RoleCode: "student", Scope: "global"}}},
			want:    []string{"student/dashboard"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			items, err := New(&menuRepoStub{}).Menu(context.Background(), test.session)
			if err != nil {
				t.Fatal(err)
			}
			got := keys(items)
			sort.Strings(got)
			if len(got) != len(test.want) {
				t.Fatalf("menu = %v, want %v", got, test.want)
			}
			for i := range got {
				if got[i] != test.want[i] {
					t.Fatalf("menu = %v, want %v", got, test.want)
				}
			}
		})
	}
}
