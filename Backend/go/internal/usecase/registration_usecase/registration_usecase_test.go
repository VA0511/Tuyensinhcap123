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
	byID      map[uuid.UUID]*entity.Account
	emails    map[string]uuid.UUID // email -> account holding it
	updated   []entity.Account
}

func (a *accountsStub) GetByUsername(_ context.Context, username string) (*entity.Account, error) {
	if a.existing[username] {
		return &entity.Account{}, nil
	}
	return nil, repository.ErrAccountNotFound
}
func (a *accountsStub) GetByEmail(_ context.Context, email string) (*entity.Account, error) {
	if id, ok := a.emails[email]; ok {
		return &entity.Account{ID: id}, nil
	}
	return nil, repository.ErrAccountNotFound
}
func (a *accountsStub) GetByID(_ context.Context, id uuid.UUID) (*entity.Account, error) {
	if account, ok := a.byID[id]; ok {
		copied := *account
		return &copied, nil
	}
	return nil, repository.ErrAccountNotFound
}
func (a *accountsStub) Update(_ context.Context, account *entity.Account) error {
	a.updated = append(a.updated, *account)
	return nil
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

// studentsStub is the province nodes' student records.
type studentsStub struct {
	err        error
	province   string
	records    []repository.NewStudentRecord
	updateErrs map[string]error // province -> error of UpdateStudentRecord
	updated    map[string]repository.NewStudentRecord
}

func (s *studentsStub) UpdateStudentRecord(ctx context.Context, record repository.NewStudentRecord) error {
	province, _ := ctx.Value(provinceKey{}).(string)
	if err := s.updateErrs[province]; err != nil {
		return err
	}
	if s.updated == nil {
		s.updated = map[string]repository.NewStudentRecord{}
	}
	s.updated[province] = record
	return nil
}

func (s *studentsStub) CreateStudentRecord(ctx context.Context, record repository.NewStudentRecord) (string, error) {
	s.province, _ = ctx.Value(provinceKey{}).(string)
	if s.err != nil {
		return "", s.err
	}
	s.records = append(s.records, record)
	return "HS2026-TEST", nil
}

// studentAccountsStub is the gateway's student identities and provinces.
type studentAccountsStub struct {
	identities map[uuid.UUID]repository.StudentIdentity
	provinces  map[uuid.UUID][]repository.StudentProvince
	saveErr    error
	saved      []string // provinces passed to SaveProvince
}

func newStudentAccounts() *studentAccountsStub {
	return &studentAccountsStub{
		identities: map[uuid.UUID]repository.StudentIdentity{},
		provinces:  map[uuid.UUID][]repository.StudentProvince{},
	}
}

func (s *studentAccountsStub) SaveIdentity(_ context.Context, identity repository.StudentIdentity) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.identities[identity.AccountID] = identity
	return nil
}
func (s *studentAccountsStub) GetIdentity(_ context.Context, id uuid.UUID) (*repository.StudentIdentity, error) {
	identity, ok := s.identities[id]
	if !ok {
		return nil, repository.ErrStudentIdentityNotFound
	}
	return &identity, nil
}
func (s *studentAccountsStub) ListProvinces(_ context.Context, id uuid.UUID) ([]repository.StudentProvince, error) {
	return s.provinces[id], nil
}
func (s *studentAccountsStub) SaveProvince(_ context.Context, id uuid.UUID, province string, code *string) error {
	s.saved = append(s.saved, province)
	for _, existing := range s.provinces[id] {
		if existing.ProvinceCode == province {
			return nil
		}
	}
	s.provinces[id] = append(s.provinces[id], repository.StudentProvince{ProvinceCode: province, StudentCode: code})
	return nil
}

// profilesStub reads node student records, keyed by province.
type profilesStub map[string]*entity.StudentProfile

func (p profilesStub) GetProfile(ctx context.Context, _ uuid.UUID) (*entity.StudentProfile, error) {
	province, _ := ctx.Value(provinceKey{}).(string)
	if profile, ok := p[province]; ok {
		return profile, nil
	}
	return nil, repository.ErrStudentNotFound
}

type routesStub map[string]bool

func (r routesStub) ResolveYear(_ context.Context, province, _ string) (string, error) {
	if !r[province] {
		return "", errors.New("no route")
	}
	return "2026-2027", nil
}

type fixture struct {
	accounts        *accountsStub
	cleaner         *cleanerStub
	students        *studentsStub
	studentAccounts *studentAccountsStub
	profiles        profilesStub
}

func newFixture() *fixture {
	return &fixture{
		accounts: &accountsStub{provinces: []entity.Province{
			{Code: "HN", Name: "Hà Nội"}, {Code: "HCM", Name: "TP. Hồ Chí Minh"}, {Code: "DN", Name: "Đà Nẵng"},
		}},
		cleaner:         &cleanerStub{},
		students:        &studentsStub{},
		studentAccounts: newStudentAccounts(),
		profiles:        profilesStub{},
	}
}

func (f *fixture) useCase() RegistrationUseCase {
	return NewRegistrationUseCase(Dependencies{
		Accounts: f.accounts, Users: f.cleaner, Students: f.students,
		StudentAccounts: f.studentAccounts, Profiles: f.profiles,
		// DN is active but not routed to a node.
		Routes:       routesStub{"HN": true, "HCM": true},
		HashPassword: func(password string) (string, error) { return "hash:" + password, nil },
		WithProvince: func(ctx context.Context, code string) context.Context {
			return context.WithValue(ctx, provinceKey{}, code)
		},
		Now: func() time.Time { return time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC) },
	})
}

func validInput() RegisterStudentInput {
	return RegisterStudentInput{
		Username: "nguyenvana", Password: "secret123",
		LastName: " Nguyễn  Văn ", FirstName: "An", DateOfBirth: "2011-05-20", Gender: "male",
		Guardian: GuardianInput{
			FullName: " Nguyễn Thị  Lan ", Relationship: "Mother", Phone: "0909 123 456", Occupation: "Kế toán",
		},
	}
}

func TestRegisterStudentCreatesSharedAccountWithoutProvince(t *testing.T) {
	f := newFixture()
	result, err := f.useCase().RegisterStudent(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	if result.DisplayName != "Nguyễn Văn An" {
		t.Fatalf("result = %+v", result)
	}
	if len(f.accounts.created) != 1 || f.accounts.created[0].PasswordHash != "hash:secret123" {
		t.Fatalf("created accounts = %+v", f.accounts.created)
	}
	role := f.accounts.roles[0]
	if role.RoleCode != "student" || role.Scope != entity.RoleScopeGlobal || role.ProvinceCode != nil {
		t.Fatalf("role = %+v, want the global student role", role)
	}
	if len(f.students.records) != 0 {
		t.Fatalf("registration wrote %d student records to a province node", len(f.students.records))
	}
	identity := f.studentAccounts.identities[result.AccountID]
	if identity.LastName != "Nguyễn Văn" || identity.FirstName != "An" || *identity.Gender != "male" {
		t.Fatalf("identity = %+v", identity)
	}
	guardian := identity.Guardian
	if guardian == nil || guardian.FullName != "Nguyễn Thị Lan" || guardian.Relationship != "mother" ||
		*guardian.Phone != "0909 123 456" || *guardian.Occupation != "Kế toán" || guardian.Email != nil {
		t.Fatalf("guardian = %+v", guardian)
	}
	if len(f.cleaner.audits) != 1 || f.cleaner.audits[0].Action != "account.register" || f.cleaner.audits[0].ProvinceCode != nil {
		t.Fatalf("audits = %+v", f.cleaner.audits)
	}
}

func TestRegisterStudentRejectsInvalidInput(t *testing.T) {
	for name, mutate := range map[string]func(*RegisterStudentInput){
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
			f := newFixture()
			input := validInput()
			mutate(&input)
			_, err := f.useCase().RegisterStudent(context.Background(), input)
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("error = %v, want a validation error", err)
			}
			if len(f.accounts.created) != 0 {
				t.Fatal("invalid registration created an account")
			}
		})
	}
}

func TestRegisterStudentRejectsTakenUsername(t *testing.T) {
	f := newFixture()
	f.accounts.existing = map[string]bool{"nguyenvana": true}
	if _, err := f.useCase().RegisterStudent(context.Background(), validInput()); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("taken username error = %v", err)
	}
	if len(f.accounts.created) != 0 {
		t.Fatal("rejected registration created an account")
	}
}

func TestRegisterStudentRollsBackAccountWhenIdentityFails(t *testing.T) {
	f := newFixture()
	f.studentAccounts.saveErr = errors.New("gateway down")
	if _, err := f.useCase().RegisterStudent(context.Background(), validInput()); err == nil {
		t.Fatal("registration succeeded without saving the student's details")
	}
	if len(f.cleaner.deleted) != 1 || f.cleaner.deleted[0] != f.accounts.created[0].ID {
		t.Fatalf("deleted = %v, want the created account", f.cleaner.deleted)
	}
}

func TestEnrollStudentCreatesRecordInChosenProvince(t *testing.T) {
	f := newFixture()
	registered, err := f.useCase().RegisterStudent(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}

	if err := f.useCase().EnrollStudent(context.Background(), registered.AccountID, "hcm"); err != nil {
		t.Fatal(err)
	}
	if f.students.province != "HCM" || len(f.students.records) != 1 {
		t.Fatalf("records = %+v in %q, want one in HCM", f.students.records, f.students.province)
	}
	record := f.students.records[0]
	if record.AccountID != registered.AccountID || record.LastName != "Nguyễn Văn" ||
		record.Guardian == nil || record.Guardian.FullName != "Nguyễn Thị Lan" {
		t.Fatalf("record = %+v, want it built from the registration details", record)
	}
	provinces := f.studentAccounts.provinces[registered.AccountID]
	if len(provinces) != 1 || provinces[0].ProvinceCode != "HCM" || *provinces[0].StudentCode != "HS2026-TEST" {
		t.Fatalf("provinces = %+v", provinces)
	}

	// Choosing the province again creates nothing new.
	if err := f.useCase().EnrollStudent(context.Background(), registered.AccountID, "HCM"); err != nil {
		t.Fatal(err)
	}
	if len(f.students.records) != 1 {
		t.Fatalf("records = %d, want the existing record reused", len(f.students.records))
	}

	// Another province gets its own record from the same details.
	if err := f.useCase().EnrollStudent(context.Background(), registered.AccountID, "HN"); err != nil {
		t.Fatal(err)
	}
	if f.students.province != "HN" || len(f.students.records) != 2 {
		t.Fatalf("records = %d in %q, want a second record in HN", len(f.students.records), f.students.province)
	}
}

func TestEnrollStudentRejectsUnavailableProvince(t *testing.T) {
	f := newFixture()
	registered, err := f.useCase().RegisterStudent(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	for _, province := range []string{"DN", "XX", ""} {
		if err := f.useCase().EnrollStudent(context.Background(), registered.AccountID, province); !errors.Is(err, ErrProvinceUnavailable) {
			t.Fatalf("%q: error = %v, want ErrProvinceUnavailable", province, err)
		}
	}
	f.students.err = repository.ErrProvinceDatabaseUnavailable
	if err := f.useCase().EnrollStudent(context.Background(), registered.AccountID, "HN"); !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("node down: error = %v, want ErrProvinceUnavailable", err)
	}
	if len(f.studentAccounts.provinces[registered.AccountID]) != 0 {
		t.Fatal("a failed enrollment recorded the province")
	}
}

func TestEnrollStudentRecoversDetailsOfOlderAccounts(t *testing.T) {
	f := newFixture()
	accountID := uuid.New()
	// Registered before the gateway kept the details: only the HN record exists.
	f.studentAccounts.provinces[accountID] = []repository.StudentProvince{{ProvinceCode: "HN"}}
	phone := "0909000111"
	f.profiles["HN"] = &entity.StudentProfile{
		FirstName: "An", LastName: "Nguyễn", DateOfBirth: time.Date(2012, 4, 15, 0, 0, 0, 0, time.UTC),
		Guardian: &entity.StudentGuardian{FullName: "Nguyễn Thị Lan", Relationship: "mother", Phone: &phone},
	}

	if err := f.useCase().EnrollStudent(context.Background(), accountID, "HCM"); err != nil {
		t.Fatal(err)
	}
	if len(f.students.records) != 1 || f.students.province != "HCM" || f.students.records[0].FirstName != "An" ||
		f.students.records[0].Guardian == nil || *f.students.records[0].Guardian.Phone != phone {
		t.Fatalf("records = %+v in %q", f.students.records, f.students.province)
	}
	if identity, ok := f.studentAccounts.identities[accountID]; !ok || identity.LastName != "Nguyễn" {
		t.Fatalf("recovered details were not saved: %+v", identity)
	}

	// Without any record to recover from, the details are reported missing.
	if err := f.useCase().EnrollStudent(context.Background(), uuid.New(), "HCM"); !errors.Is(err, ErrStudentIdentityMissing) {
		t.Fatalf("error = %v, want ErrStudentIdentityMissing", err)
	}
}

func TestLastStudentProvinceSkipsUnavailableProvinces(t *testing.T) {
	f := newFixture()
	accountID := uuid.New()
	if province, err := f.useCase().LastStudentProvince(context.Background(), accountID); err != nil || province != "" {
		t.Fatalf("new account: province = %q, err = %v; want none", province, err)
	}
	f.studentAccounts.provinces[accountID] = []repository.StudentProvince{
		{ProvinceCode: "DN"}, // most recent, but not routed to a node any more
		{ProvinceCode: "hcm"},
	}
	if province, err := f.useCase().LastStudentProvince(context.Background(), accountID); err != nil || province != "HCM" {
		t.Fatalf("province = %q, err = %v; want HCM", province, err)
	}
}

func TestListStudentProvincesMarksEnrolledProvinces(t *testing.T) {
	f := newFixture()
	accountID := uuid.New()
	code := "HN-2026-0001"
	f.studentAccounts.provinces[accountID] = []repository.StudentProvince{{ProvinceCode: "HN", StudentCode: &code}}

	options, err := f.useCase().ListStudentProvinces(context.Background(), accountID)
	if err != nil {
		t.Fatal(err)
	}
	if len(options) != 2 { // DN has no node
		t.Fatalf("options = %+v, want HN and HCM", options)
	}
	if options[0].Code != "HN" || !options[0].Enrolled || *options[0].StudentCode != code ||
		options[1].Code != "HCM" || options[1].Enrolled {
		t.Fatalf("options = %+v", options)
	}
}
