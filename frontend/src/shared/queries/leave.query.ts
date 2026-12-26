import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import {
  adjustLeaveBalance,
  allocateLeaveBalances,
  createLeaveRequest,
  createLeaveType,
  createManualLeaveRequest,
  deleteLeaveType,
  editRejectedLeaveRequest,
  getLeaveRequest,
  listLeaveAdjustments,
  listLeaveBalances,
  listLeaveRequests,
  listLeaveRules,
  listLeaveTypes,
  listLeaveTypesPage,
  reviewLeaveRequest,
  seedDefaultLeaveTypes,
  updateLeaveRule,
  updateLeaveType,
} from "@/shared/services/leave.service"
import { useAuthStore } from "@/shared/stores/auth.store"

export const leaveKeys = {
  types: ["leave-types"] as const,
  typesPage: (params?: Record<string, unknown>) =>
    ["leave-types-page", params ?? {}] as const,
  rules: ["leave-rules"] as const,
  balances: (params?: Record<string, unknown>) =>
    ["leave-balances", params ?? {}] as const,
  adjustments: (params?: Record<string, unknown>) =>
    ["leave-adjustments", params ?? {}] as const,
  requests: (params?: Record<string, unknown>) =>
    ["leave-requests", params ?? {}] as const,
  requestDetail: (id: string) => ["leave-request-detail", id] as const,
}

export function useLeaveTypesQuery() {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: leaveKeys.types,
    queryFn: () => listLeaveTypes(),
    enabled: Boolean(accessToken),
  })
}

export function useLeaveTypesPageQuery(params?: {
  page?: number
  pageSize?: number
  status?: string
  isPaid?: boolean
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: leaveKeys.typesPage(params),
    queryFn: () => listLeaveTypesPage(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useLeaveRulesQuery() {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: leaveKeys.rules,
    queryFn: () => listLeaveRules(),
    enabled: Boolean(accessToken),
  })
}

export function useLeaveBalancesQuery(params?: {
  page?: number
  pageSize?: number
  employeeId?: string
  leaveTypeId?: string
  year?: number
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: leaveKeys.balances(params),
    queryFn: () => listLeaveBalances(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useLeaveAdjustmentsQuery(params?: {
  page?: number
  pageSize?: number
  employeeId?: string
  leaveTypeId?: string
  from?: string
  to?: string
  q?: string
}) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: leaveKeys.adjustments(params),
    queryFn: () => listLeaveAdjustments(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useLeaveRequestsQuery(params?: {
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
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: leaveKeys.requests(params),
    queryFn: () => listLeaveRequests(params),
    enabled: Boolean(accessToken),
    placeholderData: keepPreviousData,
  })
}

export function useLeaveRequestDetailQuery(id: string) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: leaveKeys.requestDetail(id),
    queryFn: () => getLeaveRequest(id),
    enabled: Boolean(accessToken && id),
  })
}

export function useCreateLeaveTypeMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createLeaveType,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: leaveKeys.types })
      void qc.invalidateQueries({ queryKey: ["leave-types-page"] })
      void qc.invalidateQueries({ queryKey: leaveKeys.rules })
    },
  })
}

export function useSeedDefaultLeaveTypesMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: seedDefaultLeaveTypes,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: leaveKeys.types })
      void qc.invalidateQueries({ queryKey: ["leave-types-page"] })
      void qc.invalidateQueries({ queryKey: leaveKeys.rules })
    },
  })
}

export function useUpdateLeaveTypeMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string
      input: Parameters<typeof updateLeaveType>[1]
    }) => updateLeaveType(id, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: leaveKeys.types })
      void qc.invalidateQueries({ queryKey: ["leave-types-page"] })
      void qc.invalidateQueries({ queryKey: leaveKeys.rules })
    },
  })
}

export function useDeleteLeaveTypeMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteLeaveType,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: leaveKeys.types })
      void qc.invalidateQueries({ queryKey: ["leave-types-page"] })
      void qc.invalidateQueries({ queryKey: leaveKeys.rules })
    },
  })
}

export function useUpdateLeaveRuleMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      leaveTypeId,
      input,
    }: {
      leaveTypeId: string
      input: Parameters<typeof updateLeaveRule>[1]
    }) => updateLeaveRule(leaveTypeId, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: leaveKeys.rules })
      void qc.invalidateQueries({ queryKey: leaveKeys.types })
      void qc.invalidateQueries({ queryKey: ["leave-types-page"] })
    },
  })
}

export function useAllocateLeaveBalancesMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: allocateLeaveBalances,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["leave-balances"] })
    },
  })
}

export function useAdjustLeaveBalanceMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: adjustLeaveBalance,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["leave-balances"] })
      void qc.invalidateQueries({ queryKey: ["leave-adjustments"] })
    },
  })
}

export function useCreateLeaveRequestMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createLeaveRequest,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["leave-requests"] })
      void qc.invalidateQueries({ queryKey: ["leave-balances"] })
    },
  })
}

export function useCreateManualLeaveRequestMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createManualLeaveRequest,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ["leave-requests"] })
      void qc.invalidateQueries({ queryKey: ["leave-balances"] })
    },
  })
}

export function useEditRejectedLeaveRequestMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string
      input: Parameters<typeof editRejectedLeaveRequest>[1]
    }) => editRejectedLeaveRequest(id, input),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ["leave-requests"] })
      void qc.invalidateQueries({ queryKey: ["leave-balances"] })
      void qc.invalidateQueries({ queryKey: leaveKeys.requestDetail(vars.id) })
    },
  })
}

export function useReviewLeaveRequestMutation() {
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
    }) => reviewLeaveRequest(id, { decision, remarks }),
    onSuccess: (_, vars) => {
      void qc.invalidateQueries({ queryKey: ["leave-requests"] })
      void qc.invalidateQueries({ queryKey: ["leave-balances"] })
      void qc.invalidateQueries({ queryKey: leaveKeys.requestDetail(vars.id) })
    },
  })
}
