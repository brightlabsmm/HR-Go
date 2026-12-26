import { apiClient } from "@/app/api/client"
import { unwrap, unwrapEmpty, unwrapPage } from "@/app/api/http"
import { workspacePath } from "@/app/api/paths"
import { compactParams } from "@/util/compact-params"

export type WorkflowModuleType = "OVERTIME" | "LEAVE" | "ATTENDANCE_CORRECTION"

export interface WorkflowStep {
  id: string
  stepOrder: number
  approverRoleId: string
  approverRoleCode?: string
  approverRoleName?: string
  approvalType: string
  isRequired: boolean
}

export interface ApprovalWorkflow {
  id: string
  organizationId: string
  workflowName: string
  moduleType: WorkflowModuleType
  isActive: boolean
  steps: WorkflowStep[]
  createdAt: string
  updatedAt: string
}

export interface WorkflowStepInput {
  stepOrder: number
  approverRoleId: string
  approvalType?: "ANY" | "ALL"
  isRequired?: boolean
}

export function listWorkflows(params?: {
  page?: number
  pageSize?: number
  moduleType?: string
  isActive?: boolean
  q?: string
}) {
  return unwrapPage<ApprovalWorkflow>(
    apiClient.get(workspacePath("/approval-workflows"), {
      params: compactParams(params ?? {}),
    })
  )
}

export function getWorkflow(id: string) {
  return unwrap<ApprovalWorkflow>(
    apiClient.get(workspacePath(`/approval-workflows/${id}`))
  )
}

export function createWorkflow(input: {
  workflowName: string
  moduleType: WorkflowModuleType
  isActive?: boolean
  steps: WorkflowStepInput[]
}) {
  return unwrap<ApprovalWorkflow>(
    apiClient.post(workspacePath("/approval-workflows"), input)
  )
}

export function updateWorkflow(
  id: string,
  input: {
    workflowName?: string
    isActive?: boolean
    steps?: WorkflowStepInput[]
  }
) {
  return unwrap<ApprovalWorkflow>(
    apiClient.put(workspacePath(`/approval-workflows/${id}`), input)
  )
}

export function deleteWorkflow(id: string) {
  return unwrapEmpty(
    apiClient.delete(workspacePath(`/approval-workflows/${id}`))
  )
}
