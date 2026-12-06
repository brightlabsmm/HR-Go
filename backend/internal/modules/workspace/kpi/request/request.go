package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type CreateKPIRequest struct {
	EmployeeID     string  `json:"employeeId" binding:"required"`
	KPIName        string  `json:"kpiName" binding:"required,max=150"`
	Score          float64 `json:"score" binding:"gte=0,lte=1000"`
	EvaluationDate string  `json:"evaluationDate" binding:"required"`
	Notes          *string `json:"notes"`
}

type UpdateKPIRequest struct {
	KPIName        *string  `json:"kpiName"`
	Score          *float64 `json:"score"`
	EvaluationDate *string  `json:"evaluationDate"`
	Notes          *string  `json:"notes"`
}

type ListKPIQuery struct {
	Page       int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize   int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	EmployeeID string `form:"employeeId"`
	From       string `form:"from"`
	To         string `form:"to"`
	Q          string `form:"q"`
	sorting.Query
	filtering.Params
}
