package response

import "time"

type WorkflowStepResponse struct {
	ID               string `json:"id"`
	StepOrder        int    `json:"stepOrder"`
	ApproverRoleID   string `json:"approverRoleId"`
	ApproverRoleCode string `json:"approverRoleCode,omitempty"`
	ApproverRoleName string `json:"approverRoleName,omitempty"`
	ApprovalType     string `json:"approvalType"`
	IsRequired       bool   `json:"isRequired"`
}

type WorkflowResponse struct {
	ID             string                 `json:"id"`
	OrganizationID string                 `json:"organizationId"`
	WorkflowName   string                 `json:"workflowName"`
	ModuleType     string                 `json:"moduleType"`
	IsActive       bool                   `json:"isActive"`
	Steps          []WorkflowStepResponse `json:"steps"`
	CreatedAt      time.Time              `json:"createdAt"`
	UpdatedAt      time.Time              `json:"updatedAt"`
}
