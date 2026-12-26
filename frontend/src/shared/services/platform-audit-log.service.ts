import { apiClient } from "@/app/api/client"
import { unwrapPage } from "@/app/api/http"
import { controlPath } from "@/app/api/paths"
import { compactParams } from "@/util/compact-params"

export interface PlatformAuditLogItem {
  id: string
  organizationId?: string | null
  organizationName?: string | null
  actorId?: string | null
  actorName?: string | null
  actorCode?: string | null
  actorType: string
  action: string
  entityName: string
  entityId?: string | null
  oldValues?: Record<string, unknown> | null
  newValues?: Record<string, unknown> | null
  details?: Record<string, unknown> | null
  clientIp?: string | null
  userAgent?: string | null
  createdAt: string
}

export function listPlatformAuditLogs(params?: {
  page?: number
  pageSize?: number
  organizationId?: string
  entityName?: string
  action?: string
  actorType?: string
  from?: string
  to?: string
  q?: string
}) {
  return unwrapPage<PlatformAuditLogItem>(
    apiClient.get(controlPath("/audit-logs"), {
      params: compactParams(params ?? {}),
    })
  )
}
