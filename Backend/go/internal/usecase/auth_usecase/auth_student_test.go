package auth_usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
)

// studentProvincesStub records enrollments of a shared student account.
type studentProvincesStub struct {
	last      string
	enrollErr error
	enrolled  []string
}

func (s *studentProvincesStub) EnrollStudent(_ context.Context, _ uuid.UUID, province string) error {
	if s.enrollErr != nil {
		return s.enrollErr
	}
	s.enrolled = append(s.enrolled, province)
	s.last = province
	return nil
}

func (s *studentProvincesStub) LastStudentProvince(context.Context, uuid.UUID) (string, error) {
	return s.last, nil
}

var sharedStudent = []entity.AccountRole{{RoleCode: entity.RoleStudent, Scope: entity.RoleScopeGlobal}}

func newStudentUseCase(t *testing.T, roles []entity.AccountRole, students *studentProvincesStub, sessions *sessionRepoStub) AuthUseCase {
	t.Helper()
	return NewAuthUseCase(
		&accountRepoStub{
			account: newAccount(t), roles: roles,
			provinces: []entity.Province{{Code: "HN", Name: "Hà Nội"}, {Code: "HCM", Name: "TP.HCM"}},
		},
		sessions, testSecret, time.Hour,
		routeStub{years: map[string]string{"HN": "2026-2027", "HCM": "2026-2027"}},
		WithStudentProvinces(students),
	)
}

func TestSharedStudentSignsInWithoutProvinceBeforeApplying(t *testing.T) {
	sessions := &sessionRepoStub{}
	students := &studentProvincesStub{}
	result, err := newStudentUseCase(t, sharedStudent, students, sessions).
		Login(context.Background(), "user", "secret123", "", "", "127.0.0.1", "test")
	if err != nil {
		t.Fatal(err)
	}
	if result.ProvinceCode != "" || tokenClaims(t, result.AccessToken)["province_code"] != "" {
		t.Fatalf("province = %q, want none before the first application", result.ProvinceCode)
	}
	if len(sessions.created) != 1 || sessions.created[0].ProvinceCode != nil {
		t.Fatalf("session = %+v, want one without a province", sessions.created)
	}
	if len(students.enrolled) != 0 {
		t.Fatalf("enrolled in %v without choosing a province", students.enrolled)
	}
}

func TestSharedStudentReopensLastProvince(t *testing.T) {
	sessions := &sessionRepoStub{}
	students := &studentProvincesStub{last: "HCM"}
	result, err := newStudentUseCase(t, sharedStudent, students, sessions).
		Login(context.Background(), "user", "secret123", "", "", "127.0.0.1", "test")
	if err != nil {
		t.Fatal(err)
	}
	claims := tokenClaims(t, result.AccessToken)
	if result.ProvinceCode != "HCM" || claims["province_code"] != "HCM" || claims["year_code"] != "2026-2027" {
		t.Fatalf("province = %q, claims = %v; want HCM", result.ProvinceCode, claims)
	}
}

func TestSharedStudentChoosesAnyProvince(t *testing.T) {
	sessions := &sessionRepoStub{}
	students := &studentProvincesStub{}
	useCase := newStudentUseCase(t, sharedStudent, students, sessions)
	accountID := uuid.New()
	sessions.stored = &entity.Session{AccountID: accountID}

	result, err := useCase.SelectProvince(context.Background(), "refresh-token", "hn")
	if err != nil {
		t.Fatal(err)
	}
	if result.ProvinceCode != "HN" || tokenClaims(t, result.AccessToken)["province_code"] != "HN" {
		t.Fatalf("province = %q, want HN", result.ProvinceCode)
	}
	if len(students.enrolled) != 1 || students.enrolled[0] != "HN" {
		t.Fatalf("enrolled = %v, want HN", students.enrolled)
	}
	if len(sessions.created) != 1 || *sessions.created[0].ProvinceCode != "HN" || *sessions.created[0].YearCode != "2026-2027" {
		t.Fatalf("session = %+v, want one bound to HN", sessions.created)
	}

	// The same account then moves to another province.
	if _, err := useCase.SelectProvince(context.Background(), "refresh-token", "HCM"); err != nil {
		t.Fatal(err)
	}
	if len(students.enrolled) != 2 || students.enrolled[1] != "HCM" {
		t.Fatalf("enrolled = %v, want HN then HCM", students.enrolled)
	}

	// A refreshed student session keeps its province.
	sessions.stored = &entity.Session{AccountID: accountID, ProvinceCode: strPtr("HCM")}
	refreshed, err := useCase.RefreshToken(context.Background(), "refresh-token")
	if err != nil || refreshed.ProvinceCode != "HCM" {
		t.Fatalf("refresh = %+v, %v; want HCM", refreshed, err)
	}
	// A student session without a province can be refreshed too.
	sessions.stored = &entity.Session{AccountID: accountID}
	if refreshed, err := useCase.RefreshToken(context.Background(), "refresh-token"); err != nil || refreshed.ProvinceCode != "" {
		t.Fatalf("refresh = %+v, %v; want no province", refreshed, err)
	}
}

func TestSelectProvinceRejections(t *testing.T) {
	enrollErr := errors.New("node down")
	for _, test := range []struct {
		name     string
		roles    []entity.AccountRole
		province string
		students *studentProvincesStub
		wantErr  error
	}{
		{name: "unknown province", roles: sharedStudent, province: "DN", students: &studentProvincesStub{}, wantErr: ErrProvinceUnavailable},
		{name: "empty province", roles: sharedStudent, province: " ", students: &studentProvincesStub{}, wantErr: ErrProvinceUnavailable},
		{name: "enrollment fails", roles: sharedStudent, province: "HN", students: &studentProvincesStub{enrollErr: enrollErr}, wantErr: enrollErr},
		{name: "teacher of another province", roles: []entity.AccountRole{provinceRole("teacher", "HN")}, province: "HCM",
			students: &studentProvincesStub{}, wantErr: ErrProvinceAccessDenied},
	} {
		t.Run(test.name, func(t *testing.T) {
			sessions := &sessionRepoStub{stored: &entity.Session{AccountID: uuid.New()}}
			_, err := newStudentUseCase(t, test.roles, test.students, sessions).
				SelectProvince(context.Background(), "refresh-token", test.province)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if len(sessions.created) != 0 {
				t.Fatal("rejected province selection created a session")
			}
			if len(test.students.enrolled) != 0 {
				t.Fatalf("enrolled = %v", test.students.enrolled)
			}
		})
	}

	// An unknown refresh token cannot select a province.
	_, err := newStudentUseCase(t, sharedStudent, &studentProvincesStub{}, &sessionRepoStub{}).
		SelectProvince(context.Background(), "unknown", "HN")
	if !errors.Is(err, ErrTokenExpired) {
		t.Fatalf("error = %v, want ErrTokenExpired", err)
	}
}

func TestAdministratorKeepsProvinceRoleRules(t *testing.T) {
	sessions := &sessionRepoStub{stored: &entity.Session{AccountID: uuid.New()}}
	students := &studentProvincesStub{}
	result, err := newStudentUseCase(t, []entity.AccountRole{provinceRole("teacher", "HN")}, students, sessions).
		SelectProvince(context.Background(), "refresh-token", "HN")
	if err != nil || result.ProvinceCode != "HN" {
		t.Fatalf("select = %+v, %v; want HN", result, err)
	}
	if len(students.enrolled) != 0 {
		t.Fatal("an administrator was enrolled as a student")
	}
}

func strPtr(value string) *string { return &value }
