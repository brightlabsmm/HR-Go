package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type ListAuditLogsQuery struct {
	Page       int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize   int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	Q          string `form:"q"`
	EntityName string `form:"entityName"`
	Action     string `form:"action"`
	ActorID    string `form:"actorId"`
	ActorType  string `form:"actorType"`
	From       string `form:"from"`
	To         string `form:"to"`
	sorting.Query
	filtering.Params
}
