package student_usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type settingsStub struct{ settings entity.AdmissionSettings }

func (s settingsStub) GetAdmissionSettings(context.Context) (*entity.AdmissionSettings, error) {
	settings := s.settings
	return &settings, nil
}

func choices(count int) []repository.StudentApplicationChoiceInput {
	programCode := "GRADE-10"
	out := make([]repository.StudentApplicationChoiceInput, count)
	for i := range out {
		out[i] = repository.StudentApplicationChoiceInput{SchoolID: uuid.New(), ProgramCode: &programCode}
	}
	return out
}

func TestCreateApplicationFollowsProvinceChoiceLimit(t *testing.T) {
	for _, test := range []struct {
		name    string
		limit   int
		count   int
		wantErr bool
	}{
		{name: "two allowed, two given", limit: 2, count: 2},
		{name: "two allowed, three given", limit: 2, count: 3, wantErr: true},
		{name: "five allowed, five given", limit: 5, count: 5},
		{name: "five allowed, six given", limit: 5, count: 6, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := &recordingStudentRepository{}
			useCase := NewStudentUseCase(repo, WithAdmissionSettings(settingsStub{entity.AdmissionSettings{MaxApplicationChoices: test.limit}}))
			_, err := useCase.CreateApplication(context.Background(), uuid.New(), CreateApplicationInput{ExamID: uuid.New(), Choices: choices(test.count)})
			if test.wantErr != errors.Is(err, ErrInvalidApplication) {
				t.Fatalf("error = %v, want rejected = %v", err, test.wantErr)
			}
			if test.wantErr && repo.calls["create-application"] != 0 {
				t.Fatal("a rejected application reached the repository")
			}
		})
	}
}

func TestAdmissionOptionsCarryProvinceSettings(t *testing.T) {
	repo := &recordingStudentRepository{}
	withSettings := NewStudentUseCase(repo, WithAdmissionSettings(settingsStub{entity.AdmissionSettings{
		MaxApplicationChoices: 4, Hotline: "1900 1234", Notice: "Hạn chót 30/6",
	}}))
	options, err := withSettings.GetAdmissionOptions(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if options.MaxChoices != 4 || options.Contact == nil || options.Contact.Hotline != "1900 1234" || options.Contact.Notice != "Hạn chót 30/6" {
		t.Fatalf("options = %+v, contact = %+v", options, options.Contact)
	}

	defaults, err := NewStudentUseCase(repo).GetAdmissionOptions(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if defaults.MaxChoices != entity.DefaultMaxApplicationChoices || defaults.Contact != nil {
		t.Fatalf("default options = %+v", defaults)
	}
}
