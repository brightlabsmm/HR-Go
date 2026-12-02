import { apiClient } from "@/app/api/client"
import { unwrap, unwrapEmpty, unwrapPage } from "@/app/api/http"
import { workspacePath } from "@/app/api/paths"
import { compactParams } from "@/util/compact-params"

export interface OvertimeCategory {
  id: string
  organizationId?: string
  code: string
  name: string
  description?: string | null
  rateMultiplier: number
  minMinutes: number
  maxDailyMinutes: number
  requiresPreApproval?: boolean
  approvalWorkflowId?: string | null
  ruleName?: string | null
  calculationType?: string
  status: string
  createdAt?: string
}

export interface OvertimeRule {
  id: string
  organizationId: string
  overtimeCategoryId: string
  categoryCode?: string
  categoryName?: string
  approvalWorkflowId?: string | null
  ruleName?: string | null
  calculationType: string
  isActive: boolean
  minMinutes: number
  maxDailyMinutes: number
  requiresPreApproval: boolean
  createdAt: string
  updatedAt: string
}

export interface OvertimeApprovalItem {
  id: string
  approverAccountId?: string | null
  approverName?: string
  approvalLevel: number
  decision: string
  remarks?: string | null
  decidedAt: string
}

export interface OvertimeRequestItem {
  id: string
  organizationId?: string
  employeeId: string
  employeeCode: string
  employeeName: string
  overtimeCategoryId: string
  categoryCode: string
  categoryName: string
  multiplier: number
  workDate: string
  startTime: string
  endTime: string
  requestedMinutes: number
  reason: string
  requestStatus: string
  revisionCount: number
  currentStepOrder: number
  decisionNotes?: string | null
  approvals?: OvertimeApprovalItem[]
  createdAt: string
  updatedAt?: string
}

export interface OvertimeEntryItem {
  id: string
  organizationId: string
  overtimeRequestId?: string | null
  employeeId: string
  employeeCode?: string
  employeeName?: string
  overtimeCategoryId: string
  categoryCode?: string
  categoryName?: string
  workDate: string
  approvedMinutes: number
  multiplier: number
  source: string
  remarks?: string | null
  createdAt: string
}

export async function listOvertimeCategories(params?: {
  page?: number
  pageSize?: number
  status?: string
  q?: string
}) {
  const res = await unwrapPage<OvertimeCategory>(
    apiClient.get(workspacePath("/overtime/categories"), {
      params: compactParams({ pageSize: 100, ...(params ?? {}) }),
    })
  )
  return res.items
}

export function createOvertimeCategory(input: {
  code: string
  name: string
  description?: string | null
  rateMultiplier: number
  minMinutes: number
  maxDailyMinutes: number
  requiresPreApproval?: boolean
  approvalWorkflowId?: string | null
  ruleName?: string | null
  calculationType?: string
}) {
  return unwrap<OvertimeCategory>(
    apiClient.post(workspacePath("/overtime/categories"), input)
  )
}

export function updateOvertimeCategory(
  id: string,
  input: {
    name?: string
    description?: string | null
    rateMultiplier?: number
    status?: string
  }
) {
  return unwrap<OvertimeCategory>(
    apiClient.put(workspacePath(`/overtime/categories/${id}`), input)
  )
}

export function deleteOvertimeCategory(id: string) {
  return unwrapEmpty(
    apiClient.delete(workspacePath(`/overtime/categories/${id}`))
  )
}

export function listOvertimeRules(params?: {
  page?: number
  pageSize?: number
  overtimeCategoryId?: string
  q?: string
}) {
  return unwrapPage<OvertimeRule>(
    apiClient.get(workspacePath("/overtime/rules"), {
      params: compactParams({ pageSize: 100, ...(params ?? {}) }),
    })
  )
}

export function updateOvertimeRule(
  categoryId: string,
  input: {
    approvalWorkflowId?: string | null
    ruleName?: string | null
    calculationType?: string
    isActive?: boolean
    minMinutes?: number
    maxDailyMinutes?: number
    requiresPreApproval?: boolean
  }
) {
  return unwrap<OvertimeRule>(
    apiClient.put(workspacePath(`/overtime/categories/${categoryId}/rule`), input)
  )
}

export function listOvertimeRequests(params?: {
  page?: number
  pageSize?: number
  status?: string
  employeeId?: string
  from?: string
  to?: string
  q?: string
}) {
  return unwrapPage<OvertimeRequestItem>(
    apiClient.get(workspacePath("/overtime/requests"), {
      params: compactParams(params ?? {}),
    })
  )
}

export function getOvertimeRequest(id: string) {
  return unwrap<OvertimeRequestItem>(
    apiClient.get(workspacePath(`/overtime/requests/${id}`))
  )
}

export function createOvertimeRequest(input: {
  employeeId?: string
  overtimeCategoryId: string
  workDate: string
  startTime: string
  endTime: string
  reason: string
}) {
  return unwrap<OvertimeRequestItem>(
    apiClient.post(workspacePath("/overtime/requests"), input)
  )
}

export function editRejectedOvertimeRequest(
  id: string,
  input: {
    overtimeCategoryId?: string
    workDate?: string
    startTime?: string
    endTime?: string
    reason?: string
  }
) {
  return unwrap<OvertimeRequestItem>(
    apiClient.put(workspacePath(`/overtime/requests/${id}`), input)
  )
}

export function reviewOvertimeRequest(
  id: string,
  input: { decision: "APPROVED" | "REJECTED"; remarks?: string | null }
) {
  return unwrap<OvertimeRequestItem>(
    apiClient.post(workspacePath(`/overtime/requests/${id}/review`), input)
  )
}

export function listOvertimeEntries(params?: {
  page?: number
  pageSize?: number
  employeeId?: string
  from?: string
  to?: string
  q?: string
}) {
  return unwrapPage<OvertimeEntryItem>(
    apiClient.get(workspacePath("/overtime/entries"), {
      params: compactParams(params ?? {}),
    })
  )
}

export function createManualOvertimeEntry(input: {
  employeeId: string
  overtimeCategoryId: string
  workDate: string
  approvedMinutes: number
  multiplier?: number | null
  remarks?: string | null
}) {
  return unwrap<OvertimeEntryItem>(
    apiClient.post(workspacePath("/overtime/entries"), input)
  )
}
