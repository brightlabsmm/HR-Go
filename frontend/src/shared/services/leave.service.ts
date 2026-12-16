import { apiClient } from "@/app/api/client"
import { unwrap, unwrapEmpty, unwrapPage } from "@/app/api/http"
import { workspacePath } from "@/app/api/paths"
import { compactParams } from "@/util/compact-params"

export interface LeaveType {
  id: string
  organizationId?: string
  code: string
  name: string
  description?: string | null
  isPaid: boolean
  requiresBalance: boolean
  annualAllowance: number
  status: string
  createdAt?: string
}

export interface LeaveRule {
  id: string
  organizationId: string
  leaveTypeId: string
  leaveTypeCode?: string
  leaveTypeName?: string
  approvalWorkflowId?: string | null
  ruleName?: string | null
  entitlement?: number | null
  accrualType: string
  minNoticeDays: number
  maxConsecutiveDays?: number | null
  allowHalfDay: boolean
  carryOverLimit: number
  createdAt: string
  updatedAt: string
}

export interface LeaveBalanceItem {
  id: string
  organizationId: string
  employeeId: string
  employeeCode?: string
  employeeName?: string
  leaveTypeId: string
  leaveTypeCode: string
  leaveTypeName: string
  requiresBalance: boolean
  balanceYear: number
  allocatedDays: number
  usedDays: number
  pendingDays: number
  remainingDays: number
}

export interface LeaveAdjustmentItem {
  id: string
  organizationId: string
  leaveBalanceId: string
  employeeId: string
  employeeCode?: string
  employeeName?: string
  leaveTypeId: string
  leaveTypeCode?: string
  leaveTypeName?: string
  adjustmentDays: number
  reason: string
  adjustedByAccountId?: string | null
  adjustedByName?: string
  createdAt: string
}

export interface LeaveApprovalItem {
  id: string
  approverAccountId?: string | null
  approverName?: string
  approvalLevel: number
  decision: string
  remarks?: string | null
  decidedAt: string
}

export interface LeaveRequestItem {
  id: string
  organizationId?: string
  employeeId: string
  employeeCode: string
  employeeName: string
  leaveTypeId: string
  leaveTypeCode: string
  leaveTypeName: string
  startDate: string
  endDate: string
  isHalfDay: boolean
  requestedDays: number
  reason: string
  requestStatus: string
  revisionCount: number
  currentStepOrder: number
  source: string
  decisionNotes?: string | null
  approvals?: LeaveApprovalItem[]
  createdAt: string
  updatedAt?: string
}

export async function listLeaveTypesPage(params?: {
  page?: number
  pageSize?: number
  status?: string
  isPaid?: boolean
  q?: string
}) {
  return unwrapPage<LeaveType>(
    apiClient.get(workspacePath("/leave/types"), {
      params: compactParams({ pageSize: 20, ...(params ?? {}) }),
    })
  )
}

export async function listLeaveTypes(params?: {
  page?: number
  pageSize?: number
  status?: string
  q?: string
}) {
  const res = await unwrapPage<LeaveType>(
    apiClient.get(workspacePath("/leave/types"), {
      params: compactParams({ pageSize: 100, ...(params ?? {}) }),
    })
  )
  return res.items
}

export function seedDefaultLeaveTypes() {
  return unwrap<{ createdCount: number }>(
    apiClient.post(workspacePath("/leave/types/seed-defaults"), {})
  )
}

export function createLeaveType(input: {
  code: string
  name: string
  description?: string | null
  annualAllowance: number
  isPaid?: boolean
  requiresBalance?: boolean
  minNoticeDays?: number
  maxConsecutiveDays?: number | null
  allowHalfDay?: boolean
  carryOverLimit?: number
  approvalWorkflowId?: string | null
  ruleName?: string | null
  accrualType?: string
}) {
  return unwrap<LeaveType>(apiClient.post(workspacePath("/leave/types"), input))
}

export function updateLeaveType(
  id: string,
  input: {
    name?: string
    description?: string | null
    isPaid?: boolean
    requiresBalance?: boolean
    annualAllowance?: number
    status?: string
  }
) {
  return unwrap<LeaveType>(
    apiClient.put(workspacePath(`/leave/types/${id}`), input)
  )
}

export function deleteLeaveType(id: string) {
  return unwrapEmpty(apiClient.delete(workspacePath(`/leave/types/${id}`)))
}

export function listLeaveRules(params?: {
  page?: number
  pageSize?: number
  leaveTypeId?: string
  q?: string
}) {
  return unwrapPage<LeaveRule>(
    apiClient.get(workspacePath("/leave/rules"), {
      params: compactParams({ pageSize: 100, ...(params ?? {}) }),
    })
  )
}

export function updateLeaveRule(
  leaveTypeId: string,
  input: {
    approvalWorkflowId?: string | null
    ruleName?: string | null
    entitlement?: number | null
    accrualType?: string
    minNoticeDays?: number
    maxConsecutiveDays?: number | null
    allowHalfDay?: boolean
    carryOverLimit?: number
  }
) {
  return unwrap<LeaveRule>(
    apiClient.put(workspacePath(`/leave/types/${leaveTypeId}/rule`), input)
  )
}

export function listLeaveBalances(params?: {
  page?: number
  pageSize?: number
  employeeId?: string
  leaveTypeId?: string
  year?: number
  q?: string
}) {
  return unwrapPage<LeaveBalanceItem>(
    apiClient.get(workspacePath("/leave/balances"), {
      params: compactParams(params ?? {}),
    })
  )
}

export function allocateLeaveBalances(input: {
  balanceYear: number
  employeeId?: string | null
  leaveTypeId?: string | null
  allocatedDays?: number | null
}) {
  return unwrap<{
    balanceYear: number
    processedEmployees: number
    recordsAffected: number
  }>(apiClient.post(workspacePath("/leave/balances/allocate"), input))
}

export function adjustLeaveBalance(input: {
  employeeId: string
  leaveTypeId: string
  balanceYear: number
  adjustmentDays: number
  reason: string
}) {
  return unwrap<LeaveBalanceItem>(
    apiClient.post(workspacePath("/leave/adjustments"), input)
  )
}

export function listLeaveAdjustments(params?: {
  page?: number
  pageSize?: number
  employeeId?: string
  leaveTypeId?: string
  from?: string
  to?: string
  q?: string
}) {
  return unwrapPage<LeaveAdjustmentItem>(
    apiClient.get(workspacePath("/leave/adjustments"), {
      params: compactParams(params ?? {}),
    })
  )
}

export function listLeaveRequests(params?: {
  page?: number
  pageSize?: number
  status?: string
  employeeId?: string
  leaveTypeId?: string
  source?: string
  from?: string
  to?: string
  q?: string
}) {
  return unwrapPage<LeaveRequestItem>(
    apiClient.get(workspacePath("/leave/requests"), {
      params: compactParams(params ?? {}),
    })
  )
}

export function getLeaveRequest(id: string) {
  return unwrap<LeaveRequestItem>(
    apiClient.get(workspacePath(`/leave/requests/${id}`))
  )
}

export function createLeaveRequest(input: {
  employeeId?: string
  leaveTypeId: string
  startDate: string
  endDate: string
  isHalfDay?: boolean
  reason: string
}) {
  return unwrap<LeaveRequestItem>(
    apiClient.post(workspacePath("/leave/requests"), input)
  )
}

export function createManualLeaveRequest(input: {
  employeeId: string
  leaveTypeId: string
  startDate: string
  endDate: string
  isHalfDay?: boolean
  reason: string
  remarks?: string | null
}) {
  return unwrap<LeaveRequestItem>(
    apiClient.post(workspacePath("/leave/requests/manual"), input)
  )
}

export function editRejectedLeaveRequest(
  id: string,
  input: {
    leaveTypeId?: string
    startDate: string
    endDate: string
    isHalfDay?: boolean
    reason: string
  }
) {
  return unwrap<LeaveRequestItem>(
    apiClient.put(workspacePath(`/leave/requests/${id}`), input)
  )
}

export function reviewLeaveRequest(
  id: string,
  input: { decision: "APPROVED" | "REJECTED"; remarks?: string | null }
) {
  return unwrap<LeaveRequestItem>(
    apiClient.post(workspacePath(`/leave/requests/${id}/review`), input)
  )
}
