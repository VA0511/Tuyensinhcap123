package routes

import (
	"context"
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
	"github.com/tuyensinhcap123/backend/internal/usecase/school_admin_usecase"
)

// teacherRoutesUseCaseStub resolves the teacher's school and records which
// school the operations were asked for.
type teacherRoutesUseCaseStub struct {
	school_admin_usecase.SchoolAdminUseCase
	teacherSchool uuid.UUID
	assignmentErr error
	gotSchool     *uuid.UUID
}

func (u teacherRoutesUseCaseStub) GetSchoolIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	// A teacher's requests must never be scoped by a school-admin assignment.
	return uuid.Nil, repository.ErrSchoolAdminNotFound
}

func (u teacherRoutesUseCaseStub) GetTeacherSchoolIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	if u.assignmentErr != nil {
		return uuid.Nil, u.assignmentErr
	}
	return u.teacherSchool, nil
}

func (u teacherRoutesUseCaseStub) GetDashboardStats(_ context.Context, schoolID uuid.UUID) (*entity.SchoolDashboardStats, error) {
	*u.gotSchool = schoolID
	return &entity.SchoolDashboardStats{}, nil
}

func (u teacherRoutesUseCaseStub) ListApplications(_ context.Context, schoolID uuid.UUID, _ school_admin_usecase.ApplicationFilters) ([]entity.SchoolApplication, error) {
	*u.gotSchool = schoolID
	return []entity.SchoolApplication{}, nil
}

func (u teacherRoutesUseCaseStub) BulkUpdateApplicationStatus(_ context.Context, schoolID, _ uuid.UUID, ids []uuid.UUID, _ string, _ *string) (int, error) {
	*u.gotSchool = schoolID
	return len(ids), nil
}

func (u teacherRoutesUseCaseStub) ListReports(_ context.Context, schoolID uuid.UUID) ([]entity.SchoolReport, error) {
	*u.gotSchool = schoolID
	return []entity.SchoolReport{}, nil
}

func teacherToken(t *testing.T, role, province string, permissions ...string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":           uuid.New().String(),
		"province_code": "HN",
		"roles": []map[string]string{{
			"role_code":     role,
			"scope":         "province",
			"province_code": province,
		}},
		"permissions": permissions,
	})
	signed, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestTeacherRoutesUseTeacherSchoolAndPermissions(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	teacherPermissions := []string{"application.review", "class.manage", "report.view"}

	for _, test := range []struct {
		name        string
		method      string
		path        string
		body        string
		role        string
		province    string
		permissions []string
		wantStatus  int
	}{
		{name: "teacher dashboard", method: http.MethodGet, path: "/teacher/dashboard", role: "teacher", province: "HN", wantStatus: http.StatusOK},
		{name: "teacher lists applications", method: http.MethodGet, path: "/teacher/applications", role: "teacher", province: "HN", permissions: teacherPermissions, wantStatus: http.StatusOK},
		{name: "teacher reviews applications", method: http.MethodPost, path: "/teacher/applications/bulk-status",
			body: `{"application_ids":["` + uuid.NewString() + `"],"status":"approved"}`,
			role: "teacher", province: "HN", permissions: teacherPermissions, wantStatus: http.StatusOK},
		{name: "teacher views reports", method: http.MethodGet, path: "/teacher/reports", role: "teacher", province: "HN", permissions: teacherPermissions, wantStatus: http.StatusOK},
		{name: "applications need application.review", method: http.MethodGet, path: "/teacher/applications", role: "teacher", province: "HN", permissions: []string{"report.view"}, wantStatus: http.StatusForbidden},
		{name: "reports need report.view", method: http.MethodGet, path: "/teacher/reports", role: "teacher", province: "HN", permissions: []string{"application.review"}, wantStatus: http.StatusForbidden},
		{name: "school admin cannot use teacher routes", method: http.MethodGet, path: "/teacher/dashboard", role: "school_admin", province: "HN", permissions: teacherPermissions, wantStatus: http.StatusForbidden},
		{name: "student cannot use teacher routes", method: http.MethodGet, path: "/teacher/dashboard", role: "student", province: "HN", wantStatus: http.StatusForbidden},
		{name: "teacher from another province", method: http.MethodGet, path: "/teacher/dashboard", role: "teacher", province: "HCM", wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			schoolID := uuid.New()
			var gotSchool uuid.UUID
			e := echo.New()
			RegisterTeacherRoutes(e.Group("/api/v1"), handlers.NewTeacherHandler(teacherRoutesUseCaseStub{
				teacherSchool: schoolID, gotSchool: &gotSchool,
			}))

			request := httptest.NewRequest(test.method, "/api/v1"+test.path, strings.NewReader(test.body))
			request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+teacherToken(t, test.role, test.province, test.permissions...))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d (%s)", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantStatus == http.StatusOK && gotSchool != schoolID {
				t.Fatalf("school = %s, want the teacher's school %s", gotSchool, schoolID)
			}
		})
	}
}

func TestTeacherRoutesDoNotExposeSchoolAdministration(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	var gotSchool uuid.UUID
	e := echo.New()
	RegisterTeacherRoutes(e.Group("/api/v1"), handlers.NewTeacherHandler(teacherRoutesUseCaseStub{
		teacherSchool: uuid.New(), gotSchool: &gotSchool,
	}))
	token := teacherToken(t, "teacher", "HN", "application.review", "class.manage", "report.view")

	for _, route := range []struct{ method, path string }{
		{http.MethodPut, "/teacher/quotas/" + uuid.NewString() + "/GEN"},
		{http.MethodPost, "/teacher/classes/assign"},
		{http.MethodPost, "/teacher/announcements"},
		{http.MethodPut, "/teacher/settings"},
	} {
		request := httptest.NewRequest(route.method, "/api/v1"+route.path, strings.NewReader("{}"))
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		request.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
		recorder := httptest.NewRecorder()
		e.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusNotFound && recorder.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s: status = %d, want the route to be absent", route.method, route.path, recorder.Code)
		}
	}
}

func TestTeacherRouteRequiresActiveTeacherAssignment(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	var gotSchool uuid.UUID
	e := echo.New()
	RegisterTeacherRoutes(e.Group("/api/v1"), handlers.NewTeacherHandler(teacherRoutesUseCaseStub{
		assignmentErr: repository.ErrSchoolAdminNotFound, gotSchool: &gotSchool,
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/v1/teacher/dashboard", nil)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+teacherToken(t, "teacher", "HN"))
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusForbidden)
	}
}
