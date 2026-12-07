package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/usecase/management_admin_usecase"
)

type managementAdminUseCaseStub struct {
	management_admin_usecase.ManagementAdminUseCase
}

func (managementAdminUseCaseStub) ValidateProvinceAdmin(context.Context, uuid.UUID) error {
	return nil
}

func (managementAdminUseCaseStub) GetDepartmentIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.New(), nil
}

func (managementAdminUseCaseStub) GetProvinceStats(context.Context) (*entity.ProvinceAdminStats, error) {
	return &entity.ProvinceAdminStats{Schools: 1}, nil
}

func (managementAdminUseCaseStub) GetDepartmentStats(context.Context, uuid.UUID) (*entity.DepartmentAdminStats, error) {
	return &entity.DepartmentAdminStats{Schools: 1}, nil
}

func TestManagementAdminRoutesRequireMatchingRole(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterManagementAdminRoutes(api, handlers.NewManagementAdminHandler(managementAdminUseCaseStub{}))

	for _, test := range []struct {
		path       string
		role       string
		wantStatus int
	}{
		{path: "/api/v1/province-admin/dashboard", role: "province_admin", wantStatus: http.StatusOK},
		{path: "/api/v1/province-admin/dashboard", role: "department_admin", wantStatus: http.StatusForbidden},
		{path: "/api/v1/department-admin/dashboard", role: "department_admin", wantStatus: http.StatusOK},
		{path: "/api/v1/department-admin/dashboard", role: "province_admin", wantStatus: http.StatusForbidden},
	} {
		t.Run(test.path+"/"+test.role, func(t *testing.T) {
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"sub":           uuid.New().String(),
				"province_code": "HN",
				"roles": []map[string]string{{
					"role_code":     test.role,
					"scope":         "province",
					"province_code": "HN",
				}},
			})
			tokenString, err := token.SignedString([]byte("test-secret"))
			if err != nil {
				t.Fatal(err)
			}
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+tokenString)
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
		})
	}
}

func TestManagementAdminRouteRejectsRoleFromAnotherProvince(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterManagementAdminRoutes(api, handlers.NewManagementAdminHandler(managementAdminUseCaseStub{}))

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":           uuid.New().String(),
		"province_code": "HCM",
		"roles": []map[string]string{{
			"role_code":     "province_admin",
			"scope":         "province",
			"province_code": "HN",
		}},
	})
	tokenString, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/province-admin/dashboard", nil)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+tokenString)
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}
