package request

import (
	"encoding/json"

	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type CreateOvertimeCategoryRequest struct {
	Code                string          `json:"code" binding:"required,max=30"`
	Name                string          `json:"name" binding:"required,max=100"`
	Description         *string         `json:"description"`
	RateMultiplier      float64         `json:"rateMultiplier" binding:"gte=1,lte=10"`
	MinMinutes          int             `json:"minMinutes" binding:"gte=0"`
	MaxDailyMinutes     int             `json:"maxDailyMinutes" binding:"gte=30,lte=1440"`
	RequiresPreApproval *bool           `json:"requiresPreApproval"`
	ApprovalWorkflowID  *string         `json:"approvalWorkflowId"`
	RuleName            *string         `json:"ruleName"`
	CalculationType     *string         `json:"calculationType"`
	RuleConfig          json.RawMessage `json:"ruleConfig"`
}

type UpdateOvertimeCategoryRequest struct {
	Name           *string  `json:"name" binding:"omitempty,max=100"`
	Description    *string  `json:"description"`
	RateMultiplier *float64 `json:"rateMultiplier" binding:"omitempty,gte=1,lte=10"`
	Status         *string  `json:"status" binding:"omitempty,oneof=ACTIVE INACTIVE"`
}

type UpdateOvertimeRuleRequest struct {
	ApprovalWorkflowID  *string         `json:"approvalWorkflowId"`
	RuleName            *string         `json:"ruleName" binding:"omitempty,max=150"`
	CalculationType     *string         `json:"calculationType" binding:"omitempty,max=50"`
	MinMinutes          *int            `json:"minMinutes" binding:"omitempty,gte=0"`
	MaxDailyMinutes     *int            `json:"maxDailyMinutes" binding:"omitempty,gte=30,lte=1440"`
	RequiresPreApproval *bool           `json:"requiresPreApproval"`
	RuleConfig          json.RawMessage `json:"ruleConfig"`
	IsActive            *bool           `json:"isActive"`
}

type CreateOvertimeRequest struct {
	EmployeeID         string `json:"employeeId"`
	OvertimeCategoryID string `json:"overtimeCategoryId" binding:"required"`
	WorkDate           string `json:"workDate" binding:"required"`
	StartTime          string `json:"startTime" binding:"required"`
	EndTime            string `json:"endTime" binding:"required"`
	Reason             string `json:"reason" binding:"required"`
}

type EditOvertimeRequest struct {
	OvertimeCategoryID *string `json:"overtimeCategoryId"`
	WorkDate           *string `json:"workDate"`
	StartTime          *string `json:"startTime"`
	EndTime            *string `json:"endTime"`
	Reason             *string `json:"reason"`
}

type ReviewOvertimeRequest struct {
	Decision string  `json:"decision" binding:"required"`
	Remarks  *string `json:"remarks"`
}

type CreateManualOvertimeEntryRequest struct {
	EmployeeID         string   `json:"employeeId" binding:"required"`
	OvertimeCategoryID string   `json:"overtimeCategoryId" binding:"required"`
	WorkDate           string   `json:"workDate" binding:"required"`
	ApprovedMinutes    int      `json:"approvedMinutes" binding:"required,gte=1,lte=1440"`
	Multiplier         *float64 `json:"multiplier" binding:"omitempty,gte=1,lte=10"`
	Remarks            *string  `json:"remarks" binding:"omitempty,max=1000"`
}

type ListOvertimeCategoriesQuery struct {
	Page     int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	Q        string `form:"q"`
	Status   string `form:"status"`
	sorting.Query
	filtering.Params
}

type ListOvertimeRulesQuery struct {
	Page               int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize           int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	OvertimeCategoryID string `form:"overtimeCategoryId"`
	IsActive           *bool  `form:"isActive"`
	Q                  string `form:"q"`
	sorting.Query
	filtering.Params
}

type ListOvertimeRequestsQuery struct {
	Page               int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize           int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	Status             string `form:"status"`
	EmployeeID         string `form:"employeeId"`
	OvertimeCategoryID string `form:"overtimeCategoryId"`
	From               string `form:"from"`
	To                 string `form:"to"`
	Q                  string `form:"q"`
	sorting.Query
	filtering.Params
}

type ListOvertimeEntriesQuery struct {
	Page               int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize           int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	EmployeeID         string `form:"employeeId"`
	OvertimeCategoryID string `form:"overtimeCategoryId"`
	Source             string `form:"source"`
	From               string `form:"from"`
	To                 string `form:"to"`
	Q                  string `form:"q"`
	sorting.Query
	filtering.Params
}
