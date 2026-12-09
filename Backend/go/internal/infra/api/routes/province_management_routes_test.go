package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/usecase/province_management_usecase"
)

type provinceManagementStub struct {
	province_management_usecase.ProvinceManagementUseCase
	published bool
	created   bool
}

func (s *provinceManagementStub) PublishResults(_ context.Context, _, examID uuid.UUID) (*entity.ResultPublication, error) {
	s.published = true
	return &entity.ResultPublication{ExamID: examID, Admitted: 2}, nil
}

func (s *provinceManagementStub) CreateSchool(context.Context, uuid.UUID, province_management_usecase.SchoolRequest) (*entity.SchoolDetail, error) {
	s.created = true
	return &entity.SchoolDetail{}, nil
}

func TestProvinceManagementRoutesRequireRoleAndPermission(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	provinceAdmin := []map[string]any{{"role_code": "province_admin", "scope": "province", "province_code": "HN"}}
	departmentAdmin := []map[string]any{{"role_code": "department_admin", "scope": "province", "province_code": "HN"}}
	examID := uuid.New().String()

	for _, test := range []struct {
		name        string
		method      string
		path        string
		roles       []map[string]any
		permissions []string
		wantStatus  int
	}{
		{name: "publish with result.publish", method: http.MethodPost, path: "/exams/" + examID + "/publish-results",
			roles: provinceAdmin, permissions: []string{"result.publish"}, wantStatus: http.StatusOK},
		{name: "publish without result.publish", method: http.MethodPost, path: "/exams/" + examID + "/publish-results",
			roles: provinceAdmin, permissions: []string{"exam.manage"}, wantStatus: http.StatusForbidden},
		{name: "create school with school.manage", method: http.MethodPost, path: "/schools",
			roles: provinceAdmin, permissions: []string{"school.manage"}, wantStatus: http.StatusCreated},
		{name: "department admin cannot create schools", method: http.MethodPost, path: "/schools",
			roles: departmentAdmin, permissions: []string{"school.manage"}, wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			stub := &provinceManagementStub{}
			e := echo.New()
			RegisterProvinceManagementRoutes(e.Group("/api/v1"), handlers.NewProvinceManagementHandler(stub))

			request := httptest.NewRequest(test.method, "/api/v1/province-admin"+test.path, strings.NewReader(`{}`))
			request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+permissionToken(t, "HN", test.roles, test.permissions))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body=%q", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantStatus >= 400 && (stub.published || stub.created) {
				t.Fatal("rejected request reached the use case")
			}
		})
	}
}
