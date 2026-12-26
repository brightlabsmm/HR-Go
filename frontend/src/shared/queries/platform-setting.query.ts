import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import {
  listPlatformSettings,
  upsertPlatformSettings,
} from "@/shared/services/platform-setting.service"
import { useAuthStore } from "@/shared/stores/auth.store"

export const platformSettingKeys = {
  all: ["platform-settings"] as const,
  list: (params?: Record<string, unknown>) =>
    ["platform-settings", "list", params ?? {}] as const,
}

export function usePlatformSettingsQuery(params?: {
  page?: number
  pageSize?: number
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: platformSettingKeys.list(params),
    queryFn: () => listPlatformSettings(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useUpsertPlatformSettingsMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: upsertPlatformSettings,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: platformSettingKeys.all })
    },
  })
}
