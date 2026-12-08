package routes

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/management_admin_usecase"
)

type managementAdminUseCaseStub struct {
	management_admin_usecase.ManagementAdminUseCase
	validateProvinceAdminErr error
	departmentLookupErr      error
}

func (s managementAdminUseCaseStub) ValidateProvinceAdmin(context.Context, uuid.UUID) error {
	return s.validateProvinceAdminErr
}

func (s managementAdminUseCaseStub) GetDepartmentIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	if s.departmentLookupErr != nil {
		return uuid.Nil, s.departmentLookupErr
	}
	return uuid.New(), nil
}

func (managementAdminUseCaseStub) GetProvinceStats(context.Context) (*entity.ProvinceAdminStats, error) {
	return &entity.ProvinceAdminStats{Schools: 1}, nil
}

func (managementAdminUseCaseStub) ListProvinceUnits(context.Context) ([]entity.AdminUnit, error) {
	return []entity.AdminUnit{}, nil
}

func (managementAdminUseCaseStub) ListProvinceSchools(context.Context) ([]entity.AdminSchool, error) {
	return []entity.AdminSchool{}, nil
}

func (managementAdminUseCaseStub) ListProvinceExams(context.Context) ([]entity.AdminExam, error) {
	return []entity.AdminExam{}, nil
}

func (managementAdminUseCaseStub) ListProvinceApplications(context.Context) ([]entity.AdminApplication, error) {
	return []entity.AdminApplication{}, nil
}

func (managementAdminUseCaseStub) ListProvinceQuotas(context.Context) ([]entity.ProvinceAdminQuota, error) {
	return []entity.ProvinceAdminQuota{}, nil
}

func (managementAdminUseCaseStub) ListProvinceAccounts(context.Context) ([]entity.DistrictAccount, error) {
	return []entity.DistrictAccount{}, nil
}

func (managementAdminUseCaseStub) ListProvinceReports(context.Context) ([]entity.AdminReport, error) {
	return []entity.AdminReport{}, nil
}

func (managementAdminUseCaseStub) GetDepartmentStats(context.Context, uuid.UUID) (*entity.DepartmentAdminStats, error) {
	return &entity.DepartmentAdminStats{Schools: 1}, nil
}

func (managementAdminUseCaseStub) ListDepartmentSchools(context.Context, uuid.UUID) ([]entity.AdminSchool, error) {
	return []entity.AdminSchool{}, nil
}

func (managementAdminUseCaseStub) ListDepartmentApplications(context.Context, uuid.UUID) ([]entity.AdminApplication, error) {
	return []entity.AdminApplication{}, nil
}

func (managementAdminUseCaseStub) ListDepartmentQuotas(context.Context, uuid.UUID) ([]entity.DepartmentAdminQuota, error) {
	return []entity.DepartmentAdminQuota{}, nil
}

func (managementAdminUseCaseStub) ListDepartmentInspections(context.Context, uuid.UUID) ([]entity.AdminInspection, error) {
	return []entity.AdminInspection{}, nil
}

func (managementAdminUseCaseStub) ListDepartmentAccounts(context.Context, uuid.UUID) ([]entity.DistrictAccount, error) {
	return []entity.DistrictAccount{}, nil
}

func (managementAdminUseCaseStub) ListDepartmentReports(context.Context, uuid.UUID) ([]entity.AdminReport, error) {
	return []entity.AdminReport{}, nil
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

func TestProvinceAdminRoutesCoverAllReadEndpoints(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	paths := []string{
		"/api/v1/province-admin/dashboard",
		"/api/v1/province-admin/units",
		"/api/v1/province-admin/schools",
		"/api/v1/province-admin/exams",
		"/api/v1/province-admin/applications",
		"/api/v1/province-admin/quotas",
		"/api/v1/province-admin/accounts",
		"/api/v1/province-admin/reports",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			for _, test := range []struct {
				name       string
				token      string
				wantStatus int
			}{
				{name: "province admin", token: managementAdminTestToken(t, "province_admin", "HN", "HN"), wantStatus: http.StatusOK},
				{name: "wrong role", token: managementAdminTestToken(t, "department_admin", "HN", "HN"), wantStatus: http.StatusForbidden},
				{name: "wrong province", token: managementAdminTestToken(t, "province_admin", "HCM", "HN"), wantStatus: http.StatusForbidden},
				{name: "unauthenticated", wantStatus: http.StatusUnauthorized},
			} {
				t.Run(test.name, func(t *testing.T) {
					recorder := serveManagementAdminRequest(path, test.token, managementAdminUseCaseStub{})
					if recorder.Code != test.wantStatus {
						t.Fatalf("status = %d, want %d; body=%q", recorder.Code, test.wantStatus, recorder.Body.String())
					}
					if test.wantStatus == http.StatusOK {
						var body any
						if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
							t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
						}
					}
				})
			}
		})
	}
}

func TestProvinceAdminRoutesStopAfterAssignmentErrors(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	paths := []string{
		"/api/v1/province-admin/dashboard",
		"/api/v1/province-admin/units",
		"/api/v1/province-admin/schools",
		"/api/v1/province-admin/exams",
		"/api/v1/province-admin/applications",
		"/api/v1/province-admin/quotas",
		"/api/v1/province-admin/accounts",
		"/api/v1/province-admin/reports",
	}

	for _, path := range paths {
		for _, test := range []struct {
			name       string
			assignment error
			wantStatus int
			wantError  string
		}{
			{name: "missing assignment", assignment: repository.ErrProvinceAdminNotFound, wantStatus: http.StatusForbidden, wantError: "province_assignment_missing"},
			{name: "ambiguous assignment", assignment: repository.ErrAmbiguousProvinceAdmin, wantStatus: http.StatusConflict, wantError: "multiple_province_assignments"},
			{name: "assignment lookup failure", assignment: errors.New("province database unavailable"), wantStatus: http.StatusInternalServerError, wantError: "internal_error"},
		} {
			t.Run(path+"/"+test.name, func(t *testing.T) {
				stub := managementAdminUseCaseStub{validateProvinceAdminErr: test.assignment}
				recorder := serveManagementAdminRequest(path, managementAdminTestToken(t, "province_admin", "HN", "HN"), stub)
				if recorder.Code != test.wantStatus {
					t.Fatalf("status = %d, want %d; body=%q", recorder.Code, test.wantStatus, recorder.Body.String())
				}

				var body map[string]string
				if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
				}
				if body["error"] != test.wantError {
					t.Fatalf("error = %q, want %q", body["error"], test.wantError)
				}
			})
		}
	}
}

func TestDepartmentAdminRoutesCoverAllReadEndpoints(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	paths := []string{
		"/api/v1/department-admin/dashboard",
		"/api/v1/department-admin/schools",
		"/api/v1/department-admin/applications",
		"/api/v1/department-admin/quotas",
		"/api/v1/department-admin/inspections",
		"/api/v1/department-admin/accounts",
		"/api/v1/department-admin/reports",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			for _, test := range []struct {
				name       string
				token      string
				wantStatus int
			}{
				{name: "department admin", token: managementAdminTestToken(t, "department_admin", "HN", "HN"), wantStatus: http.StatusOK},
				{name: "wrong role", token: managementAdminTestToken(t, "province_admin", "HN", "HN"), wantStatus: http.StatusForbidden},
				{name: "wrong province", token: managementAdminTestToken(t, "department_admin", "HCM", "HN"), wantStatus: http.StatusForbidden},
				{name: "unauthenticated", wantStatus: http.StatusUnauthorized},
			} {
				t.Run(test.name, func(t *testing.T) {
					recorder := serveManagementAdminRequest(path, test.token, managementAdminUseCaseStub{})
					if recorder.Code != test.wantStatus {
						t.Fatalf("status = %d, want %d; body=%q", recorder.Code, test.wantStatus, recorder.Body.String())
					}
					if test.wantStatus == http.StatusOK {
						var body any
						if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
							t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
						}
					}
				})
			}
		})
	}
}

func TestDepartmentAdminRoutesStopAfterAssignmentErrors(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	paths := []string{
		"/api/v1/department-admin/dashboard",
		"/api/v1/department-admin/schools",
		"/api/v1/department-admin/applications",
		"/api/v1/department-admin/quotas",
		"/api/v1/department-admin/inspections",
		"/api/v1/department-admin/accounts",
		"/api/v1/department-admin/reports",
	}

	for _, path := range paths {
		for _, test := range []struct {
			name       string
			assignment error
			wantStatus int
			wantError  string
		}{
			{name: "missing assignment", assignment: repository.ErrDepartmentAdminNotFound, wantStatus: http.StatusForbidden, wantError: "department_assignment_missing"},
			{name: "ambiguous assignment", assignment: repository.ErrAmbiguousDepartmentAdmin, wantStatus: http.StatusConflict, wantError: "multiple_department_assignments"},
			{name: "assignment lookup failure", assignment: errors.New("province database unavailable"), wantStatus: http.StatusInternalServerError, wantError: "internal_error"},
		} {
			t.Run(path+"/"+test.name, func(t *testing.T) {
				stub := managementAdminUseCaseStub{departmentLookupErr: test.assignment}
				recorder := serveManagementAdminRequest(path, managementAdminTestToken(t, "department_admin", "HN", "HN"), stub)
				if recorder.Code != test.wantStatus {
					t.Fatalf("status = %d, want %d; body=%q", recorder.Code, test.wantStatus, recorder.Body.String())
				}

				var body map[string]string
				if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
					t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
				}
				if body["error"] != test.wantError {
					t.Fatalf("error = %q, want %q", body["error"], test.wantError)
				}
			})
		}
	}
}

func managementAdminTestToken(t *testing.T, role, provinceCode, assignedProvinceCode string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":           uuid.New().String(),
		"province_code": provinceCode,
		"roles": []map[string]string{{
			"role_code":     role,
			"scope":         "province",
			"province_code": assignedProvinceCode,
		}},
	})
	tokenString, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return tokenString
}

func serveManagementAdminRequest(path, token string, stub managementAdminUseCaseStub) *httptest.ResponseRecorder {
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterManagementAdminRoutes(api, handlers.NewManagementAdminHandler(stub))

	request := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, request)
	return recorder
}
