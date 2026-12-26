package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type UpsertSettingItem struct {
	Key         string  `json:"key" binding:"required,max=100"`
	Value       string  `json:"value"`
	Description *string `json:"description"`
}

type UpsertSettingsRequest struct {
	Key         string              `json:"key"`
	Value       string              `json:"value"`
	Description *string             `json:"description"`
	Settings    []UpsertSettingItem `json:"settings"`
}

type ListSettingsQuery struct {
	Page     int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize,default=50" binding:"omitempty,min=1,max=100"`
	Q        string `form:"q"`
	sorting.Query
	filtering.Params
}
