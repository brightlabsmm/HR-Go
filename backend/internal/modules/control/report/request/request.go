package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type CreatePlatformReportDefinitionRequest struct {
	ReportCode string `json:"reportCode" binding:"required,max=80"`
	ReportName string `json:"reportName" binding:"required,max=150"`
	SourceType string `json:"sourceType" binding:"required,max=50"`
}

type UpdatePlatformReportDefinitionRequest struct {
	ReportName *string `json:"reportName"`
	SourceType *string `json:"sourceType"`
	Status     *string `json:"status"`
}

type ReportFormFieldInput struct {
	FieldName    string `json:"fieldName" binding:"required,max=100"`
	FieldLabel   string `json:"fieldLabel" binding:"required,max=150"`
	DataType     string `json:"dataType"`
	DisplayOrder int    `json:"displayOrder"`
}

type CreatePlatformReportFormRequest struct {
	FormName string                 `json:"formName" binding:"required,max=150"`
	Fields   []ReportFormFieldInput `json:"fields"`
}

type UpdatePlatformReportFormRequest struct {
	FormName *string                `json:"formName"`
	Status   *string                `json:"status"`
	Fields   []ReportFormFieldInput `json:"fields"`
}

type OrganizationOverviewFilter struct {
	OrganizationID string `form:"organizationId" json:"organizationId,omitempty"`
	From           string `form:"from" json:"from,omitempty"`
	To             string `form:"to" json:"to,omitempty"`
	Status         string `form:"status" json:"status,omitempty"`
	Country        string `form:"country" json:"country,omitempty"`
	FormID         string `form:"formId" json:"formId,omitempty"`
	Q              string `form:"q" json:"q,omitempty"`
	Format         string `form:"format" json:"format,omitempty"`
}

type ExecutePlatformReportRunRequest struct {
	ReportDefinitionID string                     `json:"reportDefinitionId"`
	ReportCode         string                     `json:"reportCode"`
	Filters            OrganizationOverviewFilter `json:"filters"`
}

type ListPlatformReportDefinitionsQuery struct {
	Page       int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize   int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	SourceType string `form:"sourceType"`
	Status     string `form:"status"`
	Q          string `form:"q"`
	sorting.Query
	filtering.Params
}

type ListPlatformReportRunsQuery struct {
	Page               int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize           int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	ReportDefinitionID string `form:"reportDefinitionId"`
	Status             string `form:"status"`
	From               string `form:"from"`
	To                 string `form:"to"`
	Q                  string `form:"q"`
	sorting.Query
	filtering.Params
}
