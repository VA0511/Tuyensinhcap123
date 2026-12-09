package entity

import (
	"time"

	"github.com/google/uuid"
)

// Education stages an entrance exam admits to.
const (
	StagePreschool      = "preschool"
	StagePrimary        = "primary"
	StageLowerSecondary = "lower_secondary"
	StageUpperSecondary = "upper_secondary"
)

// ProvinceAcademicYear is an academic year of a province database.
type ProvinceAcademicYear struct {
	ID        uuid.UUID `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	IsCurrent bool      `json:"is_current"`
}

// ExamDetail is an entrance exam with everything needed to edit it.
type ExamDetail struct {
	ID                   uuid.UUID  `json:"id"`
	Code                 string     `json:"code"`
	Name                 string     `json:"name"`
	AcademicYearID       uuid.UUID  `json:"academic_year_id"`
	AcademicYearCode     string     `json:"academic_year_code"`
	EducationStage       *string    `json:"education_stage,omitempty"`
	ApplicationOpensAt   *time.Time `json:"application_opens_at,omitempty"`
	ApplicationClosesAt  *time.Time `json:"application_closes_at,omitempty"`
	ExamDate             *time.Time `json:"exam_date,omitempty"`
	Status               string     `json:"status"`
	ApplicationCount     int        `json:"application_count"`
	PublishedResultCount int        `json:"published_result_count"`
}

// ExamInput creates or replaces an entrance exam's configuration.
type ExamInput struct {
	Code                string
	Name                string
	AcademicYearID      uuid.UUID
	EducationStage      *string
	ApplicationOpensAt  *time.Time
	ApplicationClosesAt *time.Time
	ExamDate            *time.Time
	Status              string
}

// SchoolDetail is a school with everything needed to edit it.
type SchoolDetail struct {
	ID           uuid.UUID  `json:"id"`
	Code         string     `json:"code"`
	Name         string     `json:"name"`
	Type         string     `json:"type"`
	DistrictID   *uuid.UUID `json:"district_id,omitempty"`
	DistrictName string     `json:"district_name"`
	Address      *string    `json:"address,omitempty"`
	ContactEmail *string    `json:"contact_email,omitempty"`
	Phone        *string    `json:"phone,omitempty"`
	IsActive     bool       `json:"is_active"`
}

// SchoolInput creates or replaces a school record.
type SchoolInput struct {
	Code         string
	Name         string
	Type         string
	DistrictID   *uuid.UUID
	Address      *string
	ContactEmail *string
	Phone        *string
	IsActive     bool
}

// ResultPublication summarizes one publication run for an exam.
type ResultPublication struct {
	ExamID      uuid.UUID `json:"exam_id"`
	Admitted    int       `json:"admitted"`
	Waitlisted  int       `json:"waitlisted"`
	NotAdmitted int       `json:"not_admitted"`
	// Pending counts applications still waiting for review; they are not published.
	Pending     int       `json:"pending"`
	PublishedAt time.Time `json:"published_at"`
}
