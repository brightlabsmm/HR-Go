import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import {
  createKPI,
  deleteKPI,
  getKPI,
  listKPIs,
  updateKPI,
} from "@/shared/services/kpi.service"
import { useAuthStore } from "@/shared/stores/auth.store"

export const kpiKeys = {
  all: ["kpis"] as const,
  list: (params?: Record<string, unknown>) => ["kpis", "list", params ?? {}] as const,
  detail: (id: string) => ["kpis", "detail", id] as const,
}

export function useKPIsQuery(params?: {
  page?: number
  pageSize?: number
  employeeId?: string
  from?: string
  to?: string
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: kpiKeys.list(params),
    queryFn: () => listKPIs(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useKPIQuery(id: string) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: kpiKeys.detail(id),
    queryFn: () => getKPI(id),
    enabled: Boolean(accessToken && id),
  })
}

export function useCreateKPIMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createKPI,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: kpiKeys.all })
    },
  })
}

export function useUpdateKPIMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string
      input: Parameters<typeof updateKPI>[1]
    }) => updateKPI(id, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: kpiKeys.all })
    },
  })
}

export function useDeleteKPIMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteKPI,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: kpiKeys.all })
    },
  })
}
