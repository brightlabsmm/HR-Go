package models

import "time"

type KPIRecord struct {
	ID                   string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID       string     `gorm:"column:organization_id"`
	EmployeeID           string     `gorm:"column:employee_id"`
	KPIName              string     `gorm:"column:kpi_name"`
	Score                float64    `gorm:"column:score"`
	EvaluationDate       time.Time  `gorm:"column:evaluation_date;type:date"`
	EvaluatedByAccountID *string    `gorm:"column:evaluated_by_account_id"`
	Notes                *string    `gorm:"column:notes"`
	CreatedAt            time.Time  `gorm:"column:created_at"`
	UpdatedAt            time.Time  `gorm:"column:updated_at"`
	DeletedAt            *time.Time `gorm:"column:deleted_at"`

	EmployeeCode    string `gorm:"->;column:employee_code"`
	EmployeeName    string `gorm:"->;column:employee_name"`
	EvaluatedByName string `gorm:"->;column:evaluated_by_name"`
}

func (KPIRecord) TableName() string { return "kpi_records" }
