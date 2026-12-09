package auth_usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

const testSecret = "test-secret"

type accountRepoStub struct {
	repository.AccountRepository
	account   *entity.Account
	roles     []entity.AccountRole
	provinces []entity.Province
}

func (r *accountRepoStub) GetByUsername(context.Context, string) (*entity.Account, error) {
	return r.account, nil
}
func (r *accountRepoStub) GetByID(context.Context, uuid.UUID) (*entity.Account, error) {
	return r.account, nil
}
func (r *accountRepoStub) GetRoles(context.Context, uuid.UUID) ([]entity.AccountRole, error) {
	return r.roles, nil
}
func (r *accountRepoStub) ListActiveProvinces(context.Context) ([]entity.Province, error) {
	return r.provinces, nil
}
func (r *accountRepoStub) UpdateLastLogin(context.Context, uuid.UUID) error { return nil }

type sessionRepoStub struct {
	repository.SessionRepository
	created []*entity.Session
	stored  *entity.Session
}

func (r *sessionRepoStub) Create(_ context.Context, session *entity.Session) error {
	r.created = append(r.created, session)
	return nil
}
func (r *sessionRepoStub) GetByTokenHash(context.Context, []byte) (*entity.Session, error) {
	if r.stored == nil {
		return nil, repository.ErrSessionNotFound
	}
	return r.stored, nil
}
func (r *sessionRepoStub) Revoke(context.Context, []byte) error { return nil }

type routeStub struct {
	years map[string]string // province -> current year with a usable route
}

func (r routeStub) ResolveYear(_ context.Context, province, year string) (string, error) {
	current, ok := r.years[province]
	if !ok || (year != "" && year != current) {
		return "", errors.New("no route")
	}
	return current, nil
}

func newAccount(t *testing.T) *entity.Account {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return &entity.Account{ID: uuid.New(), Username: "user", PasswordHash: string(hash), Status: entity.AccountStatusActive}
}

func provinceRole(code, province string) entity.AccountRole {
	return entity.AccountRole{RoleCode: code, Scope: entity.RoleScopeProvince, ProvinceCode: &province}
}

func tokenClaims(t *testing.T, token string) jwt.MapClaims {
	t.Helper()
	parsed, err := jwt.Parse(token, func(*jwt.Token) (any, error) { return []byte(testSecret), nil })
	if err != nil {
		t.Fatal(err)
	}
	return parsed.Claims.(jwt.MapClaims)
}

func TestLoginWithoutProvinceUsesTheAccountProvince(t *testing.T) {
	globalAdmin := entity.AccountRole{RoleCode: entity.RoleSystemAdmin, Scope: entity.RoleScopeGlobal}
	provinces := []entity.Province{{Code: "HN", Name: "Hà Nội"}, {Code: "HCM", Name: "TP.HCM"}}
	routes := routeStub{years: map[string]string{"HN": "2026-2027", "HCM": "2026-2027"}}

	for _, test := range []struct {
		name         string
		roles        []entity.AccountRole
		wantProvince string
		wantErr      error
	}{
		{name: "system admin signs in to the gateway", roles: []entity.AccountRole{globalAdmin}},
		{name: "student", roles: []entity.AccountRole{provinceRole("student", "hn")}, wantProvince: "HN"},
		{name: "province admin", roles: []entity.AccountRole{provinceRole("province_admin", "HCM")}, wantProvince: "HCM"},
		{name: "no role", wantErr: ErrProvinceRequired},
		{
			name:    "roles in two provinces",
			roles:   []entity.AccountRole{provinceRole("teacher", "HN"), provinceRole("school_admin", "HCM")},
			wantErr: ErrProvinceSelectionRequired,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			sessions := &sessionRepoStub{}
			useCase := NewAuthUseCase(
				&accountRepoStub{account: newAccount(t), roles: test.roles, provinces: provinces},
				sessions, testSecret, time.Hour, routes,
			)
			result, err := useCase.Login(context.Background(), "user", "secret123", "", "", "127.0.0.1", "test")
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Login error = %v, want %v", err, test.wantErr)
			}
			if test.wantErr != nil {
				if len(sessions.created) != 0 {
					t.Fatal("rejected login created a session")
				}
				var choice *ProvinceChoiceError
				if errors.Is(test.wantErr, ErrProvinceSelectionRequired) &&
					(!errors.As(err, &choice) || len(choice.Provinces) != 2) {
					t.Fatalf("province choice = %+v, want HN and HCM", choice)
				}
				return
			}
			claims := tokenClaims(t, result.AccessToken)
			if claims["province_code"] != test.wantProvince || result.ProvinceCode != test.wantProvince {
				t.Fatalf("province claim/result = %v/%v, want %q", claims["province_code"], result.ProvinceCode, test.wantProvince)
			}
			session := sessions.created[0]
			if test.wantProvince == "" {
				if session.ProvinceCode != nil {
					t.Fatal("system admin session should not be bound to a province")
				}
				return
			}
			if session.ProvinceCode == nil || *session.ProvinceCode != test.wantProvince {
				t.Fatalf("session province = %v, want %s", session.ProvinceCode, test.wantProvince)
			}
			if claims["year_code"] != "2026-2027" {
				t.Fatalf("year claim = %v, want the routed year", claims["year_code"])
			}
		})
	}
}

func TestLoginWithoutProvinceRejectsUnroutedAccountProvince(t *testing.T) {
	useCase := NewAuthUseCase(
		&accountRepoStub{
			account:   newAccount(t),
			roles:     []entity.AccountRole{provinceRole("student", "HCM")},
			provinces: []entity.Province{{Code: "HCM"}},
		},
		&sessionRepoStub{}, testSecret, time.Hour, routeStub{years: map[string]string{"HN": "2026-2027"}},
	)
	if _, err := useCase.Login(context.Background(), "user", "secret123", "", "", "", ""); !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("error = %v, want ErrProvinceUnavailable", err)
	}
}

func TestLoginBindsProvinceAndRoutedYear(t *testing.T) {
	sessions := &sessionRepoStub{}
	useCase := NewAuthUseCase(
		&accountRepoStub{
			account:   newAccount(t),
			roles:     []entity.AccountRole{provinceRole("student", "HN")},
			provinces: []entity.Province{{Code: "HN", Name: "Hà Nội"}, {Code: "HCM", Name: "TP.HCM"}},
		},
		sessions, testSecret, time.Hour, routeStub{years: map[string]string{"HN": "2026-2027"}},
	)

	result, err := useCase.Login(context.Background(), "user", "secret123", "hn", "", "127.0.0.1", "test")
	if err != nil {
		t.Fatal(err)
	}
	claims := tokenClaims(t, result.AccessToken)
	if claims["province_code"] != "HN" || claims["year_code"] != "2026-2027" {
		t.Fatalf("claims province/year = %v/%v", claims["province_code"], claims["year_code"])
	}
	if got := sessions.created[0].YearCode; got == nil || *got != "2026-2027" {
		t.Fatalf("session year = %v, want 2026-2027", got)
	}

	// HCM is active but has no usable node route.
	if _, err := useCase.Login(context.Background(), "user", "secret123", "HCM", "", "", ""); !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("unrouted province error = %v, want ErrProvinceUnavailable", err)
	}
	// A year without a route is rejected too.
	if _, err := useCase.Login(context.Background(), "user", "secret123", "HN", "2030-2031", "", ""); !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("unrouted year error = %v, want ErrProvinceUnavailable", err)
	}
}

type permissionStub struct{ requested []string }

func (p *permissionStub) ListRolePermissions(_ context.Context, roles []string) ([]string, error) {
	p.requested = roles
	return []string{"perm:" + roles[0]}, nil
}

type auditStub struct{ entries []repository.AuditEntry }

func (a *auditStub) WriteAuditLog(_ context.Context, entry repository.AuditEntry) error {
	a.entries = append(a.entries, entry)
	return nil
}

func TestTokenCarriesPermissionsOfActiveProvinceAndLoginIsAudited(t *testing.T) {
	permissions := &permissionStub{}
	audit := &auditStub{}
	useCase := NewAuthUseCase(
		&accountRepoStub{
			account: newAccount(t),
			// Teacher in HN and school admin in HCM: only the HN role counts.
			roles:     []entity.AccountRole{provinceRole("teacher", "HN"), provinceRole("school_admin", "HCM")},
			provinces: []entity.Province{{Code: "HN"}, {Code: "HCM"}},
		},
		&sessionRepoStub{}, testSecret, time.Hour, routeStub{years: map[string]string{"HN": "2026-2027"}},
		WithPermissionSource(permissions), WithAuditLogger(audit),
	)

	result, err := useCase.Login(context.Background(), "user", "secret123", "HN", "", "127.0.0.1", "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(permissions.requested) != 1 || permissions.requested[0] != "teacher" {
		t.Fatalf("permissions requested for %v, want only teacher", permissions.requested)
	}
	claims := tokenClaims(t, result.AccessToken)
	granted, _ := claims["permissions"].([]any)
	if len(granted) != 1 || granted[0] != "perm:teacher" || result.Permissions[0] != "perm:teacher" {
		t.Fatalf("token permissions = %v", claims["permissions"])
	}

	if _, err := useCase.Login(context.Background(), "user", "wrong-password", "HN", "", "127.0.0.1", "test"); err == nil {
		t.Fatal("wrong password accepted")
	}
	if len(audit.entries) != 2 || audit.entries[0].Action != "auth.login" || audit.entries[1].Action != "auth.login_failed" {
		t.Fatalf("audit entries = %+v", audit.entries)
	}
}

func TestListAvailableProvincesHidesUnroutedProvinces(t *testing.T) {
	useCase := NewAuthUseCase(
		&accountRepoStub{provinces: []entity.Province{{Code: "HN"}, {Code: "HCM"}}},
		&sessionRepoStub{}, testSecret, time.Hour, routeStub{years: map[string]string{"HN": "2026-2027"}},
	)
	provinces, err := useCase.ListAvailableProvinces(context.Background())
	if err != nil || len(provinces) != 1 || provinces[0].Code != "HN" {
		t.Fatalf("provinces = %+v, %v; want only HN", provinces, err)
	}
}

func TestRefreshKeepsSystemAdminSessionWithoutProvince(t *testing.T) {
	account := newAccount(t)
	sessions := &sessionRepoStub{stored: &entity.Session{AccountID: account.ID}}
	accounts := &accountRepoStub{
		account: account,
		roles:   []entity.AccountRole{{RoleCode: entity.RoleSystemAdmin, Scope: entity.RoleScopeGlobal}},
	}
	useCase := NewAuthUseCase(accounts, sessions, testSecret, time.Hour, routeStub{})

	if _, err := useCase.RefreshToken(context.Background(), "refresh"); err != nil {
		t.Fatalf("system admin refresh error = %v", err)
	}

	accounts.roles = []entity.AccountRole{provinceRole("province_admin", "HN")}
	if _, err := useCase.RefreshToken(context.Background(), "refresh"); !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("non-admin provinceless refresh error = %v, want ErrProvinceUnavailable", err)
	}
}
