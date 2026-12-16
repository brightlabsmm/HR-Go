package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type CreateReportDefinitionRequest struct {
	ReportCode string `json:"reportCode" binding:"required,max=80"`
	ReportName string `json:"reportName" binding:"required,max=150"`
	SourceType string `json:"sourceType" binding:"required,max=50"`
}

type UpdateReportDefinitionRequest struct {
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

type CreateReportFormRequest struct {
	FormName string                 `json:"formName" binding:"required,max=150"`
	Fields   []ReportFormFieldInput `json:"fields"`
}

type UpdateReportFormRequest struct {
	FormName *string                `json:"formName"`
	Status   *string                `json:"status"`
	Fields   []ReportFormFieldInput `json:"fields"`
}

type ReportFilterQuery struct {
	From         string `form:"from" json:"from,omitempty"`
	To           string `form:"to" json:"to,omitempty"`
	BranchID     string `form:"branchId" json:"branchId,omitempty"`
	DepartmentID string `form:"departmentId" json:"departmentId,omitempty"`
	PositionID   string `form:"positionId" json:"positionId,omitempty"`
	EmployeeID   string `form:"employeeId" json:"employeeId,omitempty"`
	LeaveTypeID  string `form:"leaveTypeId" json:"leaveTypeId,omitempty"`
	FormID       string `form:"formId" json:"formId,omitempty"`
	Status       string `form:"status" json:"status,omitempty"`
	Type         string `form:"type" json:"type,omitempty"`
	Q            string `form:"q" json:"q,omitempty"`
	Format       string `form:"format" json:"format,omitempty"`
}

type ExecuteReportRunRequest struct {
	ReportDefinitionID string            `json:"reportDefinitionId"`
	ReportCode         string            `json:"reportCode"`
	Filters            ReportFilterQuery `json:"filters"`
}

type ListReportDefinitionsQuery struct {
	Page       int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize   int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	SourceType string `form:"sourceType"`
	Status     string `form:"status"`
	Q          string `form:"q"`
	sorting.Query
	filtering.Params
}

type ListReportRunsQuery struct {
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

type MobileSummaryQuery struct {
	From string `form:"from"`
	To   string `form:"to"`
	Year int    `form:"year"`
}
