// Package registration_usecase manages the shared student accounts.
//
// A student account is not created by an administrator: the student registers
// once, without choosing a province. The account gets the global "student"
// role, and the personal details entered at registration (date of birth,
// gender, parent or guardian) are kept with it in the gateway.
//
// The province is chosen when the student applies for admission: EnrollStudent
// creates the student record in that province's node from those details and
// records the province in the gateway, so later sign-ins reopen it. The
// student record, applications and results stay in the province nodes. There
// are no parent accounts: the parent or guardian is the student's primary
// guardian in each node.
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
	// ErrStudentIdentityMissing is returned when a student must be enrolled in
	// a province but neither the gateway nor any node holds their details.
	ErrStudentIdentityMissing = errors.New("student personal details are missing")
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
	Username    string
	Password    string
	LastName    string
	FirstName   string
	DateOfBirth string // YYYY-MM-DD
	Gender      string
	Email       string
	Phone       string
	Guardian    GuardianInput
	IPAddress   string
}

type RegisteredStudent struct {
	AccountID   uuid.UUID
	Username    string
	DisplayName string
}

// StudentProvinceOption is a province a student may apply in.
type StudentProvinceOption struct {
	Code string
	Name string
	// Enrolled is true when the province node already holds the student's record.
	Enrolled    bool
	StudentCode *string
}

// ProfileReader reads a student record from the province node selected by the
// context; it is used to recover the details of older accounts.
type ProfileReader interface {
	GetProfile(ctx context.Context, accountID uuid.UUID) (*entity.StudentProfile, error)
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
	// Students writes student records to the province nodes.
	Students repository.StudentRegistrationRepository
	// StudentAccounts keeps identities and provinces of student accounts in the gateway.
	StudentAccounts repository.StudentAccountRepository
	// Profiles reads student records from the province nodes.
	Profiles ProfileReader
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
	// EnrollStudent makes sure the province node holds the student's record,
	// creating it from the gateway details the first time, and marks the
	// province as the one used last.
	EnrollStudent(ctx context.Context, accountID uuid.UUID, provinceCode string) error
	// LastStudentProvince returns the available province the student used
	// last, or "" when there is none.
	LastStudentProvince(ctx context.Context, accountID uuid.UUID) (string, error)
	// ListStudentProvinces lists the provinces a student may apply in.
	ListStudentProvinces(ctx context.Context, accountID uuid.UUID) ([]StudentProvinceOption, error)
	// GetStudentDetails returns the student's personal details.
	GetStudentDetails(ctx context.Context, accountID uuid.UUID) (*StudentDetails, error)
	// UpdateStudentDetails saves edited personal details in the gateway and
	// updates the student records in every province the student applied in.
	UpdateStudentDetails(ctx context.Context, accountID uuid.UUID, input StudentDetailsInput) (*UpdatedStudentDetails, error)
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
	username    string
	firstName   string
	lastName    string
	displayName string
	dateOfBirth time.Time
	gender      *string
	email       *string
	phone       *string
	guardian    repository.NewGuardianRecord
}

func (u *registrationUseCase) RegisterStudent(ctx context.Context, input RegisterStudentInput) (*RegisteredStudent, error) {
	fields, err := u.validate(input)
	if err != nil {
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

	// The shared account holds the global student role and the personal
	// details; no province node is written until the student applies.
	if err := u.deps.Accounts.AddRole(ctx, &entity.AccountRole{
		AccountID: account.ID, RoleCode: studentRole, Scope: entity.RoleScopeGlobal,
	}); err != nil {
		u.rollback(ctx, account.ID)
		return nil, err
	}
	if err := u.deps.StudentAccounts.SaveIdentity(ctx, repository.StudentIdentity{
		AccountID: account.ID, FirstName: fields.firstName, LastName: fields.lastName,
		DateOfBirth: fields.dateOfBirth, Gender: fields.gender, Guardian: &fields.guardian,
	}); err != nil {
		u.rollback(ctx, account.ID)
		return nil, err
	}

	if err := u.deps.Users.WriteAuditLog(ctx, repository.AuditEntry{
		ActorAccountID: account.ID, Action: "account.register",
		EntityType: "account", EntityID: account.ID.String(), IPAddress: input.IPAddress,
		Details: map[string]any{"username": account.Username, "role_code": studentRole},
	}); err != nil {
		log.Printf("Unable to write registration audit log: %v", err)
	}

	return &RegisteredStudent{AccountID: account.ID, Username: account.Username, DisplayName: account.DisplayName}, nil
}

func (u *registrationUseCase) EnrollStudent(ctx context.Context, accountID uuid.UUID, provinceCode string) error {
	provinceCode = strings.ToUpper(strings.TrimSpace(provinceCode))
	if err := u.checkProvince(ctx, provinceCode); err != nil {
		return err
	}
	enrolled, err := u.deps.StudentAccounts.ListProvinces(ctx, accountID)
	if err != nil {
		return err
	}
	for _, province := range enrolled {
		if strings.EqualFold(province.ProvinceCode, provinceCode) {
			return u.deps.StudentAccounts.SaveProvince(ctx, accountID, provinceCode, nil)
		}
	}

	identity, err := u.studentIdentity(ctx, accountID, enrolled)
	if err != nil {
		return err
	}
	var studentCode *string
	code, err := u.deps.Students.CreateStudentRecord(u.deps.WithProvince(ctx, provinceCode), repository.NewStudentRecord{
		AccountID: accountID, FirstName: identity.FirstName, LastName: identity.LastName,
		DateOfBirth: identity.DateOfBirth, Gender: identity.Gender, Guardian: identity.Guardian,
	})
	switch {
	case err == nil:
		studentCode = &code
	case errors.Is(err, repository.ErrStudentRecordExists):
		// The node already holds the record (e.g. created before the gateway
		// tracked provinces): only record the province.
	case errors.Is(err, repository.ErrProvinceDatabaseUnavailable):
		return ErrProvinceUnavailable
	default:
		return err
	}
	if err := u.deps.StudentAccounts.SaveProvince(ctx, accountID, provinceCode, studentCode); err != nil {
		return err
	}

	details := map[string]any{"province_code": provinceCode}
	if studentCode != nil {
		details["student_code"] = *studentCode
	}
	if err := u.deps.Users.WriteAuditLog(ctx, repository.AuditEntry{
		ActorAccountID: accountID, ProvinceCode: &provinceCode, Action: "student.enroll",
		EntityType: "account", EntityID: accountID.String(), Details: details,
	}); err != nil {
		log.Printf("Unable to write enrollment audit log: %v", err)
	}
	return nil
}

// studentIdentity returns the student's details from the gateway. Accounts
// registered before the details were kept there are recovered from the record
// in a province they already use, and the details are saved for next time.
func (u *registrationUseCase) studentIdentity(ctx context.Context, accountID uuid.UUID, enrolled []repository.StudentProvince) (*repository.StudentIdentity, error) {
	identity, err := u.deps.StudentAccounts.GetIdentity(ctx, accountID)
	if err == nil {
		return identity, nil
	}
	if !errors.Is(err, repository.ErrStudentIdentityNotFound) {
		return nil, err
	}
	if u.deps.Profiles == nil {
		return nil, ErrStudentIdentityMissing
	}
	for _, province := range enrolled {
		code := strings.ToUpper(strings.TrimSpace(province.ProvinceCode))
		profile, err := u.deps.Profiles.GetProfile(u.deps.WithProvince(ctx, code), accountID)
		if err != nil {
			log.Printf("Unable to read the %s student record of %s: %v", province.ProvinceCode, accountID, err)
			continue
		}
		recovered := repository.StudentIdentity{
			AccountID: accountID, FirstName: profile.FirstName, LastName: profile.LastName,
			DateOfBirth: profile.DateOfBirth, Gender: profile.Gender,
		}
		if guardian := profile.Guardian; guardian != nil && relationships[guardian.Relationship] {
			recovered.Guardian = &repository.NewGuardianRecord{
				FullName: guardian.FullName, Relationship: guardian.Relationship, Phone: guardian.Phone,
				Email: guardian.Email, Occupation: guardian.Occupation, Address: guardian.Address,
			}
		}
		if err := u.deps.StudentAccounts.SaveIdentity(ctx, recovered); err != nil {
			return nil, err
		}
		return &recovered, nil
	}
	return nil, ErrStudentIdentityMissing
}

func (u *registrationUseCase) LastStudentProvince(ctx context.Context, accountID uuid.UUID) (string, error) {
	enrolled, err := u.deps.StudentAccounts.ListProvinces(ctx, accountID)
	if err != nil {
		return "", err
	}
	for _, province := range enrolled {
		code := strings.ToUpper(strings.TrimSpace(province.ProvinceCode))
		err := u.checkProvince(ctx, code)
		if err == nil {
			return code, nil
		}
		if !errors.Is(err, ErrProvinceUnavailable) {
			return "", err
		}
	}
	return "", nil
}

func (u *registrationUseCase) ListStudentProvinces(ctx context.Context, accountID uuid.UUID) ([]StudentProvinceOption, error) {
	provinces, err := u.deps.Accounts.ListActiveProvinces(ctx)
	if err != nil {
		return nil, err
	}
	enrolled, err := u.deps.StudentAccounts.ListProvinces(ctx, accountID)
	if err != nil {
		return nil, err
	}
	codes := make(map[string]*string, len(enrolled))
	for _, province := range enrolled {
		codes[strings.ToUpper(province.ProvinceCode)] = province.StudentCode
	}

	options := make([]StudentProvinceOption, 0, len(provinces))
	for _, province := range provinces {
		if u.deps.Routes != nil {
			if _, err := u.deps.Routes.ResolveYear(ctx, province.Code, ""); err != nil {
				continue
			}
		}
		studentCode, ok := codes[strings.ToUpper(province.Code)]
		options = append(options, StudentProvinceOption{
			Code: province.Code, Name: province.Name, Enrolled: ok, StudentCode: studentCode,
		})
	}
	return options, nil
}

func (u *registrationUseCase) validate(input RegisterStudentInput) (studentFields, error) {
	username := strings.TrimSpace(input.Username)
	if !usernamePattern.MatchString(username) {
		return studentFields{}, invalid("Username must be 3-60 letters, digits, '.', '_' or '-'")
	}
	if len(input.Password) < 8 || len(input.Password) > 72 {
		return studentFields{}, invalid("Password must be 8-72 characters")
	}
	fields, err := u.validateDetails(StudentDetailsInput{
		LastName: input.LastName, FirstName: input.FirstName, DateOfBirth: input.DateOfBirth,
		Gender: input.Gender, Email: input.Email, Phone: input.Phone, Guardian: input.Guardian,
	})
	fields.username = username
	return fields, err
}

// validateDetails checks the personal details entered at registration or
// when the student edits them.
func (u *registrationUseCase) validateDetails(input StudentDetailsInput) (studentFields, error) {
	fields := studentFields{
		lastName:  strings.Join(strings.Fields(input.LastName), " "),
		firstName: strings.Join(strings.Fields(input.FirstName), " "),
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
	if provinceCode == "" {
		return ErrProvinceUnavailable
	}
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
