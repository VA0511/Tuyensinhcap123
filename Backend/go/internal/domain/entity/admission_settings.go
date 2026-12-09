package entity

import "time"

// DefaultMaxApplicationChoices is the number of school choices an application
// may list when the province has not configured it.
const DefaultMaxApplicationChoices = 3

// MaxApplicationChoicesLimit bounds the configurable number of choices.
const MaxApplicationChoicesLimit = 5

// AdmissionSettings are a province's admission rules and the contact details
// shown to students, configured by the province administrator.
type AdmissionSettings struct {
	SupportEmail string `json:"support_email"`
	Hotline      string `json:"hotline"`
	// Notice is shown to students on the admission form.
	Notice string `json:"notice"`
	// MaxApplicationChoices is the number of school choices an application may list.
	MaxApplicationChoices int        `json:"max_application_choices"`
	UpdatedAt             *time.Time `json:"updated_at,omitempty"`
}
