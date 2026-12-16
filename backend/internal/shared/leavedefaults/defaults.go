package leavedefaults

import (
	"time"

	"gorm.io/gorm"
)

type StarterLeaveSpec struct {
	Code               string
	Name               string
	Description        string
	IsPaid             bool
	RequiresBalance    bool
	AnnualAllowance    float64
	AccrualType        string
	MinNoticeDays      int
	MaxConsecutiveDays *int
	AllowHalfDay       bool
	CarryOverLimit     float64
}

func intPtr(v int) *int { return &v }

// StarterSpecs returns default leave types and policy rules cloned for newly onboarded organizations.
func StarterSpecs() []StarterLeaveSpec {
	return []StarterLeaveSpec{
		{
			Code:            "ANNUAL",
			Name:            "Annual Leave",
			Description:     "Paid annual vacation leave entitlement",
			IsPaid:          true,
			RequiresBalance: true,
			AnnualAllowance: 10,
			AccrualType:     "ANNUAL_UPFRONT",
			MinNoticeDays:   3,
			AllowHalfDay:    true,
			CarryOverLimit:  5,
		},
		{
			Code:            "SICK",
			Name:            "Sick Leave",
			Description:     "Paid medical and sick leave",
			IsPaid:          true,
			RequiresBalance: true,
			AnnualAllowance: 10,
			AccrualType:     "ANNUAL_UPFRONT",
			MinNoticeDays:   0,
			AllowHalfDay:    true,
			CarryOverLimit:  0,
		},
		{
			Code:               "CASUAL",
			Name:               "Casual Leave",
			Description:        "Short-notice personal or casual leave",
			IsPaid:             true,
			RequiresBalance:    true,
			AnnualAllowance:    6,
			AccrualType:        "ANNUAL_UPFRONT",
			MinNoticeDays:      1,
			MaxConsecutiveDays: intPtr(3),
			AllowHalfDay:       true,
			CarryOverLimit:     0,
		},
		{
			Code:            "UNPAID",
			Name:            "Unpaid Leave",
			Description:     "Unpaid leave without annual quota tracking",
			IsPaid:          false,
			RequiresBalance: false,
			AnnualAllowance: 0,
			AccrualType:     "NONE",
			MinNoticeDays:   1,
			AllowHalfDay:    true,
			CarryOverLimit:  0,
		},
	}
}

// SeedStarterLeaveTypesTx idempotently creates default leave types and rules for an organization.
func SeedStarterLeaveTypesTx(tx *gorm.DB, orgID string) (int, error) {
	now := time.Now().UTC()
	createdCount := 0

	for _, spec := range StarterSpecs() {
		var existingID string
		err := tx.Table("leave_types").
			Select("id").
			Where("organization_id = ? AND UPPER(code) = UPPER(?)", orgID, spec.Code).
			Limit(1).
			Scan(&existingID).Error
		if err != nil {
			return createdCount, err
		}
		if existingID != "" {
			continue
		}

		var insertedID string
		if err := tx.Raw(`
			INSERT INTO leave_types (
				organization_id, code, name, description,
				is_paid, requires_balance, annual_allowance, status, created_at, updated_at
			)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'ACTIVE', ?, ?)
			ON CONFLICT (organization_id, code) DO NOTHING
			RETURNING id
		`, orgID, spec.Code, spec.Name, spec.Description,
			spec.IsPaid, spec.RequiresBalance, spec.AnnualAllowance, now, now,
		).Scan(&insertedID).Error; err != nil {
			return createdCount, err
		}

		if insertedID == "" {
			continue
		}
		createdCount++

		if err := tx.Exec(`
			INSERT INTO leave_rules (
				organization_id, leave_type_id, entitlement, accrual_type,
				rule_config, min_notice_days, max_consecutive_days, allow_half_day,
				carry_over_limit, created_at, updated_at
			)
			VALUES (?, ?, ?, ?, '{}'::jsonb, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (leave_type_id) DO NOTHING
		`, orgID, insertedID, spec.AnnualAllowance, spec.AccrualType,
			spec.MinNoticeDays, spec.MaxConsecutiveDays, spec.AllowHalfDay,
			spec.CarryOverLimit, now, now,
		).Error; err != nil {
			return createdCount, err
		}
	}

	return createdCount, nil
}
