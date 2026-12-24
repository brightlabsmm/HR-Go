package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type CreateContractRequest struct {
	ContractType   string  `json:"contractType" binding:"required,max=50"`
	StartDate      string  `json:"startDate" binding:"required"`
	EndDate        *string `json:"endDate"`
	ContractStatus *string `json:"contractStatus"`
	Notes          *string `json:"notes"`
}

type UpdateContractRequest struct {
	ContractType   *string `json:"contractType"`
	StartDate      *string `json:"startDate"`
	EndDate        *string `json:"endDate"`
	ContractStatus *string `json:"contractStatus"`
	Notes          *string `json:"notes"`
}

type CreateDocumentRequest struct {
	DocumentType  string  `json:"documentType" binding:"required,max=50"`
	DocumentName  string  `json:"documentName" binding:"required,max=255"`
	FileReference string  `json:"fileReference" binding:"required"`
	ExpiryDate    *string `json:"expiryDate"`
}

type RecalculateServiceYearRequest struct {
	CalculationDate *string `json:"calculationDate"`
}

type RecordExitRequest struct {
	ExitType      string  `json:"exitType" binding:"required"`
	EffectiveDate string  `json:"effectiveDate" binding:"required"`
	Reason        *string `json:"reason"`
}

type ReviewExitRequest struct {
	Decision string `json:"decision" binding:"required,oneof=APPROVED REJECTED"`
}

type ListContractsQuery struct {
	Page         int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize     int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	ContractType string `form:"contractType"`
	Status       string `form:"status"`
	Q            string `form:"q"`
	sorting.Query
	filtering.Params
}

type ListDocumentsQuery struct {
	Page         int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize     int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	DocumentType string `form:"documentType"`
	Q            string `form:"q"`
	sorting.Query
	filtering.Params
}

type ListServiceYearsQuery struct {
	Page     int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	From     string `form:"from"`
	To       string `form:"to"`
	sorting.Query
	filtering.Params
}

type ListExitRecordsQuery struct {
	Page           int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize       int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	ExitType       string `form:"exitType"`
	DecisionStatus string `form:"decisionStatus"`
	From           string `form:"from"`
	To             string `form:"to"`
	Q              string `form:"q"`
	sorting.Query
	filtering.Params
}

type ListHistoriesQuery struct {
	Page           int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize       int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	SnapshotReason string `form:"snapshotReason"`
	From           string `form:"from"`
	To             string `form:"to"`
	sorting.Query
	filtering.Params
}
