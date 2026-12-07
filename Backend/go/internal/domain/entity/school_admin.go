package entity

import (
	"time"

	"github.com/google/uuid"
)

// SchoolDashboardStats represents dashboard statistics for school admin
type SchoolDashboardStats struct {
	TotalApplications int `json:"total_applications"`
	PendingReview     int `json:"pending_review"`
	Approved          int `json:"approved"`
	Rejected          int `json:"rejected"`
	RemainingQuota    int `json:"remaining_quota"`
	TotalQuota        int `json:"total_quota"`
}

// SchoolApplication represents an application visible to school admin
type SchoolApplication struct {
	ID                uuid.UUID                 `json:"id"`
	ApplicationNo     string                    `json:"application_no"`
	StudentID         uuid.UUID                 `json:"student_id"`
	StudentName       string                    `json:"student_name"`
	StudentCode       string                    `json:"student_code"`
	DateOfBirth       time.Time                 `json:"date_of_birth"`
	CurrentSchoolName *string                   `json:"current_school_name,omitempty"`
	CurrentClassName  *string                   `json:"current_class_name,omitempty"`
	Wish              int16                     `json:"wish"`
	SchoolName        string                    `json:"school_name"`
	ProgramCode       *string                   `json:"program_code,omitempty"`
	ProgramName       *string                   `json:"program_name,omitempty"`
	Status            string                    `json:"status"`
	SubmittedAt       *time.Time                `json:"submitted_at,omitempty"`
	ReviewedAt        *time.Time                `json:"reviewed_at,omitempty"`
	ReviewNote        *string                   `json:"review_note,omitempty"`
	CreatedAt         time.Time                 `json:"created_at"`
	Choices           []SchoolApplicationChoice `json:"choices"`
}

// SchoolApplicationChoice represents an application choice for school admin
type SchoolApplicationChoice struct {
	ChoiceNumber int16     `json:"choice_number"`
	SchoolID     uuid.UUID `json:"school_id"`
	SchoolCode   string    `json:"school_code"`
	SchoolName   string    `json:"school_name"`
	SchoolType   string    `json:"school_type"`
	DistrictName *string   `json:"district_name,omitempty"`
	ProgramCode  *string   `json:"program_code,omitempty"`
	ProgramName  *string   `json:"program_name,omitempty"`
}

// SchoolQuota represents a school quota
type SchoolQuota struct {
	ID             uuid.UUID `json:"id"`
	ExamID         uuid.UUID `json:"exam_id"`
	ExamName       string    `json:"exam_name"`
	ProgramCode    string    `json:"program_code"`
	ProgramName    string    `json:"program_name"`
	AllocatedSeats int       `json:"allocated_seats"`
	UsedSeats      int       `json:"used_seats"`
	RemainingSeats int       `json:"remaining_seats"`
	Status         string    `json:"status"`
}

// SchoolClass represents a class in the school
type SchoolClass struct {
	ID               uuid.UUID `json:"id"`
	ClassCode        string    `json:"class_code"`
	ClassName        string    `json:"class_name"`
	GradeLevel       int16     `json:"grade_level"`
	AcademicYearID   uuid.UUID `json:"academic_year_id"`
	AcademicYearName string    `json:"academic_year_name"`
	StudentCount     int       `json:"student_count"`
}

type SchoolClassStudent struct {
	ID                uuid.UUID `json:"id"`
	StudentCode       string    `json:"student_code"`
	FullName          string    `json:"full_name"`
	CurrentClassName  *string   `json:"current_class_name,omitempty"`
	CurrentSchoolName *string   `json:"current_school_name,omitempty"`
}

// SchoolEntranceExam represents an entrance exam for school admin
type SchoolEntranceExam struct {
	ID                  uuid.UUID  `json:"id"`
	ExamCode            string     `json:"exam_code"`
	ExamName            string     `json:"exam_name"`
	ApplicationOpensAt  *time.Time `json:"application_opens_at,omitempty"`
	ApplicationClosesAt *time.Time `json:"application_closes_at,omitempty"`
	ExamDate            *time.Time `json:"exam_date,omitempty"`
	Status              string     `json:"status"`
	ApplicantCount      int        `json:"applicant_count"`
}

// SchoolAnnouncement represents an announcement for school admin
type SchoolAnnouncement struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	TargetType  string     `json:"target_type"`
	TargetID    *uuid.UUID `json:"target_id,omitempty"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// SchoolReport represents a report for school admin
type SchoolReport struct {
	ID          uuid.UUID  `json:"id"`
	ReportType  string     `json:"report_type"`
	ReportName  string     `json:"report_name"`
	Period      string     `json:"period"`
	RequestedBy string     `json:"requested_by"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// SchoolSettings represents school settings
type SchoolSettings struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Code      string    `json:"code"`
	Address   string    `json:"address"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	UpdatedAt time.Time `json:"updated_at"`
}
