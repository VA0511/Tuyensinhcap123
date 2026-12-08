package routes

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/district_admin_usecase"
)

type districtAdminUseCaseStub struct {
	district_admin_usecase.DistrictAdminUseCase
	districtID    uuid.UUID
	assignmentErr error
	receivedIDs   []uuid.UUID
}

func (u *districtAdminUseCaseStub) GetDistrictIDForAccount(_ context.Context, _ uuid.UUID) (uuid.UUID, error) {
	return u.districtID, u.assignmentErr
}

func (u *districtAdminUseCaseStub) GetDashboardStats(_ context.Context, districtID uuid.UUID) (*entity.DistrictDashboardStats, error) {
	u.receivedIDs = append(u.receivedIDs, districtID)
	return &entity.DistrictDashboardStats{TotalSchools: 1}, nil
}

func (u *districtAdminUseCaseStub) ListSchools(_ context.Context, districtID uuid.UUID) ([]entity.DistrictSchool, error) {
	u.receivedIDs = append(u.receivedIDs, districtID)
	return []entity.DistrictSchool{}, nil
}

func (u *districtAdminUseCaseStub) ListExams(_ context.Context, districtID uuid.UUID) ([]entity.DistrictExam, error) {
	u.receivedIDs = append(u.receivedIDs, districtID)
	return []entity.DistrictExam{}, nil
}

func (u *districtAdminUseCaseStub) ListApplications(_ context.Context, districtID uuid.UUID) ([]entity.DistrictApplication, error) {
	u.receivedIDs = append(u.receivedIDs, districtID)
	return []entity.DistrictApplication{}, nil
}

func (u *districtAdminUseCaseStub) ListAccounts(_ context.Context, districtID uuid.UUID) ([]entity.DistrictAccount, error) {
	u.receivedIDs = append(u.receivedIDs, districtID)
	return []entity.DistrictAccount{}, nil
}

func (u *districtAdminUseCaseStub) ListReports(_ context.Context, districtID uuid.UUID) ([]entity.DistrictReport, error) {
	u.receivedIDs = append(u.receivedIDs, districtID)
	return []entity.DistrictReport{}, nil
}

func TestDistrictAdminRoutesRequireMatchingRoleAndProvince(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	tests := []struct {
		name         string
		role         string
		roleProvince string
		wantStatus   int
	}{
		{name: "district admin", role: "district_admin", roleProvince: "HN", wantStatus: http.StatusOK},
		{name: "student", role: "student", roleProvince: "HN", wantStatus: http.StatusForbidden},
		{name: "school admin", role: "school_admin", roleProvince: "HN", wantStatus: http.StatusForbidden},
		{name: "district admin from another province", role: "district_admin", roleProvince: "HCM", wantStatus: http.StatusForbidden},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e := echo.New()
			useCase := &districtAdminUseCaseStub{districtID: uuid.New()}
			RegisterDistrictAdminRoutes(e.Group("/api/v1"), handlers.NewDistrictAdminHandler(useCase))

			request := httptest.NewRequest(http.MethodGet, "/api/v1/district-admin/dashboard", nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+districtAdminToken(t, uuid.New(), test.role, test.roleProvince))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
		})
	}
}

func TestDistrictAdminRoutesServeAllReadEndpointsWithinAssignment(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	districtID := uuid.New()
	useCase := &districtAdminUseCaseStub{districtID: districtID}
	e := echo.New()
	RegisterDistrictAdminRoutes(e.Group("/api/v1"), handlers.NewDistrictAdminHandler(useCase))

	for _, path := range []string{
		"/api/v1/district-admin/dashboard",
		"/api/v1/district-admin/schools",
		"/api/v1/district-admin/exams",
		"/api/v1/district-admin/applications",
		"/api/v1/district-admin/accounts",
		"/api/v1/district-admin/reports",
	} {
		t.Run(path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, path, nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+districtAdminToken(t, uuid.New(), "district_admin", "HN"))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusOK, recorder.Body.String())
			}
		})
	}

	if len(useCase.receivedIDs) != 6 {
		t.Fatalf("handlers made %d district-scoped calls, want 6", len(useCase.receivedIDs))
	}
	for _, gotID := range useCase.receivedIDs {
		if gotID != districtID {
			t.Errorf("handler used district ID %s, want assigned district %s", gotID, districtID)
		}
	}
}

func TestDistrictAdminRoutesRequireAnUnambiguousActiveAssignment(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	for _, test := range []struct {
		name       string
		assignment error
		wantStatus int
		wantError  string
	}{
		{name: "missing assignment", assignment: repository.ErrDistrictAdminNotFound, wantStatus: http.StatusForbidden, wantError: "district_assignment_missing"},
		{name: "ambiguous assignment", assignment: repository.ErrAmbiguousDistrictAdmin, wantStatus: http.StatusConflict, wantError: "multiple_district_assignments"},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := echo.New()
			useCase := &districtAdminUseCaseStub{assignmentErr: test.assignment}
			RegisterDistrictAdminRoutes(e.Group("/api/v1"), handlers.NewDistrictAdminHandler(useCase))

			request := httptest.NewRequest(http.MethodGet, "/api/v1/district-admin/schools", nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+districtAdminToken(t, uuid.New(), "district_admin", "HN"))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, test.wantStatus, recorder.Body.String())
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

func TestDistrictAdminRouteRequiresAuthentication(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	RegisterDistrictAdminRoutes(e.Group("/api/v1"), handlers.NewDistrictAdminHandler(&districtAdminUseCaseStub{}))

	request := httptest.NewRequest(http.MethodGet, "/api/v1/district-admin/dashboard", nil)
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func districtAdminToken(t *testing.T, accountID uuid.UUID, role, roleProvince string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":           accountID.String(),
		"province_code": "HN",
		"roles": []map[string]string{{
			"role_code":     role,
			"scope":         "province",
			"province_code": roleProvince,
		}},
	})
	tokenString, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return tokenString
}
