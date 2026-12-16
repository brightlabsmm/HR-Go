package response

import (
	"encoding/json"
	"time"
)

type LeaveTypeResponse struct {
	ID              string    `json:"id"`
	OrganizationID  string    `json:"organizationId"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Description     *string   `json:"description,omitempty"`
	IsPaid          bool      `json:"isPaid"`
	RequiresBalance bool      `json:"requiresBalance"`
	AnnualAllowance float64   `json:"annualAllowance"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
}

type SeedLeaveTypesResponse struct {
	CreatedCount int `json:"createdCount"`
}

type LeaveRuleResponse struct {
	ID                 string          `json:"id"`
	OrganizationID     string          `json:"organizationId"`
	LeaveTypeID        string          `json:"leaveTypeId"`
	LeaveTypeCode      string          `json:"leaveTypeCode,omitempty"`
	LeaveTypeName      string          `json:"leaveTypeName,omitempty"`
	ApprovalWorkflowID *string         `json:"approvalWorkflowId,omitempty"`
	RuleName           *string         `json:"ruleName,omitempty"`
	Entitlement        *float64        `json:"entitlement,omitempty"`
	AccrualType        string          `json:"accrualType"`
	RuleConfig         json.RawMessage `json:"ruleConfig"`
	MinNoticeDays      int             `json:"minNoticeDays"`
	MaxConsecutiveDays *int            `json:"maxConsecutiveDays,omitempty"`
	AllowHalfDay       bool            `json:"allowHalfDay"`
	CarryOverLimit     float64         `json:"carryOverLimit"`
	CreatedAt          time.Time       `json:"createdAt"`
	UpdatedAt          time.Time       `json:"updatedAt"`
}

type LeaveBalanceResponse struct {
	ID              string  `json:"id"`
	OrganizationID  string  `json:"organizationId"`
	EmployeeID      string  `json:"employeeId"`
	EmployeeCode    string  `json:"employeeCode,omitempty"`
	EmployeeName    string  `json:"employeeName,omitempty"`
	LeaveTypeID     string  `json:"leaveTypeId"`
	LeaveTypeCode   string  `json:"leaveTypeCode"`
	LeaveTypeName   string  `json:"leaveTypeName"`
	RequiresBalance bool    `json:"requiresBalance"`
	BalanceYear     int     `json:"balanceYear"`
	AllocatedDays   float64 `json:"allocatedDays"`
	UsedDays        float64 `json:"usedDays"`
	PendingDays     float64 `json:"pendingDays"`
	RemainingDays   float64 `json:"remainingDays"`
}

type AllocateBalancesResponse struct {
	BalanceYear        int `json:"balanceYear"`
	ProcessedEmployees int `json:"processedEmployees"`
	RecordsAffected    int `json:"recordsAffected"`
}

type LeaveAdjustmentResponse struct {
	ID                  string    `json:"id"`
	OrganizationID      string    `json:"organizationId"`
	LeaveBalanceID      string    `json:"leaveBalanceId"`
	EmployeeID          string    `json:"employeeId"`
	EmployeeCode        string    `json:"employeeCode,omitempty"`
	EmployeeName        string    `json:"employeeName,omitempty"`
	LeaveTypeID         string    `json:"leaveTypeId"`
	LeaveTypeCode       string    `json:"leaveTypeCode,omitempty"`
	LeaveTypeName       string    `json:"leaveTypeName,omitempty"`
	AdjustmentDays      float64   `json:"adjustmentDays"`
	Reason              string    `json:"reason"`
	AdjustedByAccountID *string   `json:"adjustedByAccountId,omitempty"`
	AdjustedByName      string    `json:"adjustedByName,omitempty"`
	CreatedAt           time.Time `json:"createdAt"`
}

type LeaveApprovalResponse struct {
	ID                string    `json:"id"`
	ApproverAccountID *string   `json:"approverAccountId,omitempty"`
	ApproverName      string    `json:"approverName,omitempty"`
	ApprovalLevel     int       `json:"approvalLevel"`
	Decision          string    `json:"decision"`
	Remarks           *string   `json:"remarks,omitempty"`
	DecidedAt         time.Time `json:"decidedAt"`
}

type LeaveRequestResponse struct {
	ID               string                  `json:"id"`
	OrganizationID   string                  `json:"organizationId"`
	EmployeeID       string                  `json:"employeeId"`
	EmployeeCode     string                  `json:"employeeCode,omitempty"`
	EmployeeName     string                  `json:"employeeName,omitempty"`
	LeaveTypeID      string                  `json:"leaveTypeId"`
	LeaveTypeCode    string                  `json:"leaveTypeCode"`
	LeaveTypeName    string                  `json:"leaveTypeName"`
	StartDate        string                  `json:"startDate"`
	EndDate          string                  `json:"endDate"`
	IsHalfDay        bool                    `json:"isHalfDay"`
	RequestedDays    float64                 `json:"requestedDays"`
	Reason           string                  `json:"reason"`
	RequestStatus    string                  `json:"requestStatus"`
	RevisionCount    int                     `json:"revisionCount"`
	CurrentStepOrder int                     `json:"currentStepOrder"`
	Source           string                  `json:"source"`
	DecisionNotes    *string                 `json:"decisionNotes,omitempty"`
	Approvals        []LeaveApprovalResponse `json:"approvals,omitempty"`
	CreatedAt        time.Time               `json:"createdAt"`
	UpdatedAt        time.Time               `json:"updatedAt"`
}
