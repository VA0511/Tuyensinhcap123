package handlers

import (
	"log"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/infra/api/dto"
	"github.com/tuyensinhcap123/backend/internal/usecase/menu_usecase"
)

// MenuHandler returns the menu of the signed-in session (gateway catalog).
type MenuHandler struct {
	menu menu_usecase.UseCase
}

func NewMenuHandler(menu menu_usecase.UseCase) *MenuHandler {
	return &MenuHandler{menu: menu}
}

func (h *MenuHandler) Menu(c echo.Context) error {
	roles, _ := c.Get("roles").([]dto.RoleResponse)
	provinceCode, _ := c.Get("province_code").(string)
	permissions, _ := c.Get("permissions").([]string)
	session := menu_usecase.Session{ProvinceCode: provinceCode, Permissions: permissions}
	for _, role := range roles {
		sessionRole := menu_usecase.SessionRole{RoleCode: role.RoleCode, Scope: role.Scope}
		if role.ProvinceCode != nil {
			sessionRole.ProvinceCode = *role.ProvinceCode
		}
		session.Roles = append(session.Roles, sessionRole)
	}
	items, err := h.menu.Menu(c.Request().Context(), session)
	if err != nil {
		log.Printf("Unable to build the menu: %v", err)
		return c.JSON(http.StatusInternalServerError, dto.ErrorResponse{Error: "internal_error", Message: "Unable to load the menu"})
	}
	return c.JSON(http.StatusOK, items)
}
