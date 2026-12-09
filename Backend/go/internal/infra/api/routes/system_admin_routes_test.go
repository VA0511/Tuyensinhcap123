package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/system_admin_usecase"
)

type systemAdminUseCaseStub struct {
	system_admin_usecase.SystemAdminUseCase
	saveRouteErr error
	savedRoute   *system_admin_usecase.RouteInput
}

func (*systemAdminUseCaseStub) GetOverview(context.Context) (*entity.SystemOverview, error) {
	return &entity.SystemOverview{ProvinceCount: 2}, nil
}

func (s *systemAdminUseCaseStub) SaveRoute(_ context.Context, input system_admin_usecase.RouteInput) error {
	s.savedRoute = &input
	return s.saveRouteErr
}

// allPermissions is what the seeded system administrator receives.
var allPermissions = []string{
	"system.manage", "database.route.manage", "account.manage", "role.manage",
	"school.manage", "exam.manage", "result.publish",
}

func systemAdminToken(t *testing.T, provinceCode string, roles []map[string]any) string {
	t.Helper()
	return permissionToken(t, provinceCode, roles, allPermissions)
}

func permissionToken(t *testing.T, provinceCode string, roles []map[string]any, permissions []string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":           uuid.New().String(),
		"province_code": provinceCode,
		"roles":         roles,
		"permissions":   permissions,
	})
	tokenString, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return tokenString
}

func serveSystemAdminRequest(method, path, body, token string, stub *systemAdminUseCaseStub) *httptest.ResponseRecorder {
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterSystemAdminRoutes(api, handlers.NewSystemAdminHandler(stub))

	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	if token != "" {
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, request)
	return recorder
}

func TestSystemAdminRoutesRequireGlobalSystemAdmin(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	globalAdmin := []map[string]any{{"role_code": "system_admin", "scope": "global"}}

	for _, test := range []struct {
		name       string
		token      string
		wantStatus int
	}{
		{
			name:       "system admin without province",
			token:      systemAdminToken(t, "", globalAdmin),
			wantStatus: http.StatusOK,
		},
		{
			name:       "system admin signed in to a province",
			token:      systemAdminToken(t, "HN", globalAdmin),
			wantStatus: http.StatusOK,
		},
		{
			name: "province admin",
			token: systemAdminToken(t, "HN", []map[string]any{
				{"role_code": "province_admin", "scope": "province", "province_code": "HN"},
			}),
			wantStatus: http.StatusForbidden,
		},
		{
			name: "province-scoped system_admin claim",
			token: systemAdminToken(t, "HN", []map[string]any{
				{"role_code": "system_admin", "scope": "province", "province_code": "HN"},
			}),
			wantStatus: http.StatusForbidden,
		},
		{
			name: "non-admin token without province",
			token: systemAdminToken(t, "", []map[string]any{
				{"role_code": "province_admin", "scope": "province", "province_code": "HN"},
			}),
			wantStatus: http.StatusUnauthorized,
		},
		{name: "anonymous", token: "", wantStatus: http.StatusUnauthorized},
		{
			name:       "system admin token without permissions",
			token:      permissionToken(t, "", []map[string]any{{"role_code": "system_admin", "scope": "global"}}, nil),
			wantStatus: http.StatusForbidden,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			recorder := serveSystemAdminRequest(http.MethodGet, "/api/v1/system-admin/overview", "", test.token, &systemAdminUseCaseStub{})
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%q", recorder.Code, test.wantStatus, recorder.Body.String())
			}
		})
	}
}

func TestSystemAdminSaveRouteMapsErrors(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	token := systemAdminToken(t, "", []map[string]any{{"role_code": "system_admin", "scope": "global"}})

	for _, test := range []struct {
		name       string
		err        error
		wantStatus int
		wantError  string
	}{
		{name: "saved", err: nil, wantStatus: http.StatusOK},
		{name: "unknown reference", err: repository.ErrRouteReferenceMissing, wantStatus: http.StatusBadRequest, wantError: "route_reference_missing"},
		{name: "validation", err: &system_admin_usecase.ValidationError{Message: "bad"}, wantStatus: http.StatusBadRequest, wantError: "validation_error"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stub := &systemAdminUseCaseStub{saveRouteErr: test.err}
			recorder := serveSystemAdminRequest(http.MethodPut, "/api/v1/system-admin/routes",
				`{"province_code":"hn","year_code":"2026-2027","node_code":"NODE_01"}`, token, stub)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%q", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if stub.savedRoute == nil || !stub.savedRoute.IsActive || stub.savedRoute.NodeCode != "NODE_01" {
				t.Fatalf("route input = %+v, want active NODE_01 route", stub.savedRoute)
			}
			if test.wantError != "" {
				var body map[string]string
				if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
					t.Fatal(err)
				}
				if body["error"] != test.wantError {
					t.Fatalf("error = %q, want %q", body["error"], test.wantError)
				}
			}
		})
	}
}
