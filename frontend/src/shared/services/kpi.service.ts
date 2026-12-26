import { apiClient } from "@/app/api/client"
import { unwrap, unwrapEmpty, unwrapPage } from "@/app/api/http"
import { workspacePath } from "@/app/api/paths"
import { compactParams } from "@/util/compact-params"

export interface KPIRecord {
  id: string
  organizationId: string
  employeeId: string
  employeeCode?: string
  employeeName?: string
  kpiName: string
  score: number
  evaluationDate: string
  evaluatedByAccountId?: string | null
  evaluatedByName?: string
  notes?: string | null
  createdAt: string
  updatedAt: string
}

export function listKPIs(params?: {
  page?: number
  pageSize?: number
  employeeId?: string
  from?: string
  to?: string
  q?: string
}) {
  return unwrapPage<KPIRecord>(
    apiClient.get(workspacePath("/kpis"), {
      params: compactParams(params ?? {}),
    })
  )
}

export function getKPI(id: string) {
  return unwrap<KPIRecord>(apiClient.get(workspacePath(`/kpis/${id}`)))
}

export function createKPI(input: {
  employeeId: string
  kpiName: string
  score: number
  evaluationDate: string
  notes?: string | null
}) {
  return unwrap<KPIRecord>(apiClient.post(workspacePath("/kpis"), input))
}

export function updateKPI(
  id: string,
  input: {
    kpiName?: string
    score?: number
    evaluationDate?: string
    notes?: string | null
  }
) {
  return unwrap<KPIRecord>(apiClient.put(workspacePath(`/kpis/${id}`), input))
}

export function deleteKPI(id: string) {
  return unwrapEmpty(apiClient.delete(workspacePath(`/kpis/${id}`)))
}
