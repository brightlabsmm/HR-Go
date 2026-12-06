package models

import "time"

type ApprovalWorkflow struct {
	ID             string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID string     `gorm:"column:organization_id;type:uuid;not null"`
	WorkflowName   string     `gorm:"column:workflow_name;not null"`
	ModuleType     string     `gorm:"column:module_type;not null"`
	IsActive       bool       `gorm:"column:is_active;not null;default:true"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
	DeletedAt      *time.Time `gorm:"column:deleted_at"`

	Steps []ApprovalWorkflowStep `gorm:"foreignKey:WorkflowID"`
}

func (ApprovalWorkflow) TableName() string {
	return "approval_workflows"
}

type ApprovalWorkflowStep struct {
	ID             string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	WorkflowID     string    `gorm:"column:workflow_id;type:uuid;not null"`
	StepOrder      int       `gorm:"column:step_order;not null"`
	ApproverRoleID string    `gorm:"column:approver_role_id;type:uuid;not null"`
	ApprovalType   string    `gorm:"column:approval_type;not null;default:'ANY'"`
	IsRequired     bool      `gorm:"column:is_required;not null;default:true"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`

	ApproverRoleCode string `gorm:"->;column:approver_role_code"`
	ApproverRoleName string `gorm:"->;column:approver_role_name"`
}

func (ApprovalWorkflowStep) TableName() string {
	return "approval_workflow_steps"
}
