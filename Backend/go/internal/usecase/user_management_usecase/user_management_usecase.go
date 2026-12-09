// Package user_management_usecase implements the account-creation flow:
//
//	system_admin                      -> province_admin (one per province)
//	province_admin                    -> department_admin, district_admin, school_admin, teacher
//	department_admin / district_admin -> school_admin, teacher (schools in their scope)
//
// Nobody can create a system_admin, and every province-level administrator
// only manages accounts of the province selected at sign-in.
package user_management_usecase

import (
	"context"
	"errors"
	"log"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

var (
	ErrScopeMissing        = errors.New("administrator has no active assignment for this scope")
	ErrRoleNotAllowed      = errors.New("role cannot be created by this administrator")
	ErrUnitNotAllowed      = errors.New("unit is outside the administrator's scope or inactive")
	ErrUsernameTaken       = errors.New("username is already used")
	ErrEmailTaken          = errors.New("email is already used")
	ErrProvinceAdminExists = errors.New("province already has an administrator")
	ErrProvinceUnavailable = errors.New("province is unavailable")
	ErrUserNotFound        = errors.New("user not found")
	ErrUserOutOfScope      = errors.New("user is outside the administrator's scope")
	ErrSelfUpdate          = errors.New("administrators cannot change their own status")
)

// ValidationError reports invalid input; its message is safe to return to clients.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(message string) error { return &ValidationError{Message: message} }

// IsValidationError reports whether err is a ValidationError.
func IsValidationError(err error) (*ValidationError, bool) {
	var validationErr *ValidationError
	ok := errors.As(err, &validationErr)
	return validationErr, ok
}

const (
	actorSystem     = "system_admin"
	actorProvince   = "province_admin"
	actorDepartment = "department_admin"
	actorDistrict   = "district_admin"

	statusActive = "active"
	statusLocked = "locked"
)

var (
	usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,60}$`)
	emailPattern    = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	phonePattern    = regexp.MustCompile(`^[0-9+ .-]{8,20}$`)
)

// Actor is the authenticated administrator, taken from the access token.
type Actor struct {
	AccountID     uuid.UUID
	ProvinceCode  string
	IsSystemAdmin bool
	// ProvinceRoles are the actor's role codes in ProvinceCode.
	ProvinceRoles []string
}

type CreateUserInput struct {
	Username     string
	Password     string
	DisplayName  string
	Email        string
	Phone        string
	RoleCode     string
	ProvinceCode string // used by a system administrator creating a province admin
	UnitID       string
}

// RouteChecker reports whether a province can currently be routed to a node.
type RouteChecker interface {
	ResolveYear(ctx context.Context, provinceCode, yearCode string) (string, error)
}

type UserManagementUseCase interface {
	GetOptions(ctx context.Context, actor Actor) (*entity.UserManagementOptions, error)
	ListUsers(ctx context.Context, actor Actor, provinceFilter string) ([]entity.ManagedUser, error)
	CreateUser(ctx context.Context, actor Actor, input CreateUserInput) (*entity.ManagedUser, error)
	SetUserStatus(ctx context.Context, actor Actor, accountID uuid.UUID, status string) error
}

// Dependencies are the existing repositories and services the use case reuses.
type Dependencies struct {
	Accounts    repository.AccountRepository
	Sessions    repository.SessionRepository
	Users       repository.UserManagementRepository
	Assignments repository.AccountAssignmentRepository
	Province    repository.StudentRepository
	Routes      RouteChecker
	// HashPassword hashes a new account password (auth use case).
	HashPassword func(password string) (string, error)
	// WithProvince selects the province database for a request context.
	WithProvince func(ctx context.Context, provinceCode string) context.Context
	// OnStatusChanged, when set, is told about a lock or unlock (cache invalidation).
	OnStatusChanged func(ctx context.Context, accountID uuid.UUID)
}

type userManagementUseCase struct {
	deps Dependencies
}

func NewUserManagementUseCase(deps Dependencies) UserManagementUseCase {
	return &userManagementUseCase{deps: deps}
}

// scope is what an actor may do in one province.
type scope struct {
	level        string
	provinceCode string
	// creatable maps a role the actor may create to the unit type it needs.
	creatable map[string]string
	// units are the assignable units, keyed by ID.
	units map[uuid.UUID]entity.UserUnitOption
	// unitOrder keeps the units in display order.
	unitOrder []uuid.UUID
}

func (s *scope) managedRoles() []string {
	roles := make([]string, 0, len(s.creatable))
	for _, role := range []string{"province_admin", "department_admin", "district_admin", "school_admin", "teacher"} {
		if _, ok := s.creatable[role]; ok {
			roles = append(roles, role)
		}
	}
	return roles
}

func (s *scope) addUnit(unit entity.UserUnitOption) {
	if s.units == nil {
		s.units = map[uuid.UUID]entity.UserUnitOption{}
	}
	if _, exists := s.units[unit.ID]; !exists {
		s.unitOrder = append(s.unitOrder, unit.ID)
	}
	s.units[unit.ID] = unit
}

// resolveScope determines the actor's management level using the existing
// assignment lookups of the province database.
func (u *userManagementUseCase) resolveScope(ctx context.Context, actor Actor) (*scope, error) {
	if actor.IsSystemAdmin {
		return &scope{level: actorSystem, creatable: map[string]string{"province_admin": entity.UnitTypeProvince}}, nil
	}
	if actor.ProvinceCode == "" {
		return nil, ErrScopeMissing
	}

	result := &scope{provinceCode: actor.ProvinceCode}
	switch {
	case hasRole(actor.ProvinceRoles, actorProvince):
		if err := u.deps.Province.GetProvinceAdminAssignment(ctx, actor.AccountID); err != nil {
			return nil, scopeError(err)
		}
		result.level = actorProvince
		result.creatable = map[string]string{
			"department_admin": entity.UnitTypeDepartment,
			"district_admin":   entity.UnitTypeDistrict,
			"school_admin":     entity.UnitTypeSchool,
			"teacher":          entity.UnitTypeSchool,
		}
		units, err := u.deps.Province.ListProvinceAdminUnits(ctx)
		if err != nil {
			return nil, err
		}
		for _, unit := range units {
			result.addUnit(entity.UserUnitOption{ID: unit.ID, Code: unit.Code, Name: unit.Name, Type: unit.Type, IsActive: unit.IsActive})
		}
		schools, err := u.deps.Province.ListProvinceAdminSchools(ctx)
		if err != nil {
			return nil, err
		}
		for _, school := range schools {
			result.addUnit(entity.UserUnitOption{ID: school.ID, Code: school.Code, Name: school.Name, Type: entity.UnitTypeSchool, IsActive: school.IsActive})
		}

	case hasRole(actor.ProvinceRoles, actorDepartment):
		departmentID, err := u.deps.Province.GetDepartmentIDForAccount(ctx, actor.AccountID)
		if err != nil {
			return nil, scopeError(err)
		}
		result.level = actorDepartment
		result.creatable = map[string]string{"school_admin": entity.UnitTypeSchool, "teacher": entity.UnitTypeSchool}
		schools, err := u.deps.Province.ListDepartmentAdminSchools(ctx, departmentID)
		if err != nil {
			return nil, err
		}
		for _, school := range schools {
			result.addUnit(entity.UserUnitOption{ID: school.ID, Code: school.Code, Name: school.Name, Type: entity.UnitTypeSchool, IsActive: school.IsActive})
		}

	case hasRole(actor.ProvinceRoles, actorDistrict):
		districtID, err := u.deps.Province.GetDistrictIDForAccount(ctx, actor.AccountID)
		if err != nil {
			return nil, scopeError(err)
		}
		result.level = actorDistrict
		result.creatable = map[string]string{"school_admin": entity.UnitTypeSchool, "teacher": entity.UnitTypeSchool}
		schools, err := u.deps.Province.ListDistrictSchools(ctx, districtID)
		if err != nil {
			return nil, err
		}
		for _, school := range schools {
			result.addUnit(entity.UserUnitOption{ID: school.ID, Code: school.Code, Name: school.Name, Type: entity.UnitTypeSchool, IsActive: school.IsActive})
		}

	default:
		return nil, ErrScopeMissing
	}
	return result, nil
}

func scopeError(err error) error {
	switch {
	case errors.Is(err, repository.ErrProvinceAdminNotFound), errors.Is(err, repository.ErrAmbiguousProvinceAdmin),
		errors.Is(err, repository.ErrDepartmentAdminNotFound), errors.Is(err, repository.ErrAmbiguousDepartmentAdmin),
		errors.Is(err, repository.ErrDistrictAdminNotFound), errors.Is(err, repository.ErrAmbiguousDistrictAdmin):
		return ErrScopeMissing
	}
	return err
}

func (u *userManagementUseCase) GetOptions(ctx context.Context, actor Actor) (*entity.UserManagementOptions, error) {
	s, err := u.resolveScope(ctx, actor)
	if err != nil {
		return nil, err
	}
	options := &entity.UserManagementOptions{
		ActorRole:    s.level,
		ProvinceCode: s.provinceCode,
		Roles:        []entity.UserRoleOption{},
		Units:        []entity.UserUnitOption{},
		Provinces:    []entity.UserProvinceOption{},
	}
	for _, role := range s.managedRoles() {
		options.Roles = append(options.Roles, entity.UserRoleOption{RoleCode: role, UnitType: s.creatable[role]})
	}
	for _, id := range s.unitOrder {
		if unit := s.units[id]; unit.IsActive {
			options.Units = append(options.Units, unit)
		}
	}

	if s.level == actorSystem {
		provinces, err := u.deps.Accounts.ListActiveProvinces(ctx)
		if err != nil {
			return nil, err
		}
		for _, province := range provinces {
			count, err := u.deps.Users.CountActiveProvinceRole(ctx, "province_admin", province.Code)
			if err != nil {
				return nil, err
			}
			options.Provinces = append(options.Provinces, entity.UserProvinceOption{
				Code: province.Code, Name: province.Name, HasAdmin: count > 0,
			})
		}
	}
	return options, nil
}

func (u *userManagementUseCase) ListUsers(ctx context.Context, actor Actor, provinceFilter string) ([]entity.ManagedUser, error) {
	s, err := u.resolveScope(ctx, actor)
	if err != nil {
		return nil, err
	}

	if s.level == actorSystem {
		users, err := u.deps.Users.ListProvinceRoleUsers(ctx, normalizeCode(provinceFilter), s.managedRoles())
		if err != nil {
			return nil, err
		}
		for i := range users {
			users[i].UnitType = entity.UnitTypeProvince
			users[i].UnitName = users[i].ProvinceName
		}
		return users, nil
	}

	users, err := u.deps.Users.ListProvinceRoleUsers(ctx, s.provinceCode, s.managedRoles())
	if err != nil {
		return nil, err
	}
	assignments, err := u.assignmentIndex(ctx, s.managedRoles())
	if err != nil {
		return nil, err
	}

	visible := make([]entity.ManagedUser, 0, len(users))
	for _, user := range users {
		assignment, ok := assignments[assignmentKey{user.ID, user.RoleCode}]
		if ok {
			user.UnitType = assignment.UnitType
			user.UnitID = assignment.UnitID
			user.UnitName = assignment.UnitName
		}
		// Narrower administrators only see accounts of schools in their scope.
		if s.level != actorProvince && (!ok || !s.containsUnit(assignment.UnitID)) {
			continue
		}
		visible = append(visible, user)
	}
	return visible, nil
}

type assignmentKey struct {
	accountID uuid.UUID
	roleCode  string
}

// assignmentIndex returns one assignment per account and role, preferring an
// active one.
func (u *userManagementUseCase) assignmentIndex(ctx context.Context, roles []string) (map[assignmentKey]entity.UnitAssignment, error) {
	assignments, err := u.deps.Assignments.ListAssignments(ctx, roles)
	if err != nil {
		return nil, err
	}
	index := make(map[assignmentKey]entity.UnitAssignment, len(assignments))
	for _, assignment := range assignments {
		key := assignmentKey{assignment.AccountID, assignment.RoleCode}
		if existing, ok := index[key]; ok && existing.IsActive {
			continue
		}
		index[key] = assignment
	}
	return index, nil
}

func (s *scope) containsUnit(id *uuid.UUID) bool {
	if id == nil {
		return false
	}
	_, ok := s.units[*id]
	return ok
}

func (u *userManagementUseCase) CreateUser(ctx context.Context, actor Actor, input CreateUserInput) (*entity.ManagedUser, error) {
	s, err := u.resolveScope(ctx, actor)
	if err != nil {
		return nil, err
	}

	roleCode := strings.TrimSpace(input.RoleCode)
	unitType, allowed := s.creatable[roleCode]
	if !allowed {
		return nil, ErrRoleNotAllowed
	}
	fields, err := validateAccountFields(input)
	if err != nil {
		return nil, err
	}

	// Pick the target province and its database context.
	provinceCode := s.provinceCode
	provinceCtx := ctx
	if s.level == actorSystem {
		provinceCode = normalizeCode(input.ProvinceCode)
		if provinceCode == "" {
			return nil, invalid("Province is required")
		}
		if err := u.checkProvinceForAdmin(ctx, provinceCode); err != nil {
			return nil, err
		}
		provinceCtx = u.deps.WithProvince(ctx, provinceCode)
	}

	assignment := entity.NewUnitAssignment{RoleCode: roleCode}
	unitName := ""
	if unitType != entity.UnitTypeProvince {
		unit, err := s.unitFor(input.UnitID, unitType)
		if err != nil {
			return nil, err
		}
		unitID := unit.ID
		unitName = unit.Name
		switch unitType {
		case entity.UnitTypeDepartment:
			assignment.DepartmentID = &unitID
		case entity.UnitTypeDistrict:
			assignment.DistrictID = &unitID
		case entity.UnitTypeSchool:
			assignment.SchoolID = &unitID
		}
	}

	if err := u.ensureAvailable(ctx, fields.username, fields.email); err != nil {
		return nil, err
	}
	passwordHash, err := u.deps.HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	account := &entity.Account{
		Username: fields.username, Email: fields.email, PasswordHash: passwordHash,
		DisplayName: fields.displayName, Phone: fields.phone, Status: entity.AccountStatusActive,
	}
	if err := u.deps.Accounts.Create(ctx, account); err != nil {
		switch {
		case repository.IsUniqueViolation(err, "accounts_username_lower_uidx"):
			return nil, ErrUsernameTaken
		case repository.IsUniqueViolation(err, "accounts_email_lower_uidx"):
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	// The account, its central role and its provincial assignment live in two
	// databases; undo the account if a later step fails.
	province := provinceCode
	actorID := actor.AccountID
	if err := u.deps.Accounts.AddRole(ctx, &entity.AccountRole{
		AccountID: account.ID, RoleCode: roleCode, Scope: entity.RoleScopeProvince,
		ProvinceCode: &province, AssignedBy: &actorID,
	}); err != nil {
		u.rollbackAccount(ctx, account.ID)
		return nil, err
	}
	assignment.AccountID = account.ID
	if err := u.deps.Assignments.CreateAssignment(provinceCtx, assignment); err != nil {
		u.rollbackAccount(ctx, account.ID)
		if errors.Is(err, repository.ErrProvinceDatabaseUnavailable) {
			return nil, ErrProvinceUnavailable
		}
		return nil, err
	}

	u.audit(ctx, repository.AuditEntry{
		ActorAccountID: actor.AccountID, ProvinceCode: &province, Action: "account.create",
		EntityType: "account", EntityID: account.ID.String(),
		Details: map[string]any{"username": account.Username, "role_code": roleCode, "unit_type": unitType, "unit_name": unitName},
	})

	user := &entity.ManagedUser{
		ID: account.ID, Username: account.Username, DisplayName: account.DisplayName,
		Email: account.Email, Phone: account.Phone, Status: account.Status, RoleCode: roleCode,
		ProvinceCode: provinceCode, UnitType: unitType, UnitName: unitName, CreatedAt: account.CreatedAt,
	}
	if unitType != entity.UnitTypeProvince {
		user.UnitID = firstID(assignment.DepartmentID, assignment.DistrictID, assignment.SchoolID)
	}
	return user, nil
}

func (u *userManagementUseCase) checkProvinceForAdmin(ctx context.Context, provinceCode string) error {
	provinces, err := u.deps.Accounts.ListActiveProvinces(ctx)
	if err != nil {
		return err
	}
	active := false
	for _, province := range provinces {
		if strings.EqualFold(province.Code, provinceCode) {
			active = true
			break
		}
	}
	if !active {
		return ErrProvinceUnavailable
	}
	if u.deps.Routes != nil {
		if _, err := u.deps.Routes.ResolveYear(ctx, provinceCode, ""); err != nil {
			return ErrProvinceUnavailable
		}
	}
	count, err := u.deps.Users.CountActiveProvinceRole(ctx, "province_admin", provinceCode)
	if err != nil {
		return err
	}
	if count > 0 {
		return ErrProvinceAdminExists
	}
	return nil
}

func (s *scope) unitFor(rawID, unitType string) (entity.UserUnitOption, error) {
	id, err := uuid.Parse(strings.TrimSpace(rawID))
	if err != nil {
		return entity.UserUnitOption{}, invalid("Unit is required")
	}
	unit, ok := s.units[id]
	if !ok || unit.Type != unitType || !unit.IsActive {
		return entity.UserUnitOption{}, ErrUnitNotAllowed
	}
	return unit, nil
}

func (u *userManagementUseCase) ensureAvailable(ctx context.Context, username string, email *string) error {
	if _, err := u.deps.Accounts.GetByUsername(ctx, username); err == nil {
		return ErrUsernameTaken
	} else if !errors.Is(err, repository.ErrAccountNotFound) {
		return err
	}
	if email != nil {
		if _, err := u.deps.Accounts.GetByEmail(ctx, *email); err == nil {
			return ErrEmailTaken
		} else if !errors.Is(err, repository.ErrAccountNotFound) {
			return err
		}
	}
	return nil
}

func (u *userManagementUseCase) rollbackAccount(ctx context.Context, accountID uuid.UUID) {
	if err := u.deps.Users.DeleteAccount(ctx, accountID); err != nil {
		log.Printf("Unable to roll back partially created account %s: %v", accountID, err)
	}
}

func (u *userManagementUseCase) SetUserStatus(ctx context.Context, actor Actor, accountID uuid.UUID, status string) error {
	status = strings.ToLower(strings.TrimSpace(status))
	if status != statusActive && status != statusLocked {
		return invalid("Status must be active or locked")
	}
	if accountID == actor.AccountID {
		return ErrSelfUpdate
	}
	s, err := u.resolveScope(ctx, actor)
	if err != nil {
		return err
	}

	if _, err := u.deps.Accounts.GetByID(ctx, accountID); err != nil {
		if errors.Is(err, repository.ErrAccountNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	roles, err := u.deps.Accounts.GetRoles(ctx, accountID)
	if err != nil {
		return err
	}
	provinceCode, err := u.checkManageable(ctx, s, accountID, roles)
	if err != nil {
		return err
	}

	if err := u.deps.Users.SetAccountStatus(ctx, accountID, status); err != nil {
		if errors.Is(err, repository.ErrAccountNotFound) {
			return ErrUserNotFound
		}
		return err
	}
	if u.deps.OnStatusChanged != nil {
		u.deps.OnStatusChanged(ctx, accountID)
	}
	if status == statusLocked {
		// Locked accounts cannot refresh; requests are refused by the account guard.
		if err := u.deps.Sessions.RevokeAllForAccount(ctx, accountID); err != nil {
			log.Printf("Unable to revoke sessions of locked account %s: %v", accountID, err)
		}
	}
	u.audit(ctx, repository.AuditEntry{
		ActorAccountID: actor.AccountID, ProvinceCode: &provinceCode, Action: "account.status",
		EntityType: "account", EntityID: accountID.String(), Details: map[string]any{"status": status},
	})
	return nil
}

// checkManageable allows a status change only when every role of the target
// account is managed by the actor, so an administrator can never lock an
// account that also holds wider or foreign access.
func (u *userManagementUseCase) checkManageable(ctx context.Context, s *scope, accountID uuid.UUID, roles []entity.AccountRole) (string, error) {
	if len(roles) == 0 {
		return "", ErrUserOutOfScope
	}
	provinceCode := ""
	for _, role := range roles {
		if role.Scope != entity.RoleScopeProvince || role.ProvinceCode == nil {
			return "", ErrUserOutOfScope
		}
		if _, ok := s.creatable[role.RoleCode]; !ok {
			return "", ErrUserOutOfScope
		}
		if s.level != actorSystem && !strings.EqualFold(*role.ProvinceCode, s.provinceCode) {
			return "", ErrUserOutOfScope
		}
		if provinceCode != "" && !strings.EqualFold(provinceCode, *role.ProvinceCode) {
			return "", ErrUserOutOfScope
		}
		provinceCode = *role.ProvinceCode
	}

	if s.level == actorDepartment || s.level == actorDistrict {
		assignments, err := u.assignmentIndex(ctx, s.managedRoles())
		if err != nil {
			return "", err
		}
		for _, role := range roles {
			assignment, ok := assignments[assignmentKey{accountID, role.RoleCode}]
			if !ok || !s.containsUnit(assignment.UnitID) {
				return "", ErrUserOutOfScope
			}
		}
	}
	return provinceCode, nil
}

func (u *userManagementUseCase) audit(ctx context.Context, entry repository.AuditEntry) {
	if err := u.deps.Users.WriteAuditLog(ctx, entry); err != nil {
		log.Printf("Unable to write audit log %s: %v", entry.Action, err)
	}
}

type accountFields struct {
	username    string
	displayName string
	email       *string
	phone       *string
}

func validateAccountFields(input CreateUserInput) (accountFields, error) {
	fields := accountFields{username: strings.TrimSpace(input.Username)}
	if !usernamePattern.MatchString(fields.username) {
		return fields, invalid("Username must be 3-60 letters, digits, '.', '_' or '-'")
	}
	if len(input.Password) < 8 || len(input.Password) > 72 {
		return fields, invalid("Password must be 8-72 characters")
	}
	fields.displayName = strings.TrimSpace(input.DisplayName)
	if fields.displayName == "" || utf8.RuneCountInString(fields.displayName) > 200 {
		return fields, invalid("Display name is required (at most 200 characters)")
	}
	if email := strings.TrimSpace(input.Email); email != "" {
		if len(email) > 320 || !emailPattern.MatchString(email) {
			return fields, invalid("Email is invalid")
		}
		fields.email = &email
	}
	if phone := strings.TrimSpace(input.Phone); phone != "" {
		if !phonePattern.MatchString(phone) {
			return fields, invalid("Phone number is invalid")
		}
		fields.phone = &phone
	}
	return fields, nil
}

func hasRole(roles []string, roleCode string) bool {
	for _, role := range roles {
		if role == roleCode {
			return true
		}
	}
	return false
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

func firstID(ids ...*uuid.UUID) *uuid.UUID {
	for _, id := range ids {
		if id != nil {
			return id
		}
	}
	return nil
}
