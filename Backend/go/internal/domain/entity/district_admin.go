package entity

import (
	"time"

	"github.com/google/uuid"
)

type DistrictDashboardStats struct {
	DistrictName         string `json:"district_name"`
	TotalSchools         int    `json:"total_schools"`
	ActiveSchools        int    `json:"active_schools"`
	TotalApplications    int    `json:"total_applications"`
	PendingApplications  int    `json:"pending_applications"`
	ApprovedApplications int    `json:"approved_applications"`
	TotalQuota           int    `json:"total_quota"`
	TotalAccounts        int    `json:"total_accounts"`
}

type DistrictSchool struct {
	ID               uuid.UUID `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	Type             string    `json:"type"`
	DistrictName     string    `json:"district_name"`
	Address          string    `json:"address"`
	Email            string    `json:"email"`
	Phone            string    `json:"phone"`
	IsActive         bool      `json:"is_active"`
	ApplicationCount int       `json:"application_count"`
	AllocatedSeats   int       `json:"allocated_seats"`
	UsedSeats        int       `json:"used_seats"`
}

type DistrictExam struct {
	ID               uuid.UUID  `json:"id"`
	Code             string     `json:"code"`
	Name             string     `json:"name"`
	ExamDate         *time.Time `json:"exam_date,omitempty"`
	Status           string     `json:"status"`
	ApplicationCount int        `json:"application_count"`
	AllocatedSeats   int        `json:"allocated_seats"`
	UsedSeats        int        `json:"used_seats"`
}

type DistrictApplication struct {
	ID            uuid.UUID  `json:"id"`
	ApplicationNo string     `json:"application_no"`
	StudentName   string     `json:"student_name"`
	StudentCode   string     `json:"student_code"`
	DateOfBirth   time.Time  `json:"date_of_birth"`
	SchoolName    string     `json:"school_name"`
	Wish          int16      `json:"wish"`
	Status        string     `json:"status"`
	SubmittedAt   *time.Time `json:"submitted_at,omitempty"`
}

type DistrictAccountAssignment struct {
	AccountID uuid.UUID `json:"account_id"`
	RoleCode  string    `json:"role_code"`
	IsActive  bool      `json:"is_active"`
}

type DistrictAccount struct {
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Email       *string   `json:"email,omitempty"`
	RoleCode    string    `json:"role_code"`
	Status      string    `json:"status"`
	IsActive    bool      `json:"is_active"`
}

type DistrictReport struct {
	ID          uuid.UUID  `json:"id"`
	ReportType  string     `json:"report_type"`
	ReportName  string     `json:"report_name"`
	Period      string     `json:"period"`
	RequestedBy string     `json:"requested_by"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}
