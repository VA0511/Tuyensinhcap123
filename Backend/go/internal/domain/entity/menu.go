package entity

// MenuItem is an entry of a role's menu (core.menu_items).
type MenuItem struct {
	RoleCode string `json:"role_code"`
	Key      string `json:"key"`
	Label    string `json:"label"`
	Path     string `json:"path"`
	Icon     string `json:"icon,omitempty"`
	// PermissionCode, when set, is required to see the item.
	PermissionCode *string `json:"-"`
}
