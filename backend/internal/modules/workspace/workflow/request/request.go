package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type WorkflowStepInput struct {
	StepOrder      int    `json:"stepOrder" binding:"required,min=1"`
	ApproverRoleID string `json:"approverRoleId" binding:"required,uuid"`
	ApprovalType   string `json:"approvalType" binding:"omitempty,oneof=ANY ALL SEQUENTIAL"`
	IsRequired     *bool  `json:"isRequired"`
}

type CreateWorkflowRequest struct {
	WorkflowName string              `json:"workflowName" binding:"required,max=150"`
	ModuleType   string              `json:"moduleType" binding:"required,oneof=OVERTIME LEAVE ATTENDANCE_CORRECTION"`
	IsActive     *bool               `json:"isActive"`
	Steps        []WorkflowStepInput `json:"steps" binding:"required,min=1,dive"`
}

type UpdateWorkflowRequest struct {
	WorkflowName *string             `json:"workflowName" binding:"omitempty,max=150"`
	IsActive     *bool               `json:"isActive"`
	Steps        []WorkflowStepInput `json:"steps" binding:"omitempty,min=1,dive"`
}

type ListWorkflowsQuery struct {
	Page       int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize   int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	ModuleType string `form:"moduleType"`
	IsActive   *bool  `form:"isActive"`
	Q          string `form:"q"`
	sorting.Query
	filtering.Params
}
