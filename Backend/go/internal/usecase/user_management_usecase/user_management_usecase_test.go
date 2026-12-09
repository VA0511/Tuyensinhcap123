package user_management_usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

var (
	schoolInDistrict  = uuid.MustParse("50000000-0000-4000-8000-000000000001")
	schoolOutDistrict = uuid.MustParse("50000000-0000-4000-8000-000000000002")
	inactiveSchool    = uuid.MustParse("50000000-0000-4000-8000-000000000003")
	departmentID      = uuid.MustParse("60000000-0000-4000-8000-000000000001")
	districtID        = uuid.MustParse("70000000-0000-4000-8000-000000000001")
)

type provinceStub struct {
	repository.StudentRepository
	provinceAdminErr error
	districtErr      error
}

func (p *provinceStub) GetProvinceAdminAssignment(context.Context, uuid.UUID) error {
	return p.provinceAdminErr
}
func (p *provinceStub) GetDistrictIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	return districtID, p.districtErr
}
func (p *provinceStub) GetDepartmentIDForAccount(context.Context, uuid.UUID) (uuid.UUID, error) {
	return departmentID, nil
}
func (p *provinceStub) ListProvinceAdminUnits(context.Context) ([]entity.AdminUnit, error) {
	return []entity.AdminUnit{
		{ID: departmentID, Name: "Phòng Khảo thí", Type: "department", IsActive: true},
		{ID: districtID, Name: "Quận Ba Đình", Type: "district", IsActive: true},
	}, nil
}
func (p *provinceStub) ListProvinceAdminSchools(context.Context) ([]entity.AdminSchool, error) {
	return []entity.AdminSchool{
		{ID: schoolInDistrict, Name: "THCS Ba Đình", IsActive: true},
		{ID: schoolOutDistrict, Name: "THPT Cầu Giấy", IsActive: true},
		{ID: inactiveSchool, Name: "Trường đã đóng", IsActive: false},
	}, nil
}
func (p *provinceStub) ListDistrictSchools(context.Context, uuid.UUID) ([]entity.DistrictSchool, error) {
	return []entity.DistrictSchool{{ID: schoolInDistrict, Name: "THCS Ba Đình", IsActive: true}}, nil
}
func (p *provinceStub) ListDepartmentAdminSchools(context.Context, uuid.UUID) ([]entity.AdminSchool, error) {
	return []entity.AdminSchool{{ID: schoolOutDistrict, Name: "THPT Cầu Giấy", IsActive: true}}, nil
}

type accountsStub struct {
	repository.AccountRepository
	existing  map[string]bool
	created   []*entity.Account
	roles     []*entity.AccountRole
	roleErr   error
	target    map[uuid.UUID][]entity.AccountRole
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
	account.CreatedAt = time.Now()
	a.created = append(a.created, account)
	return nil
}
func (a *accountsStub) AddRole(_ context.Context, role *entity.AccountRole) error {
	a.roles = append(a.roles, role)
	return a.roleErr
}
func (a *accountsStub) GetByID(_ context.Context, id uuid.UUID) (*entity.Account, error) {
	if _, ok := a.target[id]; !ok {
		return nil, repository.ErrAccountNotFound
	}
	return &entity.Account{ID: id}, nil
}
func (a *accountsStub) GetRoles(_ context.Context, id uuid.UUID) ([]entity.AccountRole, error) {
	return a.target[id], nil
}
func (a *accountsStub) ListActiveProvinces(context.Context) ([]entity.Province, error) {
	return a.provinces, nil
}

type usersStub struct {
	adminCount int
	deleted    []uuid.UUID
	statuses   map[uuid.UUID]string
	listed     []entity.ManagedUser
	audits     []repository.AuditEntry
}

func (u *usersStub) CountActiveProvinceRole(context.Context, string, string) (int, error) {
	return u.adminCount, nil
}
func (u *usersStub) ListProvinceRoleUsers(context.Context, string, []string) ([]entity.ManagedUser, error) {
	return append([]entity.ManagedUser(nil), u.listed...), nil
}
func (u *usersStub) SetAccountStatus(_ context.Context, id uuid.UUID, status string) error {
	if u.statuses == nil {
		u.statuses = map[uuid.UUID]string{}
	}
	u.statuses[id] = status
	return nil
}
func (u *usersStub) DeleteAccount(_ context.Context, id uuid.UUID) error {
	u.deleted = append(u.deleted, id)
	return nil
}
func (u *usersStub) WriteAuditLog(_ context.Context, entry repository.AuditEntry) error {
	u.audits = append(u.audits, entry)
	return nil
}

type assignmentsStub struct {
	created     []entity.NewUnitAssignment
	createErr   error
	createdIn   string
	assignments []entity.UnitAssignment
}

type provinceKey struct{}

func (a *assignmentsStub) CreateAssignment(ctx context.Context, assignment entity.NewUnitAssignment) error {
	a.createdIn, _ = ctx.Value(provinceKey{}).(string)
	a.created = append(a.created, assignment)
	return a.createErr
}
func (a *assignmentsStub) ListAssignments(context.Context, []string) ([]entity.UnitAssignment, error) {
	return a.assignments, nil
}

type sessionsStub struct {
	repository.SessionRepository
	revoked []uuid.UUID
}

func (s *sessionsStub) RevokeAllForAccount(_ context.Context, id uuid.UUID) error {
	s.revoked = append(s.revoked, id)
	return nil
}

type fixture struct {
	accounts    *accountsStub
	users       *usersStub
	assignments *assignmentsStub
	sessions    *sessionsStub
	province    *provinceStub
	useCase     UserManagementUseCase
}

func newFixture() *fixture {
	f := &fixture{
		accounts: &accountsStub{
			existing:  map[string]bool{"taken": true},
			target:    map[uuid.UUID][]entity.AccountRole{},
			provinces: []entity.Province{{Code: "HN", Name: "Hà Nội"}, {Code: "HP", Name: "Hải Phòng"}},
		},
		users:       &usersStub{},
		assignments: &assignmentsStub{},
		sessions:    &sessionsStub{},
		province:    &provinceStub{},
	}
	f.useCase = NewUserManagementUseCase(Dependencies{
		Accounts: f.accounts, Sessions: f.sessions, Users: f.users,
		Assignments: f.assignments, Province: f.province,
		HashPassword: func(string) (string, error) { return "hashed", nil },
		WithProvince: func(ctx context.Context, code string) context.Context {
			return context.WithValue(ctx, provinceKey{}, code)
		},
	})
	return f
}

var (
	systemAdmin   = Actor{AccountID: uuid.New(), IsSystemAdmin: true}
	provinceAdmin = Actor{AccountID: uuid.New(), ProvinceCode: "HN", ProvinceRoles: []string{"province_admin"}}
	districtAdmin = Actor{AccountID: uuid.New(), ProvinceCode: "HN", ProvinceRoles: []string{"district_admin"}}
	teacherActor  = Actor{AccountID: uuid.New(), ProvinceCode: "HN", ProvinceRoles: []string{"teacher"}}
)

func validInput(role, unit string) CreateUserInput {
	return CreateUserInput{
		Username: "new.user", Password: "secret123", DisplayName: "Người dùng mới",
		Email: "new@example.com", RoleCode: role, UnitID: unit,
	}
}

func TestSystemAdminCreatesOneProvinceAdminPerProvince(t *testing.T) {
	f := newFixture()
	input := validInput("province_admin", "")
	input.ProvinceCode = "hp"

	user, err := f.useCase.CreateUser(context.Background(), systemAdmin, input)
	if err != nil {
		t.Fatal(err)
	}
	role := f.accounts.roles[0]
	if role.RoleCode != "province_admin" || *role.ProvinceCode != "HP" || *role.AssignedBy != systemAdmin.AccountID {
		t.Fatalf("role = %+v", role)
	}
	assignment := f.assignments.created[0]
	if f.assignments.createdIn != "HP" || assignment.SchoolID != nil || assignment.DistrictID != nil || assignment.DepartmentID != nil {
		t.Fatalf("assignment %+v written to %q, want province-level row in HP", assignment, f.assignments.createdIn)
	}
	if user.UnitType != entity.UnitTypeProvince || len(f.users.audits) != 1 {
		t.Fatalf("user = %+v, audits = %d", user, len(f.users.audits))
	}

	f2 := newFixture()
	f2.users.adminCount = 1
	if _, err := f2.useCase.CreateUser(context.Background(), systemAdmin, input); !errors.Is(err, ErrProvinceAdminExists) {
		t.Fatalf("second admin error = %v, want ErrProvinceAdminExists", err)
	}
	input.ProvinceCode = "XX"
	if _, err := newFixture().useCase.CreateUser(context.Background(), systemAdmin, input); !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("unknown province error = %v, want ErrProvinceUnavailable", err)
	}
}

func TestRolesEachAdministratorMayCreate(t *testing.T) {
	for _, test := range []struct {
		name    string
		actor   Actor
		role    string
		unit    uuid.UUID
		wantErr error
	}{
		{name: "nobody creates a system admin", actor: systemAdmin, role: "system_admin", wantErr: ErrRoleNotAllowed},
		{name: "system admin does not create teachers", actor: systemAdmin, role: "teacher", unit: schoolInDistrict, wantErr: ErrRoleNotAllowed},
		{name: "province admin cannot create another province admin", actor: provinceAdmin, role: "province_admin", wantErr: ErrRoleNotAllowed},
		{name: "province admin creates department admin", actor: provinceAdmin, role: "department_admin", unit: departmentID},
		{name: "province admin creates district admin", actor: provinceAdmin, role: "district_admin", unit: districtID},
		{name: "province admin creates school admin", actor: provinceAdmin, role: "school_admin", unit: schoolOutDistrict},
		{name: "province admin creates teacher", actor: provinceAdmin, role: "teacher", unit: schoolInDistrict},
		{name: "unit type must match the role", actor: provinceAdmin, role: "teacher", unit: districtID, wantErr: ErrUnitNotAllowed},
		{name: "inactive school is rejected", actor: provinceAdmin, role: "teacher", unit: inactiveSchool, wantErr: ErrUnitNotAllowed},
		{name: "district admin creates teacher in own district", actor: districtAdmin, role: "teacher", unit: schoolInDistrict},
		{name: "district admin cannot use another district's school", actor: districtAdmin, role: "teacher", unit: schoolOutDistrict, wantErr: ErrUnitNotAllowed},
		{name: "district admin cannot create district admins", actor: districtAdmin, role: "district_admin", unit: districtID, wantErr: ErrRoleNotAllowed},
		{name: "teachers cannot create accounts", actor: teacherActor, role: "teacher", unit: schoolInDistrict, wantErr: ErrScopeMissing},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture()
			unit := ""
			if test.unit != uuid.Nil {
				unit = test.unit.String()
			}
			_, err := f.useCase.CreateUser(context.Background(), test.actor, validInput(test.role, unit))
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("CreateUser error = %v, want %v", err, test.wantErr)
			}
			if test.wantErr != nil {
				if len(f.accounts.created) != 0 {
					t.Fatal("rejected request created an account")
				}
				return
			}
			role := f.accounts.roles[0]
			if *role.ProvinceCode != "HN" || role.Scope != entity.RoleScopeProvince {
				t.Fatalf("role = %+v, want province role in HN", role)
			}
			if id := firstID(f.assignments.created[0].DepartmentID, f.assignments.created[0].DistrictID, f.assignments.created[0].SchoolID); id == nil || *id != test.unit {
				t.Fatalf("assignment unit = %v, want %v", id, test.unit)
			}
		})
	}
}

func TestProvinceAdminWithoutAssignmentCannotManageUsers(t *testing.T) {
	f := newFixture()
	f.province.provinceAdminErr = repository.ErrProvinceAdminNotFound
	if _, err := f.useCase.CreateUser(context.Background(), provinceAdmin, validInput("teacher", schoolInDistrict.String())); !errors.Is(err, ErrScopeMissing) {
		t.Fatalf("error = %v, want ErrScopeMissing", err)
	}
}

func TestCreateUserValidatesAndRollsBack(t *testing.T) {
	f := newFixture()
	input := validInput("teacher", schoolInDistrict.String())
	input.Username = "taken"
	if _, err := f.useCase.CreateUser(context.Background(), provinceAdmin, input); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("error = %v, want ErrUsernameTaken", err)
	}

	for _, bad := range []func(*CreateUserInput){
		func(in *CreateUserInput) { in.Password = "short" },
		func(in *CreateUserInput) { in.Username = "a b" },
		func(in *CreateUserInput) { in.DisplayName = " " },
		func(in *CreateUserInput) { in.Email = "not-an-email" },
		func(in *CreateUserInput) { in.UnitID = "" },
	} {
		input := validInput("teacher", schoolInDistrict.String())
		bad(&input)
		if _, err := f.useCase.CreateUser(context.Background(), provinceAdmin, input); err == nil {
			t.Fatalf("invalid input %+v was accepted", input)
		}
	}

	// The provincial assignment fails: the central account is removed.
	f = newFixture()
	f.assignments.createErr = repository.ErrProvinceDatabaseUnavailable
	if _, err := f.useCase.CreateUser(context.Background(), provinceAdmin, validInput("teacher", schoolInDistrict.String())); !errors.Is(err, ErrProvinceUnavailable) {
		t.Fatalf("error = %v, want ErrProvinceUnavailable", err)
	}
	if len(f.users.deleted) != 1 || f.users.deleted[0] != f.accounts.created[0].ID {
		t.Fatalf("deleted = %v, want rollback of the created account", f.users.deleted)
	}
}

func provinceRoles(province string, roles ...string) []entity.AccountRole {
	result := make([]entity.AccountRole, len(roles))
	for i, role := range roles {
		code := province
		result[i] = entity.AccountRole{RoleCode: role, Scope: entity.RoleScopeProvince, ProvinceCode: &code}
	}
	return result
}

func TestSetUserStatusStaysWithinScope(t *testing.T) {
	teacherHN := uuid.New()
	teacherOtherSchool := uuid.New()
	teacherHP := uuid.New()
	mixedAccess := uuid.New()
	globalAdmin := uuid.New()

	for _, test := range []struct {
		name    string
		actor   Actor
		target  uuid.UUID
		wantErr error
	}{
		{name: "province admin locks teacher", actor: provinceAdmin, target: teacherHN},
		{name: "teacher of another province", actor: provinceAdmin, target: teacherHP, wantErr: ErrUserOutOfScope},
		{name: "account with an unmanaged role", actor: provinceAdmin, target: mixedAccess, wantErr: ErrUserOutOfScope},
		{name: "system admin account", actor: provinceAdmin, target: globalAdmin, wantErr: ErrUserOutOfScope},
		{name: "district admin locks teacher in district", actor: districtAdmin, target: teacherHN},
		{name: "district admin and another district's teacher", actor: districtAdmin, target: teacherOtherSchool, wantErr: ErrUserOutOfScope},
		{name: "self", actor: provinceAdmin, target: provinceAdmin.AccountID, wantErr: ErrSelfUpdate},
		{name: "unknown user", actor: provinceAdmin, target: uuid.New(), wantErr: ErrUserNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newFixture()
			f.accounts.target[teacherHN] = provinceRoles("HN", "teacher")
			f.accounts.target[teacherOtherSchool] = provinceRoles("HN", "teacher")
			f.accounts.target[teacherHP] = provinceRoles("HP", "teacher")
			f.accounts.target[mixedAccess] = provinceRoles("HN", "teacher", "province_admin")
			f.accounts.target[globalAdmin] = []entity.AccountRole{{RoleCode: "system_admin", Scope: entity.RoleScopeGlobal}}
			f.assignments.assignments = []entity.UnitAssignment{
				{AccountID: teacherHN, RoleCode: "teacher", UnitType: "school", UnitID: &schoolInDistrict, IsActive: true},
				{AccountID: teacherOtherSchool, RoleCode: "teacher", UnitType: "school", UnitID: &schoolOutDistrict, IsActive: true},
			}

			err := f.useCase.SetUserStatus(context.Background(), test.actor, test.target, "locked")
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("SetUserStatus error = %v, want %v", err, test.wantErr)
			}
			if test.wantErr != nil {
				if len(f.users.statuses) != 0 {
					t.Fatal("rejected request changed a status")
				}
				return
			}
			if f.users.statuses[test.target] != "locked" || len(f.sessions.revoked) != 1 {
				t.Fatalf("status = %q, revoked = %v", f.users.statuses[test.target], f.sessions.revoked)
			}
		})
	}

	if err := newFixture().useCase.SetUserStatus(context.Background(), provinceAdmin, teacherHN, "deleted"); err == nil {
		t.Fatal("unknown status was accepted")
	}
}

func TestListUsersFiltersByScope(t *testing.T) {
	inDistrict := uuid.New()
	outDistrict := uuid.New()
	f := newFixture()
	f.users.listed = []entity.ManagedUser{
		{ID: inDistrict, RoleCode: "teacher", ProvinceCode: "HN"},
		{ID: outDistrict, RoleCode: "teacher", ProvinceCode: "HN"},
	}
	f.assignments.assignments = []entity.UnitAssignment{
		{AccountID: inDistrict, RoleCode: "teacher", UnitType: "school", UnitID: &schoolInDistrict, UnitName: "THCS Ba Đình", IsActive: true},
		{AccountID: outDistrict, RoleCode: "teacher", UnitType: "school", UnitID: &schoolOutDistrict, UnitName: "THPT Cầu Giấy", IsActive: true},
	}

	users, err := f.useCase.ListUsers(context.Background(), districtAdmin, "")
	if err != nil || len(users) != 1 || users[0].ID != inDistrict || users[0].UnitName != "THCS Ba Đình" {
		t.Fatalf("district users = %+v, %v", users, err)
	}
	users, err = f.useCase.ListUsers(context.Background(), provinceAdmin, "")
	if err != nil || len(users) != 2 {
		t.Fatalf("province users = %+v, %v", users, err)
	}
}

func TestOptionsDescribeCreatableRolesAndUnits(t *testing.T) {
	f := newFixture()
	f.users.adminCount = 0
	options, err := f.useCase.GetOptions(context.Background(), systemAdmin)
	if err != nil || len(options.Roles) != 1 || options.Roles[0].RoleCode != "province_admin" || len(options.Provinces) != 2 {
		t.Fatalf("system options = %+v, %v", options, err)
	}

	options, err = f.useCase.GetOptions(context.Background(), provinceAdmin)
	if err != nil || len(options.Roles) != 4 {
		t.Fatalf("province options = %+v, %v", options, err)
	}
	for _, unit := range options.Units {
		if unit.ID == inactiveSchool {
			t.Fatal("inactive school offered as an option")
		}
	}
}
