package dto

type ExamRequest struct {
	Code                string `json:"code"`
	Name                string `json:"name"`
	AcademicYearID      string `json:"academic_year_id"`
	EducationStage      string `json:"education_stage"`
	ApplicationOpensAt  string `json:"application_opens_at"`
	ApplicationClosesAt string `json:"application_closes_at"`
	ExamDate            string `json:"exam_date"`
	Status              string `json:"status"`
}

type ExamStatusRequest struct {
	Status string `json:"status"`
}

type SchoolRequest struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	DistrictID   string `json:"district_id"`
	Address      string `json:"address"`
	ContactEmail string `json:"contact_email"`
	Phone        string `json:"phone"`
	IsActive     *bool  `json:"is_active"`
}
