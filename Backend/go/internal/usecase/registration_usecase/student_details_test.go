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

func detailsInput() StudentDetailsInput {
	return StudentDetailsInput{
		LastName: "Lê  Thị", FirstName: "Hoa", DateOfBirth: "2011-09-02", Gender: "female",
		Email: "hoa@example.com", Phone: "0911 222 333",
		Guardian: GuardianInput{FullName: "Lê Văn Nam", Relationship: "father", Phone: "0988777666"},
	}
}

// registeredStudent registers a student enrolled in HN and HCM.
func registeredStudent(t *testing.T, f *fixture) uuid.UUID {
	t.Helper()
	registered, err := f.useCase().RegisterStudent(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	f.accounts.byID = map[uuid.UUID]*entity.Account{registered.AccountID: f.accounts.created[0]}
	for _, province := range []string{"HN", "HCM"} {
		if err := f.useCase().EnrollStudent(context.Background(), registered.AccountID, province); err != nil {
			t.Fatal(err)
		}
	}
	return registered.AccountID
}

func TestUpdateStudentDetailsSavesGatewayAndEveryProvince(t *testing.T) {
	f := newFixture()
	accountID := registeredStudent(t, f)

	updated, err := f.useCase().UpdateStudentDetails(context.Background(), accountID, detailsInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.UnsyncedProvinces) != 0 {
		t.Fatalf("unsynced = %v", updated.UnsyncedProvinces)
	}
	identity := f.studentAccounts.identities[accountID]
	if identity.LastName != "Lê Thị" || identity.FirstName != "Hoa" || *identity.Gender != "female" ||
		!identity.DateOfBirth.Equal(time.Date(2011, 9, 2, 0, 0, 0, 0, time.UTC)) ||
		identity.Guardian.FullName != "Lê Văn Nam" || identity.Guardian.Relationship != "father" {
		t.Fatalf("identity = %+v", identity)
	}
	account := f.accounts.updated[0]
	if account.DisplayName != "Lê Thị Hoa" || *account.Email != "hoa@example.com" || *account.Phone != "0911 222 333" {
		t.Fatalf("account = %+v", account)
	}
	for _, province := range []string{"HN", "HCM"} {
		record, ok := f.students.updated[province]
		if !ok || record.AccountID != accountID || record.FirstName != "Hoa" || record.Guardian.FullName != "Lê Văn Nam" {
			t.Fatalf("%s record = %+v, want the edited details", province, record)
		}
	}
	if !updated.Details.Complete || updated.Details.LastName != "Lê Thị" {
		t.Fatalf("details = %+v", updated.Details)
	}
}

func TestUpdateStudentDetailsReportsUnavailableProvinces(t *testing.T) {
	f := newFixture()
	accountID := registeredStudent(t, f)
	f.students.updateErrs = map[string]error{
		"HN":  repository.ErrProvinceDatabaseUnavailable,
		"HCM": repository.ErrStudentNotFound, // no record there: nothing to update
	}

	updated, err := f.useCase().UpdateStudentDetails(context.Background(), accountID, detailsInput())
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.UnsyncedProvinces) != 1 || updated.UnsyncedProvinces[0] != "HN" {
		t.Fatalf("unsynced = %v, want HN", updated.UnsyncedProvinces)
	}
	if f.studentAccounts.identities[accountID].FirstName != "Hoa" {
		t.Fatal("the gateway details were not saved")
	}
}

func TestUpdateStudentDetailsRejections(t *testing.T) {
	f := newFixture()
	accountID := registeredStudent(t, f)

	f.accounts.emails = map[string]uuid.UUID{"hoa@example.com": uuid.New()}
	if _, err := f.useCase().UpdateStudentDetails(context.Background(), accountID, detailsInput()); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("error = %v, want ErrEmailTaken", err)
	}
	// Keeping one's own email is not a conflict.
	f.accounts.emails = map[string]uuid.UUID{"hoa@example.com": accountID}
	if _, err := f.useCase().UpdateStudentDetails(context.Background(), accountID, detailsInput()); err != nil {
		t.Fatalf("own email: %v", err)
	}

	before := len(f.accounts.updated)
	for name, mutate := range map[string]func(*StudentDetailsInput){
		"missing name":     func(i *StudentDetailsInput) { i.LastName = " " },
		"future birth":     func(i *StudentDetailsInput) { i.DateOfBirth = "2030-01-01" },
		"missing guardian": func(i *StudentDetailsInput) { i.Guardian = GuardianInput{} },
		"bad email":        func(i *StudentDetailsInput) { i.Email = "nope" },
	} {
		input := detailsInput()
		mutate(&input)
		var validationErr *ValidationError
		if _, err := f.useCase().UpdateStudentDetails(context.Background(), accountID, input); !errors.As(err, &validationErr) {
			t.Fatalf("%s: error = %v, want a validation error", name, err)
		}
	}
	if len(f.accounts.updated) != before {
		t.Fatal("an invalid edit updated the account")
	}
}

func TestGetStudentDetails(t *testing.T) {
	f := newFixture()
	accountID := registeredStudent(t, f)
	details, err := f.useCase().GetStudentDetails(context.Background(), accountID)
	if err != nil {
		t.Fatal(err)
	}
	if !details.Complete || details.LastName != "Nguyễn Văn" || details.Guardian == nil ||
		details.DateOfBirth == nil || details.DateOfBirth.Format("2006-01-02") != "2011-05-20" {
		t.Fatalf("details = %+v", details)
	}

	// An older account without stored details or readable records fills them in.
	legacy := uuid.New()
	f.accounts.byID[legacy] = &entity.Account{ID: legacy}
	details, err = f.useCase().GetStudentDetails(context.Background(), legacy)
	if err != nil || details.Complete {
		t.Fatalf("legacy details = %+v, %v; want incomplete", details, err)
	}
}
