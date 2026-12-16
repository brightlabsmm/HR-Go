package workflowcheck

import (
	"context"
	"fmt"

	apperrors "hrgo/backend/internal/shared/errors"

	"gorm.io/gorm"
)

// ForbiddenStepError returns a consistent 403 error when the acting user lacks the step's required role.
func ForbiddenStepError(stepOrder int, roleName string) *apperrors.Error {
	if roleName != "" {
		return apperrors.Forbidden(fmt.Sprintf("Workflow step %d requires approval by role: %s.", stepOrder, roleName))
	}
	return apperrors.Forbidden(fmt.Sprintf("You do not hold the required approver role for workflow step %d.", stepOrder))
}

type stepApproverRow struct {
	ApproverRoleID string `gorm:"column:approver_role_id"`
	RoleName       string `gorm:"column:role_name"`
}

// CheckStepApprover verifies whether actorAccountID holds the configured approver role
// for the given active workflow and stepOrder. If no active step is configured for stepOrder,
// approval falls back to standard module permission checks (allowed = true).
func CheckStepApprover(
	ctx context.Context,
	db *gorm.DB,
	orgID, workflowID, actorAccountID string,
	stepOrder int,
) (bool, string, error) {
	if db == nil || orgID == "" || workflowID == "" || stepOrder <= 0 {
		return true, "", nil
	}

	var step stepApproverRow
	err := db.WithContext(ctx).
		Table("approval_workflow_steps s").
		Select("s.approver_role_id, COALESCE(r.name, r.code, '') AS role_name").
		Joins("JOIN approval_workflows w ON w.id = s.workflow_id").
		Joins("LEFT JOIN org_roles r ON r.id = s.approver_role_id").
		Where("w.id = ? AND w.organization_id = ? AND w.is_active = TRUE AND w.deleted_at IS NULL AND s.step_order = ?",
			workflowID, orgID, stepOrder).
		Take(&step).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return true, "", nil
		}
		return false, "", err
	}

	if actorAccountID == "" {
		return false, step.RoleName, nil
	}

	var count int64
	if err := db.WithContext(ctx).
		Table("org_user_roles").
		Where("account_id = ? AND role_id = ?", actorAccountID, step.ApproverRoleID).
		Count(&count).Error; err != nil {
		return false, "", err
	}
	return count > 0, step.RoleName, nil
}
