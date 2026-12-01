package entity

import (
	"time"

	"github.com/google/uuid"
)

type ProvinceAdminStats struct {
	Districts    int `json:"districts"`
	Departments  int `json:"departments"`
	Schools      int `json:"schools"`
	Applications int `json:"applications"`
	Pending      int `json:"pending"`
	TotalQuota   int `json:"total_quota"`
	ActiveExams  int `json:"active_exams"`
}

type DepartmentAdminStats struct {
	Name         string `json:"name"`
	Schools      int    `json:"schools"`
	Applications int    `json:"applications"`
	Pending      int    `json:"pending"`
	TotalQuota   int    `json:"total_quota"`
	UsedQuota    int    `json:"used_quota"`
	Inspections  int    `json:"inspections"`
}

type AdminUnit struct {
	ID           uuid.UUID `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Type         string    `json:"type"`
	SchoolCount  int       `json:"school_count"`
	StudentCount int       `json:"student_count"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}

type AdminSchool struct {
	ID               uuid.UUID `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	Type             string    `json:"type"`
	DistrictName     string    `json:"district_name"`
	ApplicationCount int       `json:"application_count"`
	AllocatedSeats   int       `json:"allocated_seats"`
	UsedSeats        int       `json:"used_seats"`
	IsActive         bool      `json:"is_active"`
}

type AdminExam struct {
	ID               uuid.UUID  `json:"id"`
	Code             string     `json:"code"`
	Name             string     `json:"name"`
	ExamDate         *time.Time `json:"exam_date,omitempty"`
	Status           string     `json:"status"`
	ApplicationCount int        `json:"application_count"`
	AllocatedSeats   int        `json:"allocated_seats"`
	UsedSeats        int        `json:"used_seats"`
}

type AdminApplication struct {
	ID            uuid.UUID  `json:"id"`
	ApplicationNo string     `json:"application_no"`
	StudentName   string     `json:"student_name"`
	StudentCode   string     `json:"student_code"`
	SchoolName    string     `json:"school_name"`
	DistrictName  string     `json:"district_name"`
	ChoiceNumber  int16      `json:"choice_number"`
	Status        string     `json:"status"`
	SubmittedAt   *time.Time `json:"submitted_at,omitempty"`
}

type ProvinceAdminQuota struct {
	ID             uuid.UUID `json:"id"`
	ExamID         uuid.UUID `json:"exam_id"`
	ExamName       string    `json:"exam_name"`
	SchoolID       uuid.UUID `json:"school_id"`
	SchoolCode     string    `json:"school_code"`
	SchoolName     string    `json:"school_name"`
	SchoolType     string    `json:"school_type"`
	ProgramCode    string    `json:"program_code"`
	ProgramName    string    `json:"program_name"`
	AllocatedSeats int       `json:"allocated_seats"`
	UsedSeats      int       `json:"used_seats"`
}

type DepartmentAdminQuota struct {
	ID             uuid.UUID `json:"id"`
	ExamID         uuid.UUID `json:"exam_id"`
	ExamName       string    `json:"exam_name"`
	ProgramCode    string    `json:"program_code"`
	ProgramName    string    `json:"program_name"`
	AllocatedSeats int       `json:"allocated_seats"`
	UsedSeats      int       `json:"used_seats"`
}

type AdminInspection struct {
	ID             uuid.UUID  `json:"id"`
	SchoolName     string     `json:"school_name"`
	ExamName       *string    `json:"exam_name,omitempty"`
	InspectionType string     `json:"inspection_type"`
	Status         string     `json:"status"`
	ScheduledAt    *time.Time `json:"scheduled_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	Findings       *string    `json:"findings,omitempty"`
}

type AdminReport struct {
	ID          uuid.UUID  `json:"id"`
	ReportType  string     `json:"report_type"`
	ReportName  string     `json:"report_name"`
	Period      string     `json:"period"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type AdminAccountAssignment struct {
	AccountID uuid.UUID `json:"account_id"`
	RoleCode  string    `json:"role_code"`
	IsActive  bool      `json:"is_active"`
}
