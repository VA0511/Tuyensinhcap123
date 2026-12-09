// Package registration_usecase lets students create their own shared account.
//
// A student account is not created by an administrator: the student registers
// once and chooses the province at that moment. The account gets the
// province-scoped "student" role and a student record in that province's
// database, so every later sign-in is routed to the same province without
// choosing it again. There are no parent accounts: the parent or guardian is
// entered at registration and stored as the student's primary guardian.
package registration_usecase

import (
	"context"
	"errors"
	"log"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

var (
	ErrUsernameTaken       = errors.New("username is already used")
	ErrEmailTaken          = errors.New("email is already used")
	ErrProvinceUnavailable = errors.New("province is unavailable")
)

// ValidationError reports invalid input; its message is safe to return to clients.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(message string) error { return &ValidationError{Message: message} }

const studentRole = "student"

var (
	usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,60}$`)
	emailPattern    = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	phonePattern    = regexp.MustCompile(`^[0-9+ .-]{8,20}$`)
	genders         = map[string]bool{"female": true, "male": true, "other": true, "unspecified": true}
	relationships   = map[string]bool{"mother": true, "father": true, "guardian": true, "other": true}
)

// GuardianInput is the student's parent or guardian.
type GuardianInput struct {
	FullName     string
	Relationship string // mother, father, guardian or other
	Phone        string
	Email        string
	Occupation   string
	Address      string
}

type RegisterStudentInput struct {
	ProvinceCode string
	Username     string
	Password     string
	LastName     string
	FirstName    string
	DateOfBirth  string // YYYY-MM-DD
	Gender       string
	Email        string
	Phone        string
	Guardian     GuardianInput
	IPAddress    string
}

type RegisteredStudent struct {
	AccountID    uuid.UUID
	Username     string
	DisplayName  string
	ProvinceCode string
	StudentCode  string
}

// RouteChecker reports whether a province can currently be routed to a node.
type RouteChecker interface {
	ResolveYear(ctx context.Context, provinceCode, yearCode string) (string, error)
}

// AccountCleaner removes an account whose registration did not complete and
// writes the audit log.
type AccountCleaner interface {
	DeleteAccount(ctx context.Context, accountID uuid.UUID) error
	WriteAuditLog(ctx context.Context, entry repository.AuditEntry) error
}

type Dependencies struct {
	Accounts repository.AccountRepository
	Users    AccountCleaner
	Students repository.StudentRegistrationRepository
	Routes   RouteChecker
	// HashPassword hashes the new account password (auth use case).
	HashPassword func(password string) (string, error)
	// WithProvince selects the province database for a request context.
	WithProvince func(ctx context.Context, provinceCode string) context.Context
	// Now returns the current time (tests may override it).
	Now func() time.Time
}

type RegistrationUseCase interface {
	RegisterStudent(ctx context.Context, input RegisterStudentInput) (*RegisteredStudent, error)
}

type registrationUseCase struct {
	deps Dependencies
}

func NewRegistrationUseCase(deps Dependencies) RegistrationUseCase {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	return &registrationUseCase{deps: deps}
}

type studentFields struct {
	provinceCode string
	username     string
	firstName    string
	lastName     string
	displayName  string
	dateOfBirth  time.Time
	gender       *string
	email        *string
	phone        *string
	guardian     repository.NewGuardianRecord
}

func (u *registrationUseCase) RegisterStudent(ctx context.Context, input RegisterStudentInput) (*RegisteredStudent, error) {
	fields, err := u.validate(input)
	if err != nil {
		return nil, err
	}
	if err := u.checkProvince(ctx, fields.provinceCode); err != nil {
		return nil, err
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

	// The account and its role live in the central database, the student
	// record in the province database: undo the account if a step fails.
	province := fields.provinceCode
	if err := u.deps.Accounts.AddRole(ctx, &entity.AccountRole{
		AccountID: account.ID, RoleCode: studentRole, Scope: entity.RoleScopeProvince, ProvinceCode: &province,
	}); err != nil {
		u.rollback(ctx, account.ID)
		return nil, err
	}
	studentCode, err := u.deps.Students.CreateStudentRecord(u.deps.WithProvince(ctx, province), repository.NewStudentRecord{
		AccountID: account.ID, FirstName: fields.firstName, LastName: fields.lastName,
		DateOfBirth: fields.dateOfBirth, Gender: fields.gender, Guardian: &fields.guardian,
	})
	if err != nil {
		u.rollback(ctx, account.ID)
		if errors.Is(err, repository.ErrProvinceDatabaseUnavailable) {
			return nil, ErrProvinceUnavailable
		}
		return nil, err
	}

	if err := u.deps.Users.WriteAuditLog(ctx, repository.AuditEntry{
		ActorAccountID: account.ID, ProvinceCode: &province, Action: "account.register",
		EntityType: "account", EntityID: account.ID.String(), IPAddress: input.IPAddress,
		Details: map[string]any{"username": account.Username, "role_code": studentRole, "student_code": studentCode},
	}); err != nil {
		log.Printf("Unable to write registration audit log: %v", err)
	}

	return &RegisteredStudent{
		AccountID: account.ID, Username: account.Username, DisplayName: account.DisplayName,
		ProvinceCode: province, StudentCode: studentCode,
	}, nil
}

func (u *registrationUseCase) validate(input RegisterStudentInput) (studentFields, error) {
	fields := studentFields{
		provinceCode: strings.ToUpper(strings.TrimSpace(input.ProvinceCode)),
		username:     strings.TrimSpace(input.Username),
		lastName:     strings.Join(strings.Fields(input.LastName), " "),
		firstName:    strings.Join(strings.Fields(input.FirstName), " "),
	}
	if fields.provinceCode == "" {
		return fields, invalid("Province is required")
	}
	if !usernamePattern.MatchString(fields.username) {
		return fields, invalid("Username must be 3-60 letters, digits, '.', '_' or '-'")
	}
	if len(input.Password) < 8 || len(input.Password) > 72 {
		return fields, invalid("Password must be 8-72 characters")
	}
	if fields.lastName == "" || fields.firstName == "" ||
		utf8.RuneCountInString(fields.lastName) > 120 || utf8.RuneCountInString(fields.firstName) > 120 {
		return fields, invalid("Last name and first name are required (at most 120 characters each)")
	}
	fields.displayName = fields.lastName + " " + fields.firstName

	dateOfBirth, err := time.Parse("2006-01-02", strings.TrimSpace(input.DateOfBirth))
	if err != nil {
		return fields, invalid("Date of birth must use the YYYY-MM-DD format")
	}
	now := u.deps.Now()
	if !dateOfBirth.Before(now) || dateOfBirth.Before(now.AddDate(-30, 0, 0)) {
		return fields, invalid("Date of birth is invalid")
	}
	fields.dateOfBirth = dateOfBirth

	if gender := strings.ToLower(strings.TrimSpace(input.Gender)); gender != "" {
		if !genders[gender] {
			return fields, invalid("Gender is invalid")
		}
		fields.gender = &gender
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

	guardian, err := validateGuardian(input.Guardian)
	if err != nil {
		return fields, err
	}
	fields.guardian = guardian
	return fields, nil
}

// validateGuardian requires the guardian's name, relationship and phone; the
// other contact details are optional.
func validateGuardian(input GuardianInput) (repository.NewGuardianRecord, error) {
	guardian := repository.NewGuardianRecord{
		FullName:     strings.Join(strings.Fields(input.FullName), " "),
		Relationship: strings.ToLower(strings.TrimSpace(input.Relationship)),
	}
	if guardian.FullName == "" || utf8.RuneCountInString(guardian.FullName) > 250 {
		return guardian, invalid("Guardian name is required (at most 250 characters)")
	}
	if !relationships[guardian.Relationship] {
		return guardian, invalid("Guardian relationship must be mother, father, guardian or other")
	}
	phone := strings.TrimSpace(input.Phone)
	if !phonePattern.MatchString(phone) {
		return guardian, invalid("Guardian phone number is required and must be valid")
	}
	guardian.Phone = &phone
	if email := strings.TrimSpace(input.Email); email != "" {
		if len(email) > 320 || !emailPattern.MatchString(email) {
			return guardian, invalid("Guardian email is invalid")
		}
		guardian.Email = &email
	}
	if occupation := strings.TrimSpace(input.Occupation); occupation != "" {
		if utf8.RuneCountInString(occupation) > 100 {
			return guardian, invalid("Guardian occupation is at most 100 characters")
		}
		guardian.Occupation = &occupation
	}
	if address := strings.TrimSpace(input.Address); address != "" {
		if utf8.RuneCountInString(address) > 500 {
			return guardian, invalid("Guardian address is at most 500 characters")
		}
		guardian.Address = &address
	}
	return guardian, nil
}

// checkProvince accepts only an active province routed to a database node.
func (u *registrationUseCase) checkProvince(ctx context.Context, provinceCode string) error {
	provinces, err := u.deps.Accounts.ListActiveProvinces(ctx)
	if err != nil {
		return err
	}
	for _, province := range provinces {
		if !strings.EqualFold(province.Code, provinceCode) {
			continue
		}
		if u.deps.Routes != nil {
			if _, err := u.deps.Routes.ResolveYear(ctx, provinceCode, ""); err != nil {
				return ErrProvinceUnavailable
			}
		}
		return nil
	}
	return ErrProvinceUnavailable
}

func (u *registrationUseCase) ensureAvailable(ctx context.Context, username string, email *string) error {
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

func (u *registrationUseCase) rollback(ctx context.Context, accountID uuid.UUID) {
	if err := u.deps.Users.DeleteAccount(ctx, accountID); err != nil {
		log.Printf("Unable to roll back partially registered account %s: %v", accountID, err)
	}
}
