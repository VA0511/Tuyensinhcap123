package registration_usecase

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/repository"
)

// StudentDetailsInput is the personal details a student enters at
// registration and may edit later. Dates use the YYYY-MM-DD format.
type StudentDetailsInput struct {
	LastName    string
	FirstName   string
	DateOfBirth string
	Gender      string
	Email       string
	Phone       string
	Guardian    GuardianInput
}

// StudentDetails is a student's personal details: the account's contact
// details and the identity kept with the shared account in the gateway.
type StudentDetails struct {
	LastName    string
	FirstName   string
	DateOfBirth *time.Time
	Gender      *string
	Email       *string
	Phone       *string
	Guardian    *repository.NewGuardianRecord
	// Complete is false when the account has no stored details yet (an older
	// account whose provincial record could not be read): the student fills
	// them in.
	Complete bool
}

// UpdatedStudentDetails is the result of an edit. UnsyncedProvinces lists the
// provinces whose student record could not be updated (node unavailable); the
// gateway details were saved and the edit can be repeated later.
type UpdatedStudentDetails struct {
	Details           StudentDetails
	UnsyncedProvinces []string
}

func (u *registrationUseCase) GetStudentDetails(ctx context.Context, accountID uuid.UUID) (*StudentDetails, error) {
	account, err := u.deps.Accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	details := &StudentDetails{Email: account.Email, Phone: account.Phone}

	enrolled, err := u.deps.StudentAccounts.ListProvinces(ctx, accountID)
	if err != nil {
		return nil, err
	}
	identity, err := u.studentIdentity(ctx, accountID, enrolled)
	if errors.Is(err, ErrStudentIdentityMissing) {
		return details, nil
	}
	if err != nil {
		return nil, err
	}
	dateOfBirth := identity.DateOfBirth
	details.LastName, details.FirstName = identity.LastName, identity.FirstName
	details.DateOfBirth, details.Gender = &dateOfBirth, identity.Gender
	details.Guardian, details.Complete = identity.Guardian, true
	return details, nil
}

func (u *registrationUseCase) UpdateStudentDetails(ctx context.Context, accountID uuid.UUID, input StudentDetailsInput) (*UpdatedStudentDetails, error) {
	fields, err := u.validateDetails(input)
	if err != nil {
		return nil, err
	}
	account, err := u.deps.Accounts.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if fields.email != nil && (account.Email == nil || !strings.EqualFold(*account.Email, *fields.email)) {
		other, err := u.deps.Accounts.GetByEmail(ctx, *fields.email)
		switch {
		case err == nil && other.ID != accountID:
			return nil, ErrEmailTaken
		case err != nil && !errors.Is(err, repository.ErrAccountNotFound):
			return nil, err
		}
	}

	identity := repository.StudentIdentity{
		AccountID: accountID, FirstName: fields.firstName, LastName: fields.lastName,
		DateOfBirth: fields.dateOfBirth, Gender: fields.gender, Guardian: &fields.guardian,
	}
	if err := u.deps.StudentAccounts.SaveIdentity(ctx, identity); err != nil {
		return nil, err
	}
	emailChanged := (account.Email == nil) != (fields.email == nil) ||
		(account.Email != nil && fields.email != nil && !strings.EqualFold(*account.Email, *fields.email))
	if emailChanged {
		account.EmailVerifiedAt = nil
	}
	account.DisplayName, account.Email, account.Phone = fields.displayName, fields.email, fields.phone
	if err := u.deps.Accounts.Update(ctx, account); err != nil {
		if repository.IsUniqueViolation(err, "accounts_email_lower_uidx") {
			return nil, ErrEmailTaken
		}
		return nil, err
	}

	// The student records in the province nodes were created from these
	// details: keep them in step.
	enrolled, err := u.deps.StudentAccounts.ListProvinces(ctx, accountID)
	if err != nil {
		return nil, err
	}
	unsynced := make([]string, 0)
	record := repository.NewStudentRecord{
		AccountID: accountID, FirstName: identity.FirstName, LastName: identity.LastName,
		DateOfBirth: identity.DateOfBirth, Gender: identity.Gender, Guardian: identity.Guardian,
	}
	for _, province := range enrolled {
		code := strings.ToUpper(strings.TrimSpace(province.ProvinceCode))
		err := u.deps.Students.UpdateStudentRecord(u.deps.WithProvince(ctx, code), record)
		switch {
		case err == nil, errors.Is(err, repository.ErrStudentNotFound):
			// A province without a record gets one from these details when chosen.
		default:
			log.Printf("Unable to update the %s student record of %s: %v", code, accountID, err)
			unsynced = append(unsynced, code)
		}
	}

	if err := u.deps.Users.WriteAuditLog(ctx, repository.AuditEntry{
		ActorAccountID: accountID, Action: "student.update_details",
		EntityType: "account", EntityID: accountID.String(),
		Details: map[string]any{"unsynced_provinces": unsynced},
	}); err != nil {
		log.Printf("Unable to write student details audit log: %v", err)
	}

	dateOfBirth := identity.DateOfBirth
	return &UpdatedStudentDetails{
		Details: StudentDetails{
			LastName: identity.LastName, FirstName: identity.FirstName, DateOfBirth: &dateOfBirth,
			Gender: identity.Gender, Email: account.Email, Phone: account.Phone,
			Guardian: identity.Guardian, Complete: true,
		},
		UnsyncedProvinces: unsynced,
	}, nil
}
