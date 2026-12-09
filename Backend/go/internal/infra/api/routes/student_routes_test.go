package routes

import (
	"bytes"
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
	"github.com/tuyensinhcap123/backend/internal/usecase/school_admin_usecase"
	"github.com/tuyensinhcap123/backend/internal/usecase/student_usecase"
)

type studentUseCaseStub struct {
	student_usecase.StudentUseCase
	accountID      uuid.UUID
	applicationID  uuid.UUID
	applicationNo  string
	createInput    student_usecase.CreateApplicationInput
	optionsExamID  *uuid.UUID
	profileErr     error
	applicationErr error
	createErr      error
	optionsErr     error
	resultsErr     error
	resultErr      error
}

func (u *studentUseCaseStub) GetProfile(_ context.Context, accountID uuid.UUID) (*entity.StudentProfile, error) {
	u.accountID = accountID
	if u.profileErr != nil {
		return nil, u.profileErr
	}
	return &entity.StudentProfile{StudentCode: "student-1"}, nil
}

func (u *studentUseCaseStub) ListApplications(_ context.Context, accountID uuid.UUID) ([]entity.StudentApplication, error) {
	u.accountID = accountID
	return []entity.StudentApplication{}, nil
}

func (u *studentUseCaseStub) GetApplication(_ context.Context, accountID, applicationID uuid.UUID) (*entity.StudentApplication, error) {
	u.accountID = accountID
	u.applicationID = applicationID
	if u.applicationErr != nil {
		return nil, u.applicationErr
	}
	return &entity.StudentApplication{ID: applicationID}, nil
}

func (u *studentUseCaseStub) CreateApplication(_ context.Context, accountID uuid.UUID, input student_usecase.CreateApplicationInput) (*entity.StudentApplication, error) {
	u.accountID = accountID
	u.createInput = input
	if u.createErr != nil {
		return nil, u.createErr
	}
	return &entity.StudentApplication{Status: "submitted"}, nil
}

func (u *studentUseCaseStub) GetAdmissionOptions(_ context.Context, examID *uuid.UUID) (*entity.StudentAdmissionOptions, error) {
	u.optionsExamID = examID
	if u.optionsErr != nil {
		return nil, u.optionsErr
	}
	return &entity.StudentAdmissionOptions{
		Exams: []entity.StudentAdmissionExam{}, Schools: []entity.StudentAdmissionSchool{},
	}, nil
}

func (u *studentUseCaseStub) ListResults(_ context.Context, accountID uuid.UUID) ([]entity.StudentAdmissionResult, error) {
	u.accountID = accountID
	if u.resultsErr != nil {
		return nil, u.resultsErr
	}
	return []entity.StudentAdmissionResult{}, nil
}

func (u *studentUseCaseStub) GetResult(_ context.Context, accountID uuid.UUID, applicationNo string) (*entity.StudentAdmissionResult, error) {
	u.accountID = accountID
	u.applicationNo = applicationNo
	if u.resultErr != nil {
		return nil, u.resultErr
	}
	return &entity.StudentAdmissionResult{ApplicationNo: applicationNo}, nil
}

type schoolAdminUseCaseStub struct {
	school_admin_usecase.SchoolAdminUseCase
}

type studentRepositoryStub struct {
	repository.StudentRepository
}

func TestStudentRoutesRejectApplicationWithoutChoices(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	useCase := student_usecase.NewStudentUseCase(studentRepositoryStub{})
	RegisterStudentRoutes(api, handlers.NewStudentHandler(useCase))

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/students/applications",
		bytes.NewBufferString(`{"exam_id":"`+uuid.NewString()+`","choices":[]}`),
	)
	request.Header.Set("Content-Type", echo.MIMEApplicationJSON)
	request.Header.Set(echo.HeaderAuthorization, "Bearer "+studentToken(t, uuid.New(), "student", "HN"))
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
	}
}

func TestStudentRoutesRequireAuthentication(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterStudentRoutes(api, handlers.NewStudentHandler(&studentUseCaseStub{}))

	request := httptest.NewRequest(http.MethodGet, "/api/v1/students/profile", nil)
	recorder := httptest.NewRecorder()
	e.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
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
	RegisterStudentRoutes(api, handlers.NewStudentHandler(&studentUseCaseStub{}))

	for _, test := range []struct {
		name         string
		role         string
		roleProvince string
		wantStatus   int
	}{
		{name: "student can read own profile", role: "student", roleProvince: "HN", wantStatus: http.StatusOK},
		{name: "teacher cannot use student routes", role: "teacher", roleProvince: "HN", wantStatus: http.StatusForbidden},
		{name: "student role from another province is rejected", role: "student", roleProvince: "HCM", wantStatus: http.StatusForbidden},
	} {
		t.Run(test.name, func(t *testing.T) {
			accountID := uuid.New()
			request := httptest.NewRequest(http.MethodGet, "/api/v1/students/profile", nil)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+studentToken(t, accountID, test.role, test.roleProvince))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
		})
	}
}

func TestStudentRoutesServeAllAuthenticatedWorkflows(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	useCase := &studentUseCaseStub{}
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterStudentRoutes(api, handlers.NewStudentHandler(useCase))

	accountID, examID, schoolID, applicationID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	tests := []struct {
		name       string
		method     string
		path       string
		body       any
		wantStatus int
	}{
		{name: "profile", method: http.MethodGet, path: "/api/v1/students/profile", wantStatus: http.StatusOK},
		{name: "list applications", method: http.MethodGet, path: "/api/v1/students/applications", wantStatus: http.StatusOK},
		{name: "application detail", method: http.MethodGet, path: "/api/v1/students/applications/" + applicationID.String(), wantStatus: http.StatusOK},
		{
			name: "submit application", method: http.MethodPost, path: "/api/v1/students/applications",
			body: map[string]any{
				"exam_id": examID.String(),
				"choices": []map[string]string{{
					"school_id": schoolID.String(), "program_code": "GRADE-10",
				}},
			},
			wantStatus: http.StatusCreated,
		},
		{name: "admission options", method: http.MethodGet, path: "/api/v1/students/admission-options", wantStatus: http.StatusOK},
		{name: "selected exam options", method: http.MethodGet, path: "/api/v1/students/admission-options?exam_id=" + examID.String(), wantStatus: http.StatusOK},
		{name: "published results", method: http.MethodGet, path: "/api/v1/students/results", wantStatus: http.StatusOK},
		{name: "published result detail", method: http.MethodGet, path: "/api/v1/students/results/APP-2026-001", wantStatus: http.StatusOK},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var body bytes.Buffer
			if test.body != nil {
				if err := json.NewEncoder(&body).Encode(test.body); err != nil {
					t.Fatal(err)
				}
			}
			request := httptest.NewRequest(test.method, test.path, &body)
			request.Header.Set("Content-Type", echo.MIMEApplicationJSON)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+studentToken(t, accountID, "student", "HN"))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if test.name != "admission options" && test.name != "selected exam options" && useCase.accountID != accountID {
				t.Fatalf("use case received account ID %s, want authenticated account %s", useCase.accountID, accountID)
			}
		})
	}

	if useCase.applicationID != applicationID {
		t.Fatalf("GetApplication ID = %s, want %s", useCase.applicationID, applicationID)
	}
	if useCase.createInput.ExamID != examID || len(useCase.createInput.Choices) != 1 ||
		useCase.createInput.Choices[0].SchoolID != schoolID ||
		useCase.createInput.Choices[0].ProgramCode == nil ||
		*useCase.createInput.Choices[0].ProgramCode != "GRADE-10" {
		t.Fatalf("CreateApplication received input %#v", useCase.createInput)
	}
	if useCase.applicationNo != "APP-2026-001" {
		t.Fatalf("GetResult application number = %q, want APP-2026-001", useCase.applicationNo)
	}
	if useCase.optionsExamID == nil || *useCase.optionsExamID != examID {
		t.Fatalf("GetAdmissionOptions exam ID = %v, want %s", useCase.optionsExamID, examID)
	}
}

func TestStudentRoutesRejectInvalidIdentifiersAndApplicationBodies(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	e := echo.New()
	api := e.Group("/api/v1")
	RegisterStudentRoutes(api, handlers.NewStudentHandler(&studentUseCaseStub{}))
	accountID := uuid.New()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{name: "invalid application ID", method: http.MethodGet, path: "/api/v1/students/applications/not-a-uuid"},
		{name: "invalid exam query", method: http.MethodGet, path: "/api/v1/students/admission-options?exam_id=not-a-uuid"},
		{name: "invalid application JSON", method: http.MethodPost, path: "/api/v1/students/applications", body: "{"},
		{name: "invalid exam ID", method: http.MethodPost, path: "/api/v1/students/applications", body: `{"exam_id":"bad","choices":[]}`},
		{name: "invalid school ID", method: http.MethodPost, path: "/api/v1/students/applications", body: `{"exam_id":"` + uuid.NewString() + `","choices":[{"school_id":"bad","program_code":"GRADE-10"}]}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path, bytes.NewBufferString(test.body))
			request.Header.Set("Content-Type", echo.MIMEApplicationJSON)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+studentToken(t, accountID, "student", "HN"))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, http.StatusBadRequest, recorder.Body.String())
			}
		})
	}
}

func TestStudentRoutesMapMissingRecordsAndApplicationErrors(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	tests := []struct {
		name       string
		path       string
		stub       studentUseCaseStub
		wantStatus int
		wantError  string
	}{
		{
			name: "missing student profile", path: "/api/v1/students/profile",
			stub:       studentUseCaseStub{profileErr: repository.ErrStudentNotFound},
			wantStatus: http.StatusNotFound, wantError: "student_not_found",
		},
		{
			name: "application not owned by student", path: "/api/v1/students/applications/" + uuid.NewString(),
			stub:       studentUseCaseStub{applicationErr: repository.ErrApplicationNotFound},
			wantStatus: http.StatusNotFound, wantError: "application_not_found",
		},
		{
			name: "invalid application", path: "/api/v1/students/applications",
			stub:       studentUseCaseStub{createErr: student_usecase.ErrInvalidApplication},
			wantStatus: http.StatusBadRequest, wantError: "validation_error",
		},
		{
			name: "unlinked student account", path: "/api/v1/students/applications",
			stub:       studentUseCaseStub{createErr: repository.ErrStudentNotFound},
			wantStatus: http.StatusNotFound, wantError: "student_not_found",
		},
		{
			name: "unavailable exam", path: "/api/v1/students/applications",
			stub:       studentUseCaseStub{createErr: repository.ErrExamUnavailable},
			wantStatus: http.StatusUnprocessableEntity, wantError: "exam_unavailable",
		},
		{
			name: "unavailable school", path: "/api/v1/students/applications",
			stub:       studentUseCaseStub{createErr: repository.ErrInvalidSchoolChoice},
			wantStatus: http.StatusUnprocessableEntity, wantError: "school_unavailable",
		},
		{
			name: "duplicate application", path: "/api/v1/students/applications",
			stub:       studentUseCaseStub{createErr: repository.ErrApplicationExists},
			wantStatus: http.StatusConflict, wantError: "application_exists",
		},
		{
			name: "unpublished or foreign result", path: "/api/v1/students/results/APP-2026-001",
			stub:       studentUseCaseStub{resultErr: repository.ErrResultNotFound},
			wantStatus: http.StatusNotFound, wantError: "result_not_found",
		},
		{
			name: "repository failure", path: "/api/v1/students/results",
			stub:       studentUseCaseStub{resultsErr: errors.New("database unavailable")},
			wantStatus: http.StatusInternalServerError, wantError: "internal_error",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			e := echo.New()
			api := e.Group("/api/v1")
			RegisterStudentRoutes(api, handlers.NewStudentHandler(&test.stub))

			method := http.MethodGet
			var body bytes.Buffer
			if test.path == "/api/v1/students/applications" {
				method = http.MethodPost
				_ = json.NewEncoder(&body).Encode(map[string]any{
					"exam_id": uuid.NewString(),
					"choices": []map[string]string{{"school_id": uuid.NewString(), "program_code": "GRADE-10"}},
				})
			}
			request := httptest.NewRequest(method, test.path, &body)
			request.Header.Set("Content-Type", echo.MIMEApplicationJSON)
			request.Header.Set(echo.HeaderAuthorization, "Bearer "+studentToken(t, uuid.New(), "student", "HN"))
			recorder := httptest.NewRecorder()
			e.ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d; body = %s", recorder.Code, test.wantStatus, recorder.Body.String())
			}

			var response struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if response.Error != test.wantError {
				t.Fatalf("error code = %q, want %q", response.Error, test.wantError)
			}
		})
	}
}

func studentToken(t *testing.T, accountID uuid.UUID, role, roleProvince string) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":           accountID.String(),
		"username":      "test",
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
