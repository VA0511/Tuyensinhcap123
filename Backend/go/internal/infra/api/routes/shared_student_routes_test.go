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

	"github.com/tuyensinhcap123/backend/internal/infra/api/handlers"
	"github.com/tuyensinhcap123/backend/internal/usecase/registration_usecase"
)

// sharedStudentToken signs a token of a student account shared by every
// province (global role), bound to province ("" before choosing one).
func sharedStudentToken(t *testing.T, accountID uuid.UUID, role, province string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":           accountID.String(),
		"username":      "student",
		"province_code": province,
		"roles":         []map[string]any{{"role_code": role, "scope": "global"}},
	})
	signed, err := token.SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestSharedStudentRoutesNeedAChosenProvince(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	for _, test := range []struct {
		name       string
		role       string
		province   string
		wantStatus int
		wantError  string
	}{
		{name: "student in a province", role: "student", province: "HCM", wantStatus: http.StatusOK},
		{name: "student before choosing a province", role: "student", province: "", wantStatus: http.StatusConflict, wantError: "province_required"},
		{name: "other global role without province", role: "province_admin", province: "", wantStatus: http.StatusUnauthorized, wantError: "invalid_token"},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := echo.New()
			RegisterStudentRoutes(e.Group("/api/v1"), handlers.NewStudentHandler(&studentUseCaseStub{}))

			request := httptest.NewRequest(http.MethodGet, "/api/v1/students/profile", nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+sharedStudentToken(t, uuid.New(), test.role, test.province))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d (%s)", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantError != "" {
				var body struct{ Error string }
				if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.Error != test.wantError {
					t.Fatalf("error = %q, want %q", body.Error, test.wantError)
				}
			}
		})
	}
}

type registrationUseCaseStub struct {
	registration_usecase.RegistrationUseCase
	accountID uuid.UUID
}

func (u *registrationUseCaseStub) ListStudentProvinces(_ context.Context, accountID uuid.UUID) ([]registration_usecase.StudentProvinceOption, error) {
	u.accountID = accountID
	code := "HN-2026-0001"
	return []registration_usecase.StudentProvinceOption{
		{Code: "HN", Name: "Hà Nội", Enrolled: true, StudentCode: &code},
		{Code: "HCM", Name: "TP. Hồ Chí Minh"},
	}, nil
}

func TestStudentProvincesListsProvincesAndCurrentOne(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	for _, test := range []struct {
		name        string
		role        string
		province    string
		wantStatus  int
		wantCurrent string
	}{
		{name: "before choosing", role: "student", province: "", wantStatus: http.StatusOK},
		{name: "in HCM", role: "student", province: "HCM", wantStatus: http.StatusOK, wantCurrent: "HCM"},
		{name: "not a student", role: "system_admin", province: "", wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			stub := &registrationUseCaseStub{}
			e := echo.New()
			RegisterRegistrationRoutes(e.Group("/api/v1"), handlers.NewRegistrationHandler(stub))

			accountID := uuid.New()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/auth/student-provinces", nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+sharedStudentToken(t, accountID, test.role, test.province))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d (%s)", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantStatus != http.StatusOK {
				return
			}
			if stub.accountID != accountID {
				t.Fatal("provinces were not listed for the signed-in account")
			}
			var provinces []struct {
				Code        string  `json:"code"`
				Enrolled    bool    `json:"enrolled"`
				StudentCode *string `json:"student_code"`
				Current     bool    `json:"current"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &provinces); err != nil || len(provinces) != 2 {
				t.Fatalf("body = %s", recorder.Body.String())
			}
			if !provinces[0].Enrolled || provinces[0].StudentCode == nil || provinces[1].Enrolled {
				t.Fatalf("provinces = %+v", provinces)
			}
			for _, province := range provinces {
				if province.Current != (province.Code == test.wantCurrent) {
					t.Fatalf("current flags = %+v, want %q current", provinces, test.wantCurrent)
				}
			}
		})
	}
}

func (u *registrationUseCaseStub) GetStudentDetails(_ context.Context, accountID uuid.UUID) (*registration_usecase.StudentDetails, error) {
	u.accountID = accountID
	return &registration_usecase.StudentDetails{LastName: "Nguyễn", FirstName: "An", Complete: true}, nil
}

func (u *registrationUseCaseStub) UpdateStudentDetails(_ context.Context, accountID uuid.UUID, input registration_usecase.StudentDetailsInput) (*registration_usecase.UpdatedStudentDetails, error) {
	u.accountID = accountID
	if input.FirstName == "" {
		return nil, &registration_usecase.ValidationError{Message: "Last name and first name are required"}
	}
	return &registration_usecase.UpdatedStudentDetails{
		Details:           registration_usecase.StudentDetails{LastName: input.LastName, FirstName: input.FirstName, Complete: true},
		UnsyncedProvinces: []string{"HN"},
	}, nil
}

func TestStudentDetailsRoutes(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	for _, test := range []struct {
		name       string
		method     string
		body       string
		role       string
		province   string
		wantStatus int
	}{
		{name: "read before choosing a province", method: http.MethodGet, role: "student", wantStatus: http.StatusOK},
		{name: "edit in a province", method: http.MethodPut, body: `{"last_name":"Lê","first_name":"Hoa"}`, role: "student", province: "HN", wantStatus: http.StatusOK},
		{name: "invalid edit", method: http.MethodPut, body: `{"last_name":"Lê"}`, role: "student", wantStatus: http.StatusBadRequest},
		{name: "not a student", method: http.MethodGet, role: "system_admin", wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			stub := &registrationUseCaseStub{}
			e := echo.New()
			RegisterRegistrationRoutes(e.Group("/api/v1"), handlers.NewRegistrationHandler(stub))

			accountID := uuid.New()
			request := httptest.NewRequest(test.method, "/api/v1/auth/student-details", strings.NewReader(test.body))
			request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+sharedStudentToken(t, accountID, test.role, test.province))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d (%s)", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.wantStatus == http.StatusOK && stub.accountID != accountID {
				t.Fatal("details were not scoped to the signed-in account")
			}
			if test.method == http.MethodPut && test.wantStatus == http.StatusOK &&
				!strings.Contains(recorder.Body.String(), `"unsynced_provinces":["HN"]`) {
				t.Fatalf("body = %s, want the unsynced provinces", recorder.Body.String())
			}
		})
	}
}
