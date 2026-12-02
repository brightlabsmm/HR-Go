package response

import (
	"encoding/json"
	"time"
)

type OvertimeCategoryResponse struct {
	ID                  string          `json:"id"`
	OrganizationID      string          `json:"organizationId"`
	Code                string          `json:"code"`
	Name                string          `json:"name"`
	Description         *string         `json:"description,omitempty"`
	RateMultiplier      float64         `json:"rateMultiplier"`
	MinMinutes          int             `json:"minMinutes"`
	MaxDailyMinutes     int             `json:"maxDailyMinutes"`
	RequiresPreApproval bool            `json:"requiresPreApproval"`
	ApprovalWorkflowID  *string         `json:"approvalWorkflowId,omitempty"`
	RuleName            *string         `json:"ruleName,omitempty"`
	CalculationType     string          `json:"calculationType,omitempty"`
	RuleConfig          json.RawMessage `json:"ruleConfig,omitempty"`
	Status              string          `json:"status"`
	CreatedAt           time.Time       `json:"createdAt"`
}

type OvertimeRuleResponse struct {
	ID                  string          `json:"id"`
	OrganizationID      string          `json:"organizationId"`
	OvertimeCategoryID  string          `json:"overtimeCategoryId"`
	CategoryCode        string          `json:"categoryCode,omitempty"`
	CategoryName        string          `json:"categoryName,omitempty"`
	ApprovalWorkflowID  *string         `json:"approvalWorkflowId,omitempty"`
	RuleName            *string         `json:"ruleName,omitempty"`
	CalculationType     string          `json:"calculationType"`
	RuleConfig          json.RawMessage `json:"ruleConfig,omitempty"`
	IsActive            bool            `json:"isActive"`
	MinMinutes          int             `json:"minMinutes"`
	MaxDailyMinutes     int             `json:"maxDailyMinutes"`
	RequiresPreApproval bool            `json:"requiresPreApproval"`
	CreatedAt           time.Time       `json:"createdAt"`
	UpdatedAt           time.Time       `json:"updatedAt"`
}

type OvertimeApprovalResponse struct {
	ID                string    `json:"id"`
	ApproverAccountID *string   `json:"approverAccountId,omitempty"`
	ApproverName      string    `json:"approverName,omitempty"`
	ApprovalLevel     int       `json:"approvalLevel"`
	Decision          string    `json:"decision"`
	Remarks           *string   `json:"remarks,omitempty"`
	DecidedAt         time.Time `json:"decidedAt"`
}

type OvertimeRequestResponse struct {
	ID                 string                     `json:"id"`
	OrganizationID     string                     `json:"organizationId"`
	EmployeeID         string                     `json:"employeeId"`
	EmployeeCode       string                     `json:"employeeCode,omitempty"`
	EmployeeName       string                     `json:"employeeName,omitempty"`
	OvertimeCategoryID string                     `json:"overtimeCategoryId"`
	CategoryCode       string                     `json:"categoryCode"`
	CategoryName       string                     `json:"categoryName"`
	Multiplier         float64                    `json:"multiplier"`
	WorkDate           string                     `json:"workDate"`
	StartTime          string                     `json:"startTime"`
	EndTime            string                     `json:"endTime"`
	RequestedMinutes   int                        `json:"requestedMinutes"`
	Reason             string                     `json:"reason"`
	RequestStatus      string                     `json:"requestStatus"`
	RevisionCount      int                        `json:"revisionCount"`
	CurrentStepOrder   int                        `json:"currentStepOrder"`
	DecisionNotes      *string                    `json:"decisionNotes,omitempty"`
	Approvals          []OvertimeApprovalResponse `json:"approvals,omitempty"`
	CreatedAt          time.Time                  `json:"createdAt"`
	UpdatedAt          time.Time                  `json:"updatedAt"`
}

type OvertimeEntryResponse struct {
	ID                 string    `json:"id"`
	OvertimeRequestID  *string   `json:"overtimeRequestId,omitempty"`
	EmployeeID         string    `json:"employeeId"`
	EmployeeCode       string    `json:"employeeCode,omitempty"`
	EmployeeName       string    `json:"employeeName,omitempty"`
	OvertimeCategoryID string    `json:"overtimeCategoryId"`
	CategoryCode       string    `json:"categoryCode,omitempty"`
	CategoryName       string    `json:"categoryName,omitempty"`
	WorkDate           string    `json:"workDate"`
	ApprovedMinutes    int       `json:"approvedMinutes"`
	Hours              float64   `json:"hours"`
	Multiplier         float64   `json:"multiplier"`
	Source             string    `json:"source"`
	Remarks            *string   `json:"remarks,omitempty"`
	CreatedAt          time.Time `json:"createdAt"`
}
