package response

import (
	"encoding/json"
	"time"
)

type PlatformAuditLogResponse struct {
	ID               string          `json:"id"`
	OrganizationID   *string         `json:"organizationId,omitempty"`
	OrganizationName *string         `json:"organizationName,omitempty"`
	ActorID          *string         `json:"actorId,omitempty"`
	ActorName        *string         `json:"actorName,omitempty"`
	ActorCode        *string         `json:"actorCode,omitempty"`
	ActorType        string          `json:"actorType"`
	Action           string          `json:"action"`
	EntityName       string          `json:"entityName"`
	EntityID         *string         `json:"entityId,omitempty"`
	OldValues        json.RawMessage `json:"oldValues,omitempty"`
	NewValues        json.RawMessage `json:"newValues,omitempty"`
	Details          json.RawMessage `json:"details,omitempty"`
	ClientIP         *string         `json:"clientIp,omitempty"`
	UserAgent        *string         `json:"userAgent,omitempty"`
	CreatedAt        time.Time       `json:"createdAt"`
}
