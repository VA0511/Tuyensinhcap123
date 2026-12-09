package registration_usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type provinceKey struct{}

type accountsStub struct {
	repository.AccountRepository
	existing  map[string]bool
	created   []*entity.Account
	roles     []*entity.AccountRole
	provinces []entity.Province
}

func (a *accountsStub) GetByUsername(_ context.Context, username string) (*entity.Account, error) {
	if a.existing[username] {
		return &entity.Account{}, nil
	}
	return nil, repository.ErrAccountNotFound
}
func (a *accountsStub) GetByEmail(context.Context, string) (*entity.Account, error) {
	return nil, repository.ErrAccountNotFound
}
func (a *accountsStub) Create(_ context.Context, account *entity.Account) error {
	account.ID = uuid.New()
	a.created = append(a.created, account)
	return nil
}
func (a *accountsStub) AddRole(_ context.Context, role *entity.AccountRole) error {
	a.roles = append(a.roles, role)
	return nil
}
func (a *accountsStub) ListActiveProvinces(context.Context) ([]entity.Province, error) {
	return a.provinces, nil
}

type cleanerStub struct {
	deleted []uuid.UUID
	audits  []repository.AuditEntry
}

func (c *cleanerStub) DeleteAccount(_ context.Context, id uuid.UUID) error {
	c.deleted = append(c.deleted, id)
	return nil
}
func (c *cleanerStub) WriteAuditLog(_ context.Context, entry repository.AuditEntry) error {
	c.audits = append(c.audits, entry)
	return nil
}

type studentsStub struct {
	err      error
	province string
	records  []repository.NewStudentRecord
}

func (s *studentsStub) CreateStudentRecord(ctx context.Context, record repository.NewStudentRecord) (string, error) {
	s.province, _ = ctx.Value(provinceKey{}).(string)
	if s.err != nil {
		return "", s.err
	}
	s.records = append(s.records, record)
	return "HS2026-TEST", nil
}

type routesStub map[string]bool

func (r routesStub) ResolveYear(_ context.Context, province, _ string) (string, error) {
	if !r[province] {
		return "", errors.New("no route")
	}
	return "2026-2027", nil
}

func newUseCase(accounts *accountsStub, cleaner *cleanerStub, students *studentsStub) RegistrationUseCase {
	return NewRegistrationUseCase(Dependencies{
		Accounts: accounts, Users: cleaner, Students: students,
		Routes:       routesStub{"HN": true},
		HashPassword: func(password string) (string, error) { return "hash:" + password, nil },
		WithProvince: func(ctx context.Context, code string) context.Context {
			return context.WithValue(ctx, provinceKey{}, code)
		},
		Now: func() time.Time { return time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC) },
	})
}

func validInput() RegisterStudentInput {
	return RegisterStudentInput{
		ProvinceCode: "hn", Username: "nguyenvana", Password: "secret123",
		LastName: " Nguyễn  Văn ", FirstName: "An", DateOfBirth: "2011-05-20", Gender: "male",
		Guardian: GuardianInput{
			FullName: " Nguyễn Thị  Lan ", Relationship: "Mother", Phone: "0909 123 456", Occupation: "Kế toán",
		},
	}
}

func TestRegisterStudentCreatesAccountRoleAndProvinceRecord(t *testing.T) {
	accounts := &accountsStub{provinces: []entity.Province{{Code: "HN", Name: "Hà Nội"}}}
	cleaner := &cleanerStub{}
	students := &studentsStub{}

	result, err := newUseCase(accounts, cleaner, students).RegisterStudent(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	if result.ProvinceCode != "HN" || result.StudentCode != "HS2026-TEST" || result.DisplayName != "Nguyễn Văn An" {
		t.Fatalf("result = %+v", result)
	}
	if len(accounts.created) != 1 || accounts.created[0].PasswordHash != "hash:secret123" {
		t.Fatalf("created accounts = %+v", accounts.created)
	}
	role := accounts.roles[0]
	if role.RoleCode != "student" || role.Scope != entity.RoleScopeProvince || *role.ProvinceCode != "HN" {
		t.Fatalf("role = %+v, want student in HN", role)
	}
	if students.province != "HN" || students.records[0].LastName != "Nguyễn Văn" || students.records[0].AccountID != result.AccountID {
		t.Fatalf("student record = %+v in %q", students.records, students.province)
	}
	guardian := students.records[0].Guardian
	if guardian == nil || guardian.FullName != "Nguyễn Thị Lan" || guardian.Relationship != "mother" ||
		*guardian.Phone != "0909 123 456" || *guardian.Occupation != "Kế toán" || guardian.Email != nil {
		t.Fatalf("guardian = %+v", guardian)
	}
	if len(cleaner.audits) != 1 || cleaner.audits[0].Action != "account.register" {
		t.Fatalf("audits = %+v", cleaner.audits)
	}
}

func TestRegisterStudentRejectsInvalidInput(t *testing.T) {
	for name, mutate := range map[string]func(*RegisterStudentInput){
		"missing province": func(i *RegisterStudentInput) { i.ProvinceCode = "" },
		"short password":   func(i *RegisterStudentInput) { i.Password = "123" },
		"bad username":     func(i *RegisterStudentInput) { i.Username = "a b" },
		"missing name":     func(i *RegisterStudentInput) { i.FirstName = " " },
		"bad birth date":   func(i *RegisterStudentInput) { i.DateOfBirth = "20/05/2011" },
		"future birth":     func(i *RegisterStudentInput) { i.DateOfBirth = "2027-01-01" },
		"bad gender":       func(i *RegisterStudentInput) { i.Gender = "x" },
		"missing guardian": func(i *RegisterStudentInput) { i.Guardian = GuardianInput{} },
		"guardian without phone": func(i *RegisterStudentInput) {
			i.Guardian.Phone = ""
		},
		"bad relationship":   func(i *RegisterStudentInput) { i.Guardian.Relationship = "uncle" },
		"bad guardian email": func(i *RegisterStudentInput) { i.Guardian.Email = "not-an-email" },
	} {
		t.Run(name, func(t *testing.T) {
			accounts := &accountsStub{provinces: []entity.Province{{Code: "HN"}}}
			input := validInput()
			mutate(&input)
			_, err := newUseCase(accounts, &cleanerStub{}, &studentsStub{}).RegisterStudent(context.Background(), input)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("error = %v, want a validation error", err)
			}
			if len(accounts.created) != 0 {
				t.Fatal("invalid registration created an account")
			}
		})
	}
}

func TestRegisterStudentRejectsTakenUsernameAndUnavailableProvince(t *testing.T) {
	accounts := &accountsStub{
		existing:  map[string]bool{"nguyenvana": true},
		provinces: []entity.Province{{Code: "HN"}, {Code: "HCM"}},
	}
	useCase := newUseCase(accounts, &cleanerStub{}, &studentsStub{})
	if _, err := useCase.RegisterStudent(context.Background(), validInput()); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("taken username error = %v", err)
	}

	input := validInput()
	input.Username = "other"
	input.ProvinceCode = "HCM" // active but not routed to a node
	if _, err := useCase.RegisterStudent(context.Background(), input); !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("unrouted province error = %v", err)
	}
	input.ProvinceCode = "DN" // not an active province
	if _, err := useCase.RegisterStudent(context.Background(), input); !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("unknown province error = %v", err)
	}
	if len(accounts.created) != 0 {
		t.Fatal("rejected registration created an account")
	}
}

func TestRegisterStudentRollsBackAccountWhenProvinceRecordFails(t *testing.T) {
	accounts := &accountsStub{provinces: []entity.Province{{Code: "HN"}}}
	cleaner := &cleanerStub{}
	students := &studentsStub{err: repository.ErrProvinceDatabaseUnavailable}

	_, err := newUseCase(accounts, cleaner, students).RegisterStudent(context.Background(), validInput())
	if !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("error = %v, want ErrProvinceUnavailable", err)
	}
	if len(cleaner.deleted) != 1 || cleaner.deleted[0] != accounts.created[0].ID {
		t.Fatalf("deleted = %v, want the created account", cleaner.deleted)
	}
}
