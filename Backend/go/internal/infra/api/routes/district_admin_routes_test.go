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
	"github.com/tuyensinhcap123/backend/internal/usecase/district_admin_usecase"
)

type districtAdminUseCaseStub struct {
	district_admin_usecase.DistrictAdminUseCase
}

func (districtAdminUseCaseStub) GetDistrictIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	return uuid.New(), nil
}

func (districtAdminUseCaseStub) GetDashboardStats(context.Context, uuid.UUID) (*entity.DistrictDashboardStats, error) {
	return &entity.DistrictDashboardStats{TotalSchools: 1}, nil
}

func TestDistrictAdminRoutesRequireDistrictAdminRole(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterDistrictAdminRoutes(api, handlers.NewDistrictAdminHandler(districtAdminUseCaseStub{}))

	for _, test := range []struct {
		role       string
		wantStatus int
	}{
		{role: "district_admin", wantStatus: http.StatusOK},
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
			request := httptest.NewRequest(http.MethodGet, "/api/v1/district-admin/dashboard", nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+tokenString)
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
		})
	}
}
