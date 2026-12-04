package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type CreateBranchRequest struct {
	BranchName string  `json:"branchName" binding:"required,max=150"`
	ParentID   *string `json:"parentId"`
	Address    string  `json:"address"`
}

type UpdateBranchRequest struct {
	BranchName *string `json:"branchName" binding:"omitempty,max=150"`
	ParentID   *string `json:"parentId"`
	Address    *string `json:"address"`
}

type ListBranchesQuery struct {
	Q        string `form:"q"`
	Status   string `form:"status"`
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=20"`
	sorting.Query
	filtering.Params
}
