import { keepPreviousData, useQuery } from "@tanstack/react-query"

import { listPlatformAuditLogs } from "@/shared/services/platform-audit-log.service"
import { useAuthStore } from "@/shared/stores/auth.store"

export const platformAuditLogKeys = {
  list: (params?: Record<string, unknown>) =>
    ["platform-audit-logs", params ?? {}] as const,
}

export function usePlatformAuditLogsQuery(params?: {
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
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: platformAuditLogKeys.list(params),
    queryFn: () => listPlatformAuditLogs(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}
