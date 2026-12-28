import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import { usePermissions } from "@/shared/hooks/use-permissions"
import {
  createWorkflow,
  deleteWorkflow,
  getWorkflow,
  listWorkflows,
  updateWorkflow,
} from "@/shared/services/workflow.service"
import { useAuthStore } from "@/shared/stores/auth.store"

export const workflowKeys = {
  all: ["approval-workflows"] as const,
  list: (params?: Record<string, unknown>) =>
    ["approval-workflows", "list", params ?? {}] as const,
  detail: (id: string) => ["approval-workflows", "detail", id] as const,
}

export function useWorkflowsQuery(params?: {
  page?: number
  pageSize?: number
  moduleType?: string
  isActive?: boolean
  q?: string
}) {
  const { can } = usePermissions()
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: workflowKeys.list(params),
    queryFn: () => listWorkflows(params),
    enabled: Boolean(accessToken) && can("org.workflow.read"),
    placeholderData: keepPreviousData,
  })
}

export function useWorkflowQuery(id: string) {
  const accessToken = useAuthStore((s) => s.accessToken)
  return useQuery({
    queryKey: workflowKeys.detail(id),
    queryFn: () => getWorkflow(id),
    enabled: Boolean(accessToken && id),
  })
}

export function useCreateWorkflowMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: createWorkflow,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: workflowKeys.all })
    },
  })
}

export function useUpdateWorkflowMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({
      id,
      input,
    }: {
      id: string
      input: Parameters<typeof updateWorkflow>[1]
    }) => updateWorkflow(id, input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: workflowKeys.all })
    },
  })
}

export function useDeleteWorkflowMutation() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: deleteWorkflow,
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: workflowKeys.all })
    },
  })
}
