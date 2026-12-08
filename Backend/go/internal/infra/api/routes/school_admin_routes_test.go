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
	"github.com/tuyensinhcap123/backend/internal/repository"
	"github.com/tuyensinhcap123/backend/internal/usecase/school_admin_usecase"
)

type schoolAdminRoutesUseCaseStub struct {
	school_admin_usecase.SchoolAdminUseCase
	assignmentErr error
}

func (u schoolAdminRoutesUseCaseStub) GetSchoolIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	if u.assignmentErr != nil {
		return uuid.Nil, u.assignmentErr
	}
	return uuid.New(), nil
}

func (schoolAdminRoutesUseCaseStub) GetDashboardStats(context.Context, uuid.UUID) (*entity.SchoolDashboardStats, error) {
	return &entity.SchoolDashboardStats{}, nil
}

func TestSchoolAdminRoutesRequireMatchingRole(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterSchoolAdminRoutes(api, handlers.NewSchoolAdminHandler(schoolAdminRoutesUseCaseStub{}))

	for _, test := range []struct {
		name       string
		role       string
		province   string
		wantStatus int
	}{
		{name: "school admin", role: "school_admin", province: "HN", wantStatus: http.StatusOK},
		{name: "student", role: "student", province: "HN", wantStatus: http.StatusForbidden},
		{name: "district admin", role: "district_admin", province: "HN", wantStatus: http.StatusForbidden},
		{name: "school admin from another province", role: "school_admin", province: "HCM", wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"sub":           uuid.New().String(),
				"province_code": "HN",
				"roles": []map[string]string{{
					"role_code":     test.role,
					"scope":         "province",
					"province_code": test.province,
				}},
			})
			tokenString, err := token.SignedString([]byte("test-secret"))
			if err != nil {
				t.Fatal(err)
			}

			request := httptest.NewRequest(http.MethodGet, "/api/v1/school-admin/dashboard", nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+tokenString)
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
		})
	}
}

func TestSchoolAdminRouteRequiresActiveSchoolAssignment(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterSchoolAdminRoutes(api, handlers.NewSchoolAdminHandler(schoolAdminRoutesUseCaseStub{
		assignmentErr: repository.ErrSchoolAdminNotFound,
	}))

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":           uuid.New().String(),
		"province_code": "HN",
		"roles": []map[string]string{{
			"role_code":     "school_admin",
			"scope":         "province",
			"province_code": "HN",
		}},
	})
	tokenString, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/school-admin/dashboard", nil)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+tokenString)
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}
