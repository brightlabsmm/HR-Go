import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import {
  createOrgReportDefinition,
  createOrgReportForm,
  createPlatformReportDefinition,
  createPlatformReportForm,
  deleteOrgReportDefinition,
  deleteOrgReportForm,
  deletePlatformReportDefinition,
  deletePlatformReportForm,
  fetchOrgReport,
  fetchPlatformEmployees,
  fetchPlatformOrgOverview,
  getOrgReportDefinition,
  getPlatformReportDefinition,
  listOrgReportDefinitions,
  listOrgReportRuns,
  listPlatformReportDefinitions,
  listPlatformReportRuns,
  type OrgReportFilter,
  type OrgReportSource,
  type PlatformOverviewFilter,
} from "@/shared/services/report.service"
import { useAuthStore } from "@/shared/stores/auth.store"

export const reportKeys = {
  orgReport: (source: OrgReportSource, filters?: OrgReportFilter) =>
    ["org-report", source, filters ?? {}] as const,
  orgDefinitions: (params?: Record<string, unknown>) =>
    ["org-report-definitions", params ?? {}] as const,
  orgDefinitionDetail: (id: string) =>
    ["org-report-definition-detail", id] as const,
  orgRuns: (params?: Record<string, unknown>) =>
    ["org-report-runs", params ?? {}] as const,

  platformOverview: (filters?: PlatformOverviewFilter) =>
    ["platform-org-overview", filters ?? {}] as const,
  platformEmployees: (filters?: PlatformOverviewFilter) =>
    ["platform-employees", filters ?? {}] as const,
  platformDefinitions: (params?: Record<string, unknown>) =>
    ["platform-report-definitions", params ?? {}] as const,
  platformDefinitionDetail: (id: string) =>
    ["platform-report-definition-detail", id] as const,
  platformRuns: (params?: Record<string, unknown>) =>
    ["platform-report-runs", params ?? {}] as const,
}

export function useOrgReportQuery(
  source: OrgReportSource,
  filters?: OrgReportFilter
) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: reportKeys.orgReport(source, filters),
    queryFn: () => fetchOrgReport(source, filters),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useOrgReportDefinitionsQuery(params?: {
  page?: number
  pageSize?: number
  sourceType?: string
  status?: string
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: reportKeys.orgDefinitions(params),
    queryFn: () => listOrgReportDefinitions(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useOrgReportDefinitionDetailQuery(id: string) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: reportKeys.orgDefinitionDetail(id),
    queryFn: () => getOrgReportDefinition(id),
    enabled: Boolean(accessToken && id),
  })
}

export function useCreateOrgReportDefinitionMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createOrgReportDefinition,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["org-report-definitions"] })
    },
  })
}

export function useDeleteOrgReportDefinitionMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteOrgReportDefinition,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["org-report-definitions"] })
    },
  })
}

export function useCreateOrgReportFormMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      definitionId,
      input,
    }: {
      definitionId: string
      input: Parameters<typeof createOrgReportForm>[1]
    }) => createOrgReportForm(definitionId, input),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({
        queryKey: reportKeys.orgDefinitionDetail(vars.definitionId),
      })
    },
  })
}

export function useDeleteOrgReportFormMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteOrgReportForm,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["org-report-definition-detail"] })
    },
  })
}

export function useOrgReportRunsQuery(params?: {
  page?: number
  pageSize?: number
  reportDefinitionId?: string
  status?: string
  from?: string
  to?: string
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: reportKeys.orgRuns(params),
    queryFn: () => listOrgReportRuns(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

// --- Platform Control Hooks ---

export function usePlatformOrgOverviewQuery(filters?: PlatformOverviewFilter) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: reportKeys.platformOverview(filters),
    queryFn: () => fetchPlatformOrgOverview(filters),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function usePlatformEmployeesQuery(filters?: PlatformOverviewFilter) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: reportKeys.platformEmployees(filters),
    queryFn: () => fetchPlatformEmployees(filters),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function usePlatformReportDefinitionsQuery(params?: {
  page?: number
  pageSize?: number
  sourceType?: string
  status?: string
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: reportKeys.platformDefinitions(params),
    queryFn: () => listPlatformReportDefinitions(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function usePlatformReportDefinitionDetailQuery(id: string) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: reportKeys.platformDefinitionDetail(id),
    queryFn: () => getPlatformReportDefinition(id),
    enabled: Boolean(accessToken && id),
  })
}

export function useCreatePlatformReportDefinitionMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createPlatformReportDefinition,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["platform-report-definitions"] })
    },
  })
}

export function useDeletePlatformReportDefinitionMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deletePlatformReportDefinition,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["platform-report-definitions"] })
    },
  })
}

export function useCreatePlatformReportFormMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      definitionId,
      input,
    }: {
      definitionId: string
      input: Parameters<typeof createPlatformReportForm>[1]
    }) => createPlatformReportForm(definitionId, input),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({
        queryKey: reportKeys.platformDefinitionDetail(vars.definitionId),
      })
    },
  })
}

export function useDeletePlatformReportFormMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deletePlatformReportForm,
    onSuccess: () => {
      void qc.invalidateQueries({
        queryKey: ["platform-report-definition-detail"],
      })
    },
  })
}

export function usePlatformReportRunsQuery(params?: {
  page?: number
  pageSize?: number
  reportDefinitionId?: string
  status?: string
  from?: string
  to?: string
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: reportKeys.platformRuns(params),
    queryFn: () => listPlatformReportRuns(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}
