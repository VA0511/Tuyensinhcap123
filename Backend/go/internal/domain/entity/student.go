package entity

import (
	"time"

	"github.com/google/uuid"
)

type StudentGuardian struct {
	FullName     string  `json:"full_name"`
	Phone        *string `json:"phone,omitempty"`
	Email        *string `json:"email,omitempty"`
	Relationship string  `json:"relationship"`
	Occupation   *string `json:"occupation,omitempty"`
	Address      *string `json:"address,omitempty"`
}

type StudentProfile struct {
	ID            uuid.UUID        `json:"id"`
	StudentCode   string           `json:"student_code"`
	FirstName     string           `json:"first_name"`
	LastName      string           `json:"last_name"`
	FullName      string           `json:"full_name"`
	DateOfBirth   time.Time        `json:"date_of_birth"`
	Gender        *string          `json:"gender,omitempty"`
	Address       *string          `json:"address,omitempty"`
	Status        string           `json:"status"`
	SchoolName    *string          `json:"school_name,omitempty"`
	SchoolType    *string          `json:"school_type,omitempty"`
	DistrictName  *string          `json:"district_name,omitempty"`
	ClassName     *string          `json:"class_name,omitempty"`
	ClassYearName *string          `json:"class_year_name,omitempty"`
	Guardian      *StudentGuardian `json:"guardian,omitempty"`
}

type StudentApplicationChoice struct {
	ChoiceNumber int16     `json:"choice_number"`
	SchoolID     uuid.UUID `json:"school_id"`
	SchoolCode   string    `json:"school_code"`
	SchoolName   string    `json:"school_name"`
	SchoolType   string    `json:"school_type"`
	DistrictName *string   `json:"district_name,omitempty"`
	ProgramCode  *string   `json:"program_code,omitempty"`
	ProgramName  *string   `json:"program_name,omitempty"`
}

type StudentApplication struct {
	ID                uuid.UUID                  `json:"id"`
	ApplicationNo     string                     `json:"application_no"`
	ExamID            uuid.UUID                  `json:"exam_id"`
	ExamCode          string                     `json:"exam_code"`
	ExamName          string                     `json:"exam_name"`
	AcademicYearCode  string                     `json:"academic_year_code"`
	AcademicYearName  string                     `json:"academic_year_name"`
	Status            string                     `json:"status"`
	CurrentSchoolName *string                    `json:"current_school_name,omitempty"`
	SubmittedAt       *time.Time                 `json:"submitted_at,omitempty"`
	ReviewedAt        *time.Time                 `json:"reviewed_at,omitempty"`
	ReviewNote        *string                    `json:"review_note,omitempty"`
	CreatedAt         time.Time                  `json:"created_at"`
	Choices           []StudentApplicationChoice `json:"choices"`
}

type StudentAdmissionExam struct {
	ID                  uuid.UUID  `json:"id"`
	ExamCode            string     `json:"exam_code"`
	ExamName            string     `json:"exam_name"`
	AcademicYearCode    string     `json:"academic_year_code"`
	AcademicYearName    string     `json:"academic_year_name"`
	ApplicationOpensAt  *time.Time `json:"application_opens_at,omitempty"`
	ApplicationClosesAt *time.Time `json:"application_closes_at,omitempty"`
	ExamDate            *time.Time `json:"exam_date,omitempty"`
}

type StudentAdmissionSchool struct {
	ID           uuid.UUID `json:"id"`
	SchoolCode   string    `json:"school_code"`
	SchoolName   string    `json:"school_name"`
	SchoolType   string    `json:"school_type"`
	DistrictName *string   `json:"district_name,omitempty"`
	ProgramCode  string    `json:"program_code"`
	ProgramName  string    `json:"program_name"`
}

type StudentAdmissionOptions struct {
	Exams   []StudentAdmissionExam   `json:"exams"`
	Schools []StudentAdmissionSchool `json:"schools"`
	// MaxChoices is the number of school choices an application may list.
	MaxChoices int `json:"max_choices"`
	// Contact is the province's admission contact details and notice.
	Contact *AdmissionContact `json:"contact,omitempty"`
}

// AdmissionContact is shown to students applying in a province.
type AdmissionContact struct {
	SupportEmail string `json:"support_email,omitempty"`
	Hotline      string `json:"hotline,omitempty"`
	Notice       string `json:"notice,omitempty"`
}

type StudentAdmissionResult struct {
	ApplicationID        uuid.UUID  `json:"application_id"`
	ApplicationNo        string     `json:"application_no"`
	ExamName             string     `json:"exam_name"`
	ResultCode           string     `json:"result_code"`
	Score                *float64   `json:"score,omitempty"`
	PriorityScore        *float64   `json:"priority_score,omitempty"`
	TotalScore           *float64   `json:"total_score,omitempty"`
	AdmissionMethod      *string    `json:"admission_method,omitempty"`
	PriorityCategory     *string    `json:"priority_category,omitempty"`
	AdmittedSchoolName   *string    `json:"admitted_school_name,omitempty"`
	AdmittedSchoolType   *string    `json:"admitted_school_type,omitempty"`
	AdmittedDistrictName *string    `json:"admitted_district_name,omitempty"`
	AdmittedProgramCode  *string    `json:"admitted_program_code,omitempty"`
	PublishedAt          *time.Time `json:"published_at,omitempty"`
	SubmittedAt          *time.Time `json:"submitted_at,omitempty"`
}
