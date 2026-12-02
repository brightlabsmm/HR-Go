import { apiClient } from "@/app/api/client"
import { unwrap, unwrapPage } from "@/app/api/http"
import { controlPath } from "@/app/api/paths"
import { compactParams } from "@/util/compact-params"

export interface PlatformSetting {
  id: string
  key: string
  value: string
  description?: string | null
  createdAt: string
  updatedAt: string
}

export interface UpsertPlatformSettingItem {
  key: string
  value: string
  description?: string | null
}

export function listPlatformSettings(params?: {
  page?: number
  pageSize?: number
  q?: string
}) {
  return unwrapPage<PlatformSetting>(
    apiClient.get(controlPath("/settings"), {
      params: compactParams({ pageSize: 50, ...(params ?? {}) }),
    })
  )
}

export function upsertPlatformSettings(items: UpsertPlatformSettingItem[]) {
  return unwrap<PlatformSetting[]>(
    apiClient.put(controlPath("/settings"), { settings: items })
  )
}
