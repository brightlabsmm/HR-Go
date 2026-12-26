import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import {
  createManualOvertimeEntry,
  createOvertimeCategory,
  createOvertimeRequest,
  deleteOvertimeCategory,
  editRejectedOvertimeRequest,
  getOvertimeRequest,
  listOvertimeCategories,
  listOvertimeEntries,
  listOvertimeRequests,
  listOvertimeRules,
  reviewOvertimeRequest,
  updateOvertimeCategory,
  updateOvertimeRule,
} from "@/shared/services/overtime.service"
import { useAuthStore } from "@/shared/stores/auth.store"

export const overtimeKeys = {
  categories: ["overtime-categories"] as const,
  rules: ["overtime-rules"] as const,
  requests: (params?: Record<string, unknown>) =>
    ["overtime-requests", params ?? {}] as const,
  requestDetail: (id: string) => ["overtime-request-detail", id] as const,
  entries: (params?: Record<string, unknown>) =>
    ["overtime-entries", params ?? {}] as const,
}

export function useOvertimeCategoriesQuery() {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: overtimeKeys.categories,
    queryFn: () => listOvertimeCategories(),
    enabled: Boolean(accessToken),
  })
}

export function useOvertimeRulesQuery() {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: overtimeKeys.rules,
    queryFn: () => listOvertimeRules(),
    enabled: Boolean(accessToken),
  })
}

export function useOvertimeRequestsQuery(params?: {
  page?: number
  pageSize?: number
  status?: string
  employeeId?: string
  from?: string
  to?: string
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: overtimeKeys.requests(params),
    queryFn: () => listOvertimeRequests(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useOvertimeRequestDetailQuery(id: string) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: overtimeKeys.requestDetail(id),
    queryFn: () => getOvertimeRequest(id),
    enabled: Boolean(accessToken && id),
  })
}

export function useOvertimeEntriesQuery(params?: {
  page?: number
  pageSize?: number
  employeeId?: string
  from?: string
  to?: string
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: overtimeKeys.entries(params),
    queryFn: () => listOvertimeEntries(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useCreateOvertimeCategoryMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createOvertimeCategory,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: overtimeKeys.categories })
      void qc.invalidateQueries({ queryKey: overtimeKeys.rules })
    },
  })
}

export function useUpdateOvertimeCategoryMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string
      input: Parameters<typeof updateOvertimeCategory>[1]
    }) => updateOvertimeCategory(id, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: overtimeKeys.categories })
      void qc.invalidateQueries({ queryKey: overtimeKeys.rules })
    },
  })
}

export function useDeleteOvertimeCategoryMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteOvertimeCategory,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: overtimeKeys.categories })
      void qc.invalidateQueries({ queryKey: overtimeKeys.rules })
    },
  })
}

export function useUpdateOvertimeRuleMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      categoryId,
      input,
    }: {
      categoryId: string
      input: Parameters<typeof updateOvertimeRule>[1]
    }) => updateOvertimeRule(categoryId, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: overtimeKeys.categories })
      void qc.invalidateQueries({ queryKey: overtimeKeys.rules })
    },
  })
}

export function useCreateOvertimeRequestMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createOvertimeRequest,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["overtime-requests"] })
    },
  })
}

export function useEditRejectedOvertimeRequestMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string
      input: Parameters<typeof editRejectedOvertimeRequest>[1]
    }) => editRejectedOvertimeRequest(id, input),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ["overtime-requests"] })
      void qc.invalidateQueries({
        queryKey: overtimeKeys.requestDetail(vars.id),
      })
    },
  })
}

export function useReviewOvertimeRequestMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      decision,
      remarks,
    }: {
      id: string
      decision: "APPROVED" | "REJECTED"
      remarks?: string | null
    }) => reviewOvertimeRequest(id, { decision, remarks }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ["overtime-requests"] })
      void qc.invalidateQueries({ queryKey: ["overtime-entries"] })
      void qc.invalidateQueries({
        queryKey: overtimeKeys.requestDetail(vars.id),
      })
    },
  })
}

export function useCreateManualOvertimeEntryMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createManualOvertimeEntry,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["overtime-entries"] })
    },
  })
}
