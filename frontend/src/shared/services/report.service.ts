import { apiClient } from "@/app/api/client"
import { unwrap, unwrapEmpty, unwrapPage } from "@/app/api/http"
import { controlPath, workspacePath } from "@/app/api/paths"
import { compactParams } from "@/util/compact-params"

export type OrgReportSource =
  | "employees"
  | "attendance"
  | "overtime"
  | "leave"
  | "shifts"
  | "holidays"
  | "branches"
  | "departments"
  | "exits"
  | "kpis"

export interface ReportFormField {
  id: string
  fieldName: string
  fieldLabel: string
  dataType: string
  displayOrder: number
}

export interface ReportForm {
  id: string
  reportDefinitionId: string
  formName: string
  version: number
  status: string
  fields: ReportFormField[]
  createdAt: string
  updatedAt: string
}

export interface ReportDefinition {
  id: string
  organizationId?: string | null
  reportCode: string
  reportName: string
  reportType: string
  sourceType: string
  isSystemDefault: boolean
  status: string
  forms?: ReportForm[]
  createdAt: string
  updatedAt: string
}

export interface ReportColumn {
  key: string
  label: string
}

export interface GeneratedReport {
  runId?: string
  reportCode: string
  reportName: string
  sourceType: string
  period: {
    from?: string
    to?: string
  }
  appliedFilters: Record<string, unknown>
  generatedAt: string
  summary: Record<string, unknown>
  columns: ReportColumn[]
  rows: Record<string, unknown>[]
  totalRows: number
}

export interface ReportRun {
  id: string
  organizationId?: string | null
  reportDefinitionId: string
  reportCode?: string
  reportName?: string
  sourceType?: string
  requestedByType: string
  requestedById: string
  generatedAt: string
  filters?: Record<string, unknown>
  fileReference?: string | null
  status: string
  rowCount: number
  createdAt: string
}

export interface OrgReportFilter {
  from?: string
  to?: string
  branchId?: string
  departmentId?: string
  positionId?: string
  employeeId?: string
  leaveTypeId?: string
  formId?: string
  status?: string
  type?: string
  q?: string
}

export interface PlatformOverviewFilter {
  organizationId?: string
  from?: string
  to?: string
  status?: string
  country?: string
  formId?: string
  q?: string
}

export interface ReportFormFieldInput {
  fieldName: string
  fieldLabel: string
  dataType?: string
  displayOrder?: number
}

function triggerBlobDownload(blob: Blob, fallbackFilename: string, disposition?: string) {
  let filename = fallbackFilename
  if (disposition) {
    const match = /filename="?([^"]+)"?/i.exec(disposition)
    if (match?.[1]) {
      filename = match[1]
    }
  }
  const url = URL.createObjectURL(blob)
  const link = document.createElement("a")
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  URL.revokeObjectURL(url)
}

// --- Organization Workspace Reporting ---

export function fetchOrgReport(source: OrgReportSource, filters?: OrgReportFilter) {
  return unwrap<GeneratedReport>(
    apiClient.get(workspacePath(`/reports/${source}`), {
      params: compactParams((filters ?? {}) as Record<string, unknown>),
    })
  )
}

export type ExportFormat = "csv" | "xlsx"

export async function downloadOrgReport(
  source: OrgReportSource,
  filters?: OrgReportFilter,
  format: ExportFormat = "csv"
) {
  const response = await apiClient.get<Blob>(workspacePath(`/reports/${source}`), {
    params: compactParams({ ...(filters ?? {}), format }),
    responseType: "blob",
  })
  triggerBlobDownload(
    response.data,
    `org_${source}_report.${format}`,
    response.headers["content-disposition"] as string | undefined
  )
}

export function downloadOrgReportCSV(
  source: OrgReportSource,
  filters?: OrgReportFilter
) {
  return downloadOrgReport(source, filters, "csv")
}

export function listOrgReportDefinitions(params?: {
  page?: number
  pageSize?: number
  sourceType?: string
  status?: string
  q?: string
}) {
  return unwrapPage<ReportDefinition>(
    apiClient.get(workspacePath("/reports/definitions"), {
      params: compactParams(params ?? {}),
    })
  )
}

export function getOrgReportDefinition(id: string) {
  return unwrap<ReportDefinition>(
    apiClient.get(workspacePath(`/reports/definitions/${id}`))
  )
}

export function createOrgReportDefinition(input: {
  reportCode: string
  reportName: string
  sourceType: string
}) {
  return unwrap<ReportDefinition>(
    apiClient.post(workspacePath("/reports/definitions"), input)
  )
}

export function updateOrgReportDefinition(
  id: string,
  input: { reportName?: string; sourceType?: string; status?: string }
) {
  return unwrap<ReportDefinition>(
    apiClient.put(workspacePath(`/reports/definitions/${id}`), input)
  )
}

export function deleteOrgReportDefinition(id: string) {
  return unwrapEmpty(
    apiClient.delete(workspacePath(`/reports/definitions/${id}`))
  )
}

export function createOrgReportForm(
  definitionId: string,
  input: { formName: string; fields: ReportFormFieldInput[] }
) {
  return unwrap<ReportForm>(
    apiClient.post(workspacePath(`/reports/definitions/${definitionId}/forms`), input)
  )
}

export function deleteOrgReportForm(formId: string) {
  return unwrapEmpty(apiClient.delete(workspacePath(`/reports/forms/${formId}`)))
}

export function listOrgReportRuns(params?: {
  page?: number
  pageSize?: number
  reportDefinitionId?: string
  status?: string
  from?: string
  to?: string
  q?: string
}) {
  return unwrapPage<ReportRun>(
    apiClient.get(workspacePath("/reports/runs"), {
      params: compactParams(params ?? {}),
    })
  )
}

export async function downloadOrgReportRun(
  runId: string,
  format: ExportFormat = "csv"
) {
  const response = await apiClient.get<Blob>(
    workspacePath(`/reports/runs/${runId}/export`),
    { params: { format }, responseType: "blob" }
  )
  triggerBlobDownload(
    response.data,
    `report_run_${runId}.${format}`,
    response.headers["content-disposition"] as string | undefined
  )
}

export function downloadOrgReportRunCSV(runId: string) {
  return downloadOrgReportRun(runId, "csv")
}

// --- Platform Control Reporting ---

export function fetchPlatformOrgOverview(filters?: PlatformOverviewFilter) {
  return unwrap<GeneratedReport>(
    apiClient.get(controlPath("/reports/organizations/overview"), {
      params: compactParams((filters ?? {}) as Record<string, unknown>),
    })
  )
}

export async function downloadPlatformOrgOverview(
  filters?: PlatformOverviewFilter,
  format: ExportFormat = "csv"
) {
  const response = await apiClient.get<Blob>(
    controlPath("/reports/organizations/overview"),
    {
      params: compactParams({ ...(filters ?? {}), format }),
      responseType: "blob",
    }
  )
  triggerBlobDownload(
    response.data,
    `platform_org_overview.${format}`,
    response.headers["content-disposition"] as string | undefined
  )
}

export function fetchPlatformEmployees(filters?: PlatformOverviewFilter) {
  return unwrap<GeneratedReport>(
    apiClient.get(controlPath("/reports/employees"), {
      params: compactParams((filters ?? {}) as Record<string, unknown>),
    })
  )
}

export async function downloadPlatformEmployees(
  filters?: PlatformOverviewFilter,
  format: ExportFormat = "csv"
) {
  const response = await apiClient.get<Blob>(
    controlPath("/reports/employees"),
    {
      params: compactParams({ ...(filters ?? {}), format }),
      responseType: "blob",
    }
  )
  triggerBlobDownload(
    response.data,
    `platform_employees.${format}`,
    response.headers["content-disposition"] as string | undefined
  )
}

export function downloadPlatformOrgOverviewCSV(
  filters?: PlatformOverviewFilter
) {
  return downloadPlatformOrgOverview(filters, "csv")
}

export function listPlatformReportDefinitions(params?: {
  page?: number
  pageSize?: number
  sourceType?: string
  status?: string
  q?: string
}) {
  return unwrapPage<ReportDefinition>(
    apiClient.get(controlPath("/reports/definitions"), {
      params: compactParams(params ?? {}),
    })
  )
}

export function getPlatformReportDefinition(id: string) {
  return unwrap<ReportDefinition>(
    apiClient.get(controlPath(`/reports/definitions/${id}`))
  )
}

export function createPlatformReportDefinition(input: {
  reportCode: string
  reportName: string
  sourceType: string
}) {
  return unwrap<ReportDefinition>(
    apiClient.post(controlPath("/reports/definitions"), input)
  )
}

export function deletePlatformReportDefinition(id: string) {
  return unwrapEmpty(
    apiClient.delete(controlPath(`/reports/definitions/${id}`))
  )
}

export function createPlatformReportForm(
  definitionId: string,
  input: { formName: string; fields: ReportFormFieldInput[] }
) {
  return unwrap<ReportForm>(
    apiClient.post(controlPath(`/reports/definitions/${definitionId}/forms`), input)
  )
}

export function deletePlatformReportForm(formId: string) {
  return unwrapEmpty(apiClient.delete(controlPath(`/reports/forms/${formId}`)))
}

export function listPlatformReportRuns(params?: {
  page?: number
  pageSize?: number
  reportDefinitionId?: string
  status?: string
  from?: string
  to?: string
  q?: string
}) {
  return unwrapPage<ReportRun>(
    apiClient.get(controlPath("/reports/runs"), {
      params: compactParams(params ?? {}),
    })
  )
}

export async function downloadPlatformReportRun(
  runId: string,
  format: ExportFormat = "csv"
) {
  const response = await apiClient.get<Blob>(
    controlPath(`/reports/runs/${runId}/export`),
    { params: { format }, responseType: "blob" }
  )
  triggerBlobDownload(
    response.data,
    `platform_report_run_${runId}.${format}`,
    response.headers["content-disposition"] as string | undefined
  )
}

export function downloadPlatformReportRunCSV(runId: string) {
  return downloadPlatformReportRun(runId, "csv")
}
