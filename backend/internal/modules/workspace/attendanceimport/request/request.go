package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type ImportAttendanceCSVRequest struct {
	FileReference string `json:"fileReference" binding:"required,max=255"`
	CSVContent    string `json:"csvContent"`
	XLSXBase64    string `json:"xlsxBase64"`
}

type ListImportBatchesQuery struct {
	Page     int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	Q        string `form:"q"`
	Status   string `form:"status"`
	sorting.Query
	filtering.Params
}

type ExportAttendanceQuery struct {
	From     string `form:"from"`
	To       string `form:"to"`
	BranchID string `form:"branchId"`
	Status   string `form:"status"`
	Format   string `form:"format"`
}
