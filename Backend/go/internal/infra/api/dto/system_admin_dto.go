package dto

type ProvinceRequest struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	IsActive *bool  `json:"is_active"`
}

type DatabaseNodeRequest struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	ConnectionEnv string `json:"connection_env"`
	Status        string `json:"status"`
	Description   string `json:"description"`
}

type AcademicYearRequest struct {
	Code        string `json:"code"`
	DisplayName string `json:"display_name"`
	StartsOn    string `json:"starts_on"`
	EndsOn      string `json:"ends_on"`
}

type RouteRequest struct {
	ProvinceCode string `json:"province_code"`
	YearCode     string `json:"year_code"`
	NodeCode     string `json:"node_code"`
	IsActive     *bool  `json:"is_active"`
}
