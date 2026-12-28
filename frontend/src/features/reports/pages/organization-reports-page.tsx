import { useMemo, useState } from "react"
import {
  DownloadIcon,
  FileSpreadsheetIcon,
  LayersIcon,
  PlusIcon,
  Trash2Icon,
} from "lucide-react"
import { useTranslation } from "react-i18next"
import { useSearchParams } from "react-router"

import { notifyApiError } from "@/app/api/feedback"
import { ConfirmDialog } from "@/components/common/confirm-dialog"
import {
  createDataTableColumns,
  DataTable,
} from "@/components/common/data-table"
import { FilterBar } from "@/components/common/filter-bar"
import { FilterSelect } from "@/components/common/filter-select"
import { ListCard } from "@/components/common/list-card"
import { MotionStack } from "@/components/common/motion-stack"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { PageHeader } from "@/components/common/page-header"
import { Pagination } from "@/components/common/pagination"
import { SearchBox } from "@/components/common/search-box"
import { StatusBadge } from "@/components/common/status-badge"
import { TableSkeleton } from "@/components/common/table-skeleton"
import { ToneBadge } from "@/components/common/tone-badge"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import {
  ReportDataGrid,
  ReportSummaryCards,
} from "@/features/reports/components/report-data-grid"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useBranchesQuery } from "@/shared/queries/branch.query"
import { useDepartmentsQuery } from "@/shared/queries/department.query"
import {
  useCreateOrgReportDefinitionMutation,
  useCreateOrgReportFormMutation,
  useDeleteOrgReportDefinitionMutation,
  useDeleteOrgReportFormMutation,
  useOrgReportDefinitionDetailQuery,
  useOrgReportDefinitionsQuery,
  useOrgReportQuery,
  useOrgReportRunsQuery,
} from "@/shared/queries/report.query"
import {
  downloadOrgReport,
  downloadOrgReportRun,
  type ExportFormat,
  type OrgReportSource,
  type ReportDefinition,
  type ReportFormFieldInput,
  type ReportRun,
} from "@/shared/services/report.service"
import { toast } from "@/shared/stores/toast.store"
import { formatDate } from "@/util/format-date"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

type TabKey = "core" | "definitions" | "runs"

const CORE_REPORTS: { key: OrgReportSource; sourceType: string }[] = [
  { key: "employees", sourceType: "EMPLOYEES" },
  { key: "branches", sourceType: "BRANCHES" },
  { key: "departments", sourceType: "DEPARTMENTS" },
  { key: "attendance", sourceType: "ATTENDANCE" },
  { key: "overtime", sourceType: "OVERTIME" },
  { key: "leave", sourceType: "LEAVE" },
  { key: "shifts", sourceType: "SHIFTS" },
  { key: "holidays", sourceType: "HOLIDAYS" },
  { key: "exits", sourceType: "EXITS" },
  { key: "kpis", sourceType: "KPIS" },
]

const defCol = createDataTableColumns<ReportDefinition>()
const runCol = createDataTableColumns<ReportRun>()

interface DeleteTarget {
  id: string
  name: string
}

export function OrganizationReportsPage() {
  const { t, i18n } = useTranslation("reports")
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canManage = can("org.report.manage")
  const canExport = can("org.report.export")

  const rawTab = searchParams.get("tab")
  const activeTab: TabKey =
    rawTab === "definitions" || rawTab === "runs" ? rawTab : "core"

  const rawSource = searchParams.get("source") as OrgReportSource | null
  const activeSource: OrgReportSource = CORE_REPORTS.some(
    (r) => r.key === rawSource
  )
    ? (rawSource as OrgReportSource)
    : "employees"

  const from = searchParams.get("from") ?? ""
  const to = searchParams.get("to") ?? ""
  const branchId = searchParams.get("branchId") ?? undefined
  const departmentId = searchParams.get("departmentId") ?? undefined
  const status = searchParams.get("status") ?? undefined
  const formId = searchParams.get("formId") ?? undefined
  const q = searchParams.get("q") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const branchesQuery = useBranchesQuery({ page: 1, limit: 100 })
  const departmentsQuery = useDepartmentsQuery({ page: 1, limit: 100 })

  const filters = useMemo(
    () => ({
      from: from || undefined,
      to: to || undefined,
      branchId,
      departmentId,
      status,
      formId,
      q: q || undefined,
    }),
    [from, to, branchId, departmentId, status, formId, q]
  )

  const reportQuery = useOrgReportQuery(activeSource, filters)
  const defsQuery = useOrgReportDefinitionsQuery({
    page,
    pageSize,
    q: q || undefined,
  })
  const activeSourceType =
    CORE_REPORTS.find((r) => r.key === activeSource)?.sourceType ?? "EMPLOYEES"
  const sourceDefsQuery = useOrgReportDefinitionsQuery({
    page: 1,
    pageSize: 100,
    sourceType: activeSourceType,
  })
  const sourceDefs = sourceDefsQuery.data?.items ?? []
  // Custom forms belong to the organization's own definitions.
  const matchedDef =
    sourceDefs.find((d) => !d.isSystemDefault) ?? sourceDefs[0]
  const matchedDefDetailQuery = useOrgReportDefinitionDetailQuery(
    matchedDef?.id ?? ""
  )
  const availableFormItems = [
    { value: "all", label: t("filters.default_columns") },
    ...((matchedDefDetailQuery.data?.forms ?? [])
      .filter((f) => f.status === "ACTIVE")
      .map((f) => ({ value: f.id, label: `${f.formName} (v${f.version})` }))),
  ]
  const runsQuery = useOrgReportRunsQuery({
    page,
    pageSize,
    q: q || undefined,
  })

  const createDefMut = useCreateOrgReportDefinitionMutation()
  const deleteDefMut = useDeleteOrgReportDefinitionMutation()
  const createFormMut = useCreateOrgReportFormMutation()
  const deleteFormMut = useDeleteOrgReportFormMutation()

  const [exporting, setExporting] = useState(false)

  // New definition dialog
  const [showDefDialog, setShowDefDialog] = useState(false)
  const [defCode, setDefCode] = useState("")
  const [defName, setDefName] = useState("")
  const [defSource, setDefSource] = useState("EMPLOYEES")

  // Forms manager dialog
  const [formsDefId, setFormsDefId] = useState("")
  const [deleteDefTarget, setDeleteDefTarget] = useState<DeleteTarget | null>(
    null
  )
  const [deleteFormTarget, setDeleteFormTarget] = useState<DeleteTarget | null>(
    null
  )
  const formsDetailQuery = useOrgReportDefinitionDetailQuery(formsDefId)
  const canManageForms =
    canManage && formsDetailQuery.data?.isSystemDefault === false
  const [formName, setFormName] = useState("")
  const [fields, setFields] = useState<ReportFormFieldInput[]>([
    { fieldName: "employeeCode", fieldLabel: "Employee Code", dataType: "STRING" },
  ])

  const branchItems = useMemo(
    () => [
      { value: "all", label: t("filters.all_branches") },
      ...(branchesQuery.data?.items ?? []).map((b) => ({
        value: b.id,
        label: b.branchName,
      })),
    ],
    [branchesQuery.data, t]
  )
  const departmentItems = useMemo(
    () => [
      { value: "all", label: t("filters.all_departments") },
      ...(departmentsQuery.data?.items ?? []).map((d) => ({
        value: d.id,
        label: d.departmentName,
      })),
    ],
    [departmentsQuery.data, t]
  )

  function switchTab(nextTab: TabKey) {
    const next = new URLSearchParams()
    if (nextTab !== "core") next.set("tab", nextTab)
    setSearchParams(next)
  }

  function updateParam(key: string, val: string | null) {
    const next = new URLSearchParams(searchParams)
    if (!val || val === "all") {
      next.delete(key)
    } else {
      next.set(key, val)
    }
    next.delete(PAGE_PARAM)
    setSearchParams(next)
  }

  async function handleExportReport(format: ExportFormat) {
    setExporting(true)
    try {
      await downloadOrgReport(activeSource, filters, format)
      toast.success(t("toast.exported", { format: format.toUpperCase() }))
    } catch (err) {
      notifyApiError(err)
    } finally {
      setExporting(false)
    }
  }

  const defColumns = defCol.columns([
    defCol.accessor("reportCode", {
      header: t("columns.code"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-mono text-xs font-medium">{getValue()}</span>
      ),
    }),
    defCol.accessor("reportName", {
      header: t("columns.report_name"),
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex items-center gap-2">
          <span className="font-medium text-foreground">
            {row.original.reportName}
          </span>
          {row.original.isSystemDefault && (
            <ToneBadge tone="info">{t("columns.system_default")}</ToneBadge>
          )}
        </div>
      ),
    }),
    defCol.accessor("sourceType", {
      header: t("columns.data_source"),
      enableSorting: false,
      cell: ({ getValue }) => <Badge variant="outline">{getValue()}</Badge>,
    }),
    defCol.accessor("status", {
      header: t("columns.status"),
      enableSorting: false,
      cell: ({ getValue }) => <StatusBadge status={getValue()} />,
    }),
    defCol.display({
      id: "actions",
      header: t("columns.actions"),
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) => (
        <div className="flex items-center justify-end gap-1">
          <Button
            size="sm"
            variant="outline"
            onClick={() => setFormsDefId(row.original.id)}
          >
            <LayersIcon className="size-3.5" />
            {t("actions.forms")}
          </Button>
          {canManage && !row.original.isSystemDefault && (
            <Button
              size="icon-sm"
              variant="outline"
              disabled={deleteDefMut.isPending}
              onClick={() => setDeleteDefTarget({ id: row.original.id, name: row.original.reportName })}
            >
              <Trash2Icon className="size-4 text-destructive" />
            </Button>
          )}
        </div>
      ),
    }),
  ])

  const runColumns = runCol.columns([
    runCol.accessor("reportName", {
      header: t("columns.report"),
      enableSorting: false,
      cell: ({ row }) => (
        <div>
          <div className="font-medium text-foreground">
            {row.original.reportName || row.original.reportCode}
          </div>
          <div className="font-mono text-xs text-muted-foreground">
            {row.original.reportCode}
          </div>
        </div>
      ),
    }),
    runCol.accessor("sourceType", {
      header: t("columns.source"),
      enableSorting: false,
      cell: ({ getValue }) => <Badge variant="outline">{getValue() || "—"}</Badge>,
    }),
    runCol.accessor("rowCount", {
      header: t("columns.rows"),
      enableSorting: false,
    }),
    runCol.accessor("status", {
      header: t("columns.status"),
      enableSorting: false,
      cell: ({ getValue }) => <StatusBadge status={getValue()} />,
    }),
    runCol.accessor("generatedAt", {
      header: t("columns.generated_at"),
      enableSorting: false,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    runCol.display({
      id: "actions",
      header: t("columns.export"),
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) =>
        canExport ? (
          <div className="flex items-center justify-end gap-1">
            <Button
              size="sm"
              variant="outline"
              onClick={() =>
                void downloadOrgReportRun(row.original.id, "csv").catch(notifyApiError)
              }
            >
              <DownloadIcon className="size-3.5" />
              {t("actions.csv")}
            </Button>
            <Button
              size="sm"
              variant="outline"
              onClick={() =>
                void downloadOrgReportRun(row.original.id, "xlsx").catch(notifyApiError)
              }
            >
              <FileSpreadsheetIcon className="size-3.5" />
              {t("actions.excel")}
            </Button>
          </div>
        ) : (
          "—"
        ),
    }),
  ])

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-6">
      <PageHeader
        title={t("org.title")}
        description={t("org.description")}
        actions={
          <div className="flex items-center gap-2">
            {activeTab === "core" && canExport && (
              <>
                <Button
                  type="button"
                  variant="outline"
                  loading={exporting}
                  onClick={() => void handleExportReport("csv")}
                >
                  <DownloadIcon className="size-4" />
                  {t("actions.export_csv")}
                </Button>
                <Button
                  type="button"
                  loading={exporting}
                  onClick={() => void handleExportReport("xlsx")}
                >
                  <FileSpreadsheetIcon className="size-4" />
                  {t("actions.export_excel")}
                </Button>
              </>
            )}
            {activeTab === "definitions" && canManage && (
              <Button type="button" onClick={() => setShowDefDialog(true)}>
                <PlusIcon className="size-4" />
                {t("actions.new_definition")}
              </Button>
            )}
          </div>
        }
      />

      {/* Tabs */}
      <div className="flex gap-1 border-b">
        {(
          [
            { key: "core", label: t("org.tabs.core") },
            { key: "definitions", label: t("org.tabs.definitions") },
            { key: "runs", label: t("org.tabs.runs") },
          ] as const
        ).map((tab) => (
          <button
            key={tab.key}
            type="button"
            onClick={() => switchTab(tab.key)}
            className={`relative px-4 pt-1 pb-3 text-sm font-medium transition-colors ${
              activeTab === tab.key
                ? "border-b-2 border-primary text-primary"
                : "text-muted-foreground hover:text-foreground"
            }`}
          >
            {tab.label}
          </button>
        ))}
      </div>

      {activeTab === "core" && (
        <div className="flex flex-col gap-5">
          {/* Report Type Pills */}
          <div className="flex flex-wrap gap-2">
            {CORE_REPORTS.map((rep) => (
              <Button
                key={rep.key}
                type="button"
                size="sm"
                variant={activeSource === rep.key ? "default" : "outline"}
                onClick={() => {
                  const next = new URLSearchParams()
                  next.set("source", rep.key)
                  setSearchParams(next)
                }}
              >
                <FileSpreadsheetIcon className="size-3.5" />
                {t(`sources.${rep.key}`)}
              </Button>
            ))}
          </div>

          {reportQuery.data && (
            <ReportSummaryCards summary={reportQuery.data.summary} />
          )}

          <ListCard
            toolbar={
              <FilterBar
                hasFilters={Boolean(
                  from || to || branchId || departmentId || status || formId || q
                )}
                onReset={() =>
                  setSearchParams(new URLSearchParams({ source: activeSource }))
                }
              >
                <SearchBox
                  value={q}
                  onValueChange={(val) => updateParam("q", val)}
                  placeholder={t("filters.search_rows")}
                  className="w-56"
                />
                <FilterSelect
                  items={branchItems}
                  value={branchId ?? "all"}
                  label={t("filters.all_branches")}
                  onValueChange={(val) => updateParam("branchId", val)}
                  className="w-44"
                />
                {activeSource !== "holidays" && (
                  <FilterSelect
                    items={departmentItems}
                    value={departmentId ?? "all"}
                    label={t("filters.all_departments")}
                    onValueChange={(val) => updateParam("departmentId", val)}
                    className="w-44"
                  />
                )}
                <Input
                  type="date"
                  value={from}
                  onChange={(e) => updateParam("from", e.target.value)}
                  className="w-36"
                  aria-label="From date"
                />
                <Input
                  type="date"
                  value={to}
                  onChange={(e) => updateParam("to", e.target.value)}
                  className="w-36"
                  aria-label="To date"
                />
                {availableFormItems.length > 1 && (
                  <FilterSelect
                    items={availableFormItems}
                    value={formId ?? "all"}
                    label={t("filters.default_columns")}
                    onValueChange={(val) => updateParam("formId", val)}
                    className="w-48"
                  />
                )}
              </FilterBar>
            }
            footer={
              reportQuery.data ? (
                <div className="flex items-center justify-between px-4 py-3 text-xs text-muted-foreground">
                  <span>
                    {t("footer.records_showing", {
                      count: reportQuery.data.totalRows,
                      name: reportQuery.data.reportName,
                    })}
                  </span>
                  <span>
                    {t("footer.generated", {
                      date: formatDate(reportQuery.data.generatedAt, i18n.language),
                    })}
                  </span>
                </div>
              ) : null
            }
          >
            {reportQuery.isPending ? (
              <TableSkeleton columns={7} />
            ) : reportQuery.data ? (
              <ReportDataGrid report={reportQuery.data} />
            ) : null}
          </ListCard>
        </div>
      )}

      {activeTab === "definitions" && (
        <ListCard
          toolbar={
            <FilterBar
              hasFilters={Boolean(q)}
              onReset={() =>
                setSearchParams(new URLSearchParams({ tab: "definitions" }))
              }
            >
              <SearchBox
                value={q}
                onValueChange={(val) => updateParam("q", val)}
                placeholder={t("filters.search_defs")}
                className="w-64"
              />
            </FilterBar>
          }
          footer={
            <Pagination
              meta={defsQuery.data?.meta}
              isDisabled={defsQuery.isPending}
            />
          }
        >
          {defsQuery.isPending ? (
            <TableSkeleton columns={5} />
          ) : (defsQuery.data?.items ?? []).length === 0 ? (
            <PageEmptyState
              title={t("empty.defs_title")}
              description={t("empty.defs_desc")}
            />
          ) : (
            <DataTable
              tableId="org-report-definitions"
              columns={defColumns}
              data={defsQuery.data?.items ?? []}
              getRowId={(r) => r.id}
              label={t("org.tabs.definitions")}
            />
          )}
        </ListCard>
      )}

      {activeTab === "runs" && (
        <ListCard
          footer={
            <Pagination
              meta={runsQuery.data?.meta}
              isDisabled={runsQuery.isPending}
            />
          }
        >
          {runsQuery.isPending ? (
            <TableSkeleton columns={6} />
          ) : (runsQuery.data?.items ?? []).length === 0 ? (
            <PageEmptyState
              title={t("empty.runs_title")}
              description={t("empty.runs_desc")}
            />
          ) : (
            <DataTable
              tableId="org-report-runs"
              columns={runColumns}
              data={runsQuery.data?.items ?? []}
              getRowId={(r) => r.id}
              label={t("org.tabs.runs")}
            />
          )}
        </ListCard>
      )}

      {/* New Custom Report Definition Dialog */}
      <Dialog open={showDefDialog} onOpenChange={setShowDefDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("dialog.org_def_title")}</DialogTitle>
            <DialogDescription>
              {t("dialog.org_def_desc")}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>{t("dialog.report_code")}</Label>
              <Input
                className="mt-1"
                value={defCode}
                onChange={(e) => setDefCode(e.target.value)}
                placeholder="CUSTOM_ATTENDANCE_MONTHLY"
              />
            </div>
            <div>
              <Label>{t("dialog.report_name")}</Label>
              <Input
                className="mt-1"
                value={defName}
                onChange={(e) => setDefName(e.target.value)}
                placeholder="Monthly Branch Attendance Summary"
              />
            </div>
            <div>
              <Label>{t("dialog.source_type")}</Label>
              <Select
                items={CORE_REPORTS.map((r) => ({
                  value: r.sourceType,
                  label: t(`sources.${r.key}`),
                }))}
                value={defSource}
                onValueChange={(v) => setDefSource(v ?? "EMPLOYEES")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {CORE_REPORTS.map((r) => (
                    <SelectItem key={r.sourceType} value={r.sourceType}>
                      {t(`sources.${r.key}`)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowDefDialog(false)}>
              {t("actions.cancel")}
            </Button>
            <Button
              loading={createDefMut.isPending}
              disabled={!defCode.trim() || !defName.trim()}
              onClick={() =>
                createDefMut.mutate(
                  {
                    reportCode: defCode.trim(),
                    reportName: defName.trim(),
                    sourceType: defSource,
                  },
                  {
                    onSuccess: () => {
                      setShowDefDialog(false)
                      setDefCode("")
                      setDefName("")
                      toast.success(t("toast.def_created"))
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }
            >
              {t("actions.create_definition")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Report Forms & Fields Dialog */}
      <Dialog
        open={Boolean(formsDefId)}
        onOpenChange={(open) => !open && setFormsDefId("")}
      >
        <DialogContent className="sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>{t("dialog.forms_title")}</DialogTitle>
            <DialogDescription>
              {formsDetailQuery.data
                ? `${formsDetailQuery.data.reportName} (${formsDetailQuery.data.reportCode})`
                : t("dialog.forms_desc")}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-4 py-2">
            {(formsDetailQuery.data?.forms ?? []).length > 0 && (
              <div className="flex flex-col gap-2">
                <Label>{t("dialog.existing_forms")}</Label>
                {(formsDetailQuery.data?.forms ?? []).map((f) => (
                  <div
                    key={f.id}
                    className="flex items-center justify-between rounded-md border p-2.5 text-sm"
                  >
                    <div>
                      <div className="font-medium">
                        {f.formName} · v{f.version}
                      </div>
                      <div className="text-xs text-muted-foreground">
                        {f.fields.map((fld) => fld.fieldLabel).join(", ") ||
                          t("dialog.no_fields")}
                      </div>
                    </div>
                    {canManageForms && (
                      <Button
                        size="icon-sm"
                        variant="ghost"
                        onClick={() => setDeleteFormTarget({ id: f.id, name: f.formName })}
                      >
                        <Trash2Icon className="size-4 text-destructive" />
                      </Button>
                    )}
                  </div>
                ))}
              </div>
            )}

            {canManageForms && (
              <div className="flex flex-col gap-3 rounded-lg border p-3">
                <div className="text-sm font-medium">{t("dialog.add_form_version")}</div>
                <div>
                  <Label>{t("dialog.form_name")}</Label>
                  <Input
                    className="mt-1"
                    value={formName}
                    onChange={(e) => setFormName(e.target.value)}
                    placeholder={t("dialog.form_name")}
                  />
                </div>
                <div className="flex flex-col gap-2">
                  <div className="flex items-center justify-between">
                    <Label>{t("dialog.fields")}</Label>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() =>
                        setFields((prev) => [
                          ...prev,
                          { fieldName: "", fieldLabel: "", dataType: "STRING" },
                        ])
                      }
                    >
                      <PlusIcon className="size-3.5" />
                      {t("actions.add_field")}
                    </Button>
                  </div>
                  {fields.map((fld, idx) => (
                    <div key={idx} className="grid grid-cols-3 gap-2">
                      <Input
                        placeholder={t("dialog.field_key")}
                        value={fld.fieldName}
                        onChange={(e) =>
                          setFields((prev) =>
                            prev.map((x, i) =>
                              i === idx ? { ...x, fieldName: e.target.value } : x
                            )
                          )
                        }
                      />
                      <Input
                        placeholder={t("dialog.field_label")}
                        value={fld.fieldLabel}
                        onChange={(e) =>
                          setFields((prev) =>
                            prev.map((x, i) =>
                              i === idx
                                ? { ...x, fieldLabel: e.target.value }
                                : x
                            )
                          )
                        }
                      />
                      <Button
                        type="button"
                        variant="outline"
                        disabled={fields.length <= 1}
                        onClick={() =>
                          setFields((prev) => prev.filter((_, i) => i !== idx))
                        }
                      >
                        {t("actions.remove")}
                      </Button>
                    </div>
                  ))}
                </div>
                <Button
                  type="button"
                  loading={createFormMut.isPending}
                  disabled={
                    !formName.trim() ||
                    fields.some((f) => !f.fieldName.trim() || !f.fieldLabel.trim())
                  }
                  onClick={() =>
                    createFormMut.mutate(
                      {
                        definitionId: formsDefId,
                        input: { formName: formName.trim(), fields },
                      },
                      {
                        onSuccess: () => {
                          setFormName("")
                          toast.success(t("toast.form_saved"))
                        },
                        onError: (err) => notifyApiError(err),
                      }
                    )
                  }
                >
                  {t("actions.save_form")}
                </Button>
              </div>
            )}
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setFormsDefId("")}>
              {t("actions.close")}
            </Button>
          </DialogFooter>
          <ConfirmDialog
            open={Boolean(deleteFormTarget)}
            title={t("delete_form_dialog.title")}
            description={t("delete_form_dialog.description", {
              name: deleteFormTarget?.name ?? "",
            })}
            isPending={deleteFormMut.isPending}
            onOpenChange={(open) => {
              if (!open) setDeleteFormTarget(null)
            }}
            onConfirm={() => {
              if (!deleteFormTarget) return
              deleteFormMut.mutate(deleteFormTarget.id, {
                onSuccess: () => {
                  setDeleteFormTarget(null)
                  toast.success(t("toast.form_deleted"))
                },
                onError: (err) => notifyApiError(err),
              })
            }}
          />
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteDefTarget)}
        title={t("delete_def_dialog.title")}
        description={t("delete_def_dialog.description", {
          name: deleteDefTarget?.name ?? "",
        })}
        isPending={deleteDefMut.isPending}
        onOpenChange={(open) => {
          if (!open) setDeleteDefTarget(null)
        }}
        onConfirm={() => {
          if (!deleteDefTarget) return
          deleteDefMut.mutate(deleteDefTarget.id, {
            onSuccess: () => {
              setDeleteDefTarget(null)
              toast.success(t("toast.def_deleted"))
            },
            onError: (err) => notifyApiError(err),
          })
        }}
      />
    </MotionStack>
  )
}
