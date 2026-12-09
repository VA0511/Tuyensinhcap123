package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/usecase/user_management_usecase"
)

type userManagementUseCaseStub struct {
	user_management_usecase.UserManagementUseCase
	actor *user_management_usecase.Actor
}

func (s *userManagementUseCaseStub) GetOptions(_ context.Context, actor user_management_usecase.Actor) (*entity.UserManagementOptions, error) {
	s.actor = &actor
	return &entity.UserManagementOptions{}, nil
}

func TestUserManagementRoutesRequireManagingRole(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")

	for _, test := range []struct {
		name          string
		province      string
		roles         []map[string]any
		wantStatus    int
		wantSystem    bool
		wantProvRoles int
	}{
		{name: "system admin", province: "", roles: []map[string]any{{"role_code": "system_admin", "scope": "global"}}, wantStatus: http.StatusOK, wantSystem: true},
		{name: "province admin", province: "HN", roles: []map[string]any{{"role_code": "province_admin", "scope": "province", "province_code": "HN"}}, wantStatus: http.StatusOK, wantProvRoles: 1},
		{name: "district admin", province: "HN", roles: []map[string]any{{"role_code": "district_admin", "scope": "province", "province_code": "HN"}}, wantStatus: http.StatusOK, wantProvRoles: 1},
		{name: "teacher", province: "HN", roles: []map[string]any{{"role_code": "teacher", "scope": "province", "province_code": "HN"}}, wantStatus: http.StatusForbidden},
		{name: "province admin of another province", province: "HCM", roles: []map[string]any{{"role_code": "province_admin", "scope": "province", "province_code": "HN"}}, wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			stub := &userManagementUseCaseStub{}
			e := echo.New()
			RegisterUserManagementRoutes(e.Group("/api/v1"), handlers.NewUserManagementHandler(stub))

			request := httptest.NewRequest(http.MethodGet, "/api/v1/users/options", nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+systemAdminToken(t, test.province, test.roles))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%q", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantStatus != http.StatusOK {
				return
			}
			if stub.actor.IsSystemAdmin != test.wantSystem || len(stub.actor.ProvinceRoles) != test.wantProvRoles {
				t.Fatalf("actor = %+v", stub.actor)
			}
		})
	}
}
