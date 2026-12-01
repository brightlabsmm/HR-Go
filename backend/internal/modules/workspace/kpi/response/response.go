package response

import "time"

type KPIRecordResponse struct {
	ID                   string    `json:"id"`
	OrganizationID       string    `json:"organizationId"`
	EmployeeID           string    `json:"employeeId"`
	EmployeeCode         string    `json:"employeeCode,omitempty"`
	EmployeeName         string    `json:"employeeName,omitempty"`
	KPIName              string    `json:"kpiName"`
	Score                float64   `json:"score"`
	EvaluationDate       string    `json:"evaluationDate"`
	EvaluatedByAccountID *string   `json:"evaluatedByAccountId,omitempty"`
	EvaluatedByName      string    `json:"evaluatedByName,omitempty"`
	Notes                *string   `json:"notes,omitempty"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}
