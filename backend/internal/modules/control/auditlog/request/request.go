package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type ListPlatformAuditLogsQuery struct {
	Page           int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize       int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	OrganizationID string `form:"organizationId"`
	EntityName     string `form:"entityName"`
	Action         string `form:"action"`
	ActorID        string `form:"actorId"`
	ActorType      string `form:"actorType"`
	From           string `form:"from"`
	To             string `form:"to"`
	Q              string `form:"q"`
	sorting.Query
	filtering.Params
}
