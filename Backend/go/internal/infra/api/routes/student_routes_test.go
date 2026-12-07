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
	"github.com/tuyensinhcap123/backend/internal/usecase/school_admin_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/student_usecase"
)

type studentUseCaseStub struct {
	student_usecase.StudentUseCase
}

func (studentUseCaseStub) GetProfile(context.Context, uuid.UUID) (*entity.StudentProfile, error) {
	return &entity.StudentProfile{StudentCode: "student-1"}, nil
}

type schoolAdminUseCaseStub struct {
	school_admin_usecase.SchoolAdminUseCase
}

func (schoolAdminUseCaseStub) GetSchoolIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.New(), nil
}

func (schoolAdminUseCaseStub) GetDashboardStats(context.Context, uuid.UUID) (*entity.SchoolDashboardStats, error) {
	return &entity.SchoolDashboardStats{}, nil
}

func TestStudentRoutesRequireStudentRole(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterStudentRoutes(api, handlers.NewStudentHandler(studentUseCaseStub{}))

	for _, test := range []struct {
		name       string
		role       string
		wantStatus int
	}{
		{name: "student can read own profile", role: "student", wantStatus: http.StatusOK},
		{name: "parent cannot use student routes", role: "parent", wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			accountID := uuid.New()
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"sub":           accountID.String(),
				"username":      "test",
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

			request := httptest.NewRequest(http.MethodGet, "/api/v1/students/profile", nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+tokenString)
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
		})
	}
}

func TestSchoolAdminRoutesRequireSchoolAdminRole(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterSchoolAdminRoutes(api, handlers.NewSchoolAdminHandler(schoolAdminUseCaseStub{}))

	for _, test := range []struct {
		role       string
		wantStatus int
	}{
		{role: "school_admin", wantStatus: http.StatusOK},
		{role: "student", wantStatus: http.StatusForbidden},
	} {
		t.Run(test.role, func(t *testing.T) {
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
