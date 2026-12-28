import { useMemo, useState } from "react"
import {
  DownloadIcon,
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
import {
  useCreatePlatformReportDefinitionMutation,
  useCreatePlatformReportFormMutation,
  useDeletePlatformReportDefinitionMutation,
  useDeletePlatformReportFormMutation,
  usePlatformEmployeesQuery,
  usePlatformOrgOverviewQuery,
  usePlatformReportDefinitionDetailQuery,
  usePlatformReportDefinitionsQuery,
  usePlatformReportRunsQuery,
} from "@/shared/queries/report.query"
import {
  downloadPlatformEmployees,
  downloadPlatformOrgOverview,
  downloadPlatformReportRun,
  type ExportFormat,
  type ReportDefinition,
  type ReportFormFieldInput,
  type ReportRun,
} from "@/shared/services/report.service"
import { toast } from "@/shared/stores/toast.store"
import { formatDate } from "@/util/format-date"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

type TabKey = "overview" | "employees" | "definitions" | "runs"

const defCol = createDataTableColumns<ReportDefinition>()
const runCol = createDataTableColumns<ReportRun>()

interface DeleteTarget {
  id: string
  name: string
}

export function PlatformReportsPage() {
  const { t, i18n } = useTranslation("reports")
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canManage = can("platform.report.manage")
  const canExport = can("platform.report.export")

  const rawTab = searchParams.get("tab")
  const activeTab: TabKey =
    rawTab === "employees" || rawTab === "definitions" || rawTab === "runs"
      ? rawTab
      : "overview"

  const status = searchParams.get("status") ?? undefined
  const formId = searchParams.get("formId") ?? undefined
  const from = searchParams.get("from") ?? ""
  const to = searchParams.get("to") ?? ""
  const q = searchParams.get("q") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const overviewFilters = useMemo(
    () => ({
      status,
      formId,
      from: from || undefined,
      to: to || undefined,
      q: q || undefined,
    }),
    [status, formId, from, to, q]
  )

  const overviewQuery = usePlatformOrgOverviewQuery(overviewFilters)
  const employeesQuery = usePlatformEmployeesQuery(overviewFilters)
  const defsQuery = usePlatformReportDefinitionsQuery({
    page,
    pageSize,
    q: q || undefined,
  })
  const activeSourceType = activeTab === "employees" ? "EMPLOYEES" : "ORGANIZATIONS"
  const matchedPlatformDef = (defsQuery.data?.items ?? []).find(
    (d) => d.sourceType === activeSourceType
  )
  const matchedPlatformDefDetail = usePlatformReportDefinitionDetailQuery(
    matchedPlatformDef?.id ?? ""
  )
  const platformFormItems = [
    { value: "all", label: t("filters.default_columns") },
    ...((matchedPlatformDefDetail.data?.forms ?? [])
      .filter((f) => f.status === "ACTIVE")
      .map((f) => ({ value: f.id, label: `${f.formName} (v${f.version})` }))),
  ]
  const runsQuery = usePlatformReportRunsQuery({
    page,
    pageSize,
    q: q || undefined,
  })

  const createDefMut = useCreatePlatformReportDefinitionMutation()
  const deleteDefMut = useDeletePlatformReportDefinitionMutation()
  const createFormMut = useCreatePlatformReportFormMutation()
  const deleteFormMut = useDeletePlatformReportFormMutation()

  const [exporting, setExporting] = useState(false)
  const [showDefDialog, setShowDefDialog] = useState(false)
  const [defCode, setDefCode] = useState("")
  const [defName, setDefName] = useState("")
  const [defSourceType, setDefSourceType] = useState<"ORGANIZATIONS" | "EMPLOYEES">("ORGANIZATIONS")

  const [formsDefId, setFormsDefId] = useState("")
  const [deleteDefTarget, setDeleteDefTarget] = useState<DeleteTarget | null>(
    null
  )
  const [deleteFormTarget, setDeleteFormTarget] = useState<DeleteTarget | null>(
    null
  )
  const formsDetailQuery = usePlatformReportDefinitionDetailQuery(formsDefId)
  const [formName, setFormName] = useState("")
  const [fields, setFields] = useState<ReportFormFieldInput[]>([
    { fieldName: "code", fieldLabel: "Organization Code", dataType: "STRING" },
  ])

  function switchTab(nextTab: TabKey) {
    const next = new URLSearchParams()
    if (nextTab !== "overview") next.set("tab", nextTab)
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

  async function handleExportOverview(format: ExportFormat) {
    setExporting(true)
    try {
      if (activeTab === "employees") {
        await downloadPlatformEmployees(overviewFilters, format)
      } else {
        await downloadPlatformOrgOverview(overviewFilters, format)
      }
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
      header: t("columns.source"),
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
                void downloadPlatformReportRun(row.original.id, "csv").catch(
                  notifyApiError
                )
              }
            >
              <DownloadIcon className="size-3.5" />
              {t("actions.csv")}
            </Button>
            <Button
              size="sm"
              variant="outline"
              onClick={() =>
                void downloadPlatformReportRun(row.original.id, "xlsx").catch(
                  notifyApiError
                )
              }
            >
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
        title={t("platform.title")}
        description={t("platform.description")}
        actions={
          <div className="flex items-center gap-2">
            {(activeTab === "overview" || activeTab === "employees") && canExport && (
              <>
                <Button
                  type="button"
                  variant="outline"
                  loading={exporting}
                  onClick={() => void handleExportOverview("csv")}
                >
                  <DownloadIcon className="size-4" />
                  {t("actions.export_csv")}
                </Button>
                <Button
                  type="button"
                  loading={exporting}
                  onClick={() => void handleExportOverview("xlsx")}
                >
                  {t("actions.export_excel")}
                </Button>
              </>
            )}
            {activeTab === "definitions" && canManage && (
              <Button type="button" onClick={() => setShowDefDialog(true)}>
                <PlusIcon className="size-4" />
                {t("actions.new_def_short")}
              </Button>
            )}
          </div>
        }
      />

      <div className="flex gap-1 border-b">
        {(
          [
            { key: "overview", label: t("platform.tabs.overview") },
            { key: "employees", label: t("platform.tabs.employees") },
            { key: "definitions", label: t("platform.tabs.definitions") },
            { key: "runs", label: t("platform.tabs.runs") },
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

      {(activeTab === "overview" || activeTab === "employees") && (
        <div className="flex flex-col gap-5">
          {(activeTab === "employees" ? employeesQuery.data : overviewQuery.data) && (
            <ReportSummaryCards
              summary={
                (activeTab === "employees"
                  ? employeesQuery.data
                  : overviewQuery.data)!.summary
              }
            />
          )}

          <ListCard
            toolbar={
              <FilterBar
                hasFilters={Boolean(status || formId || from || to || q)}
                onReset={() =>
                  setSearchParams(
                    activeTab === "employees"
                      ? new URLSearchParams({ tab: "employees" })
                      : new URLSearchParams()
                  )
                }
              >
                <SearchBox
                  value={q}
                  onValueChange={(val) => updateParam("q", val)}
                  placeholder={
                    activeTab === "employees"
                      ? t("filters.search_emp_org")
                      : t("filters.search_org")
                  }
                  className="w-64"
                />
                <FilterSelect
                  items={[
                    { value: "all", label: t("filters.all_status") },
                    { value: "ACTIVE", label: t("filters.status_active") },
                    ...(activeTab === "employees"
                      ? [
                          { value: "RESIGNED", label: t("filters.status_resigned") },
                          { value: "TERMINATED", label: t("filters.status_terminated") },
                        ]
                      : [
                          { value: "PENDING", label: t("filters.status_pending") },
                          { value: "SUSPENDED", label: t("filters.status_suspended") },
                          { value: "INACTIVE", label: t("filters.status_inactive") },
                        ]),
                  ]}
                  value={status ?? "all"}
                  label={t("filters.all_status")}
                  onValueChange={(val) => updateParam("status", val)}
                  className="w-40"
                />
                <Input
                  type="date"
                  value={from}
                  onChange={(e) => updateParam("from", e.target.value)}
                  className="w-40"
                />
                <Input
                  type="date"
                  value={to}
                  onChange={(e) => updateParam("to", e.target.value)}
                  className="w-40"
                />
                {platformFormItems.length > 1 && (
                  <FilterSelect
                    items={platformFormItems}
                    value={formId ?? "all"}
                    label={t("filters.default_columns")}
                    onValueChange={(val) => updateParam("formId", val)}
                    className="w-48"
                  />
                )}
              </FilterBar>
            }
            footer={
              (activeTab === "employees" ? employeesQuery.data : overviewQuery.data) ? (
                <div className="flex items-center justify-between px-4 py-3 text-xs text-muted-foreground">
                  <span>
                    {t("footer.records_included", {
                      count: (activeTab === "employees"
                        ? employeesQuery.data
                        : overviewQuery.data)!.totalRows,
                    })}
                  </span>
                  <span>
                    {t("footer.generated", {
                      date: formatDate(
                        (activeTab === "employees"
                          ? employeesQuery.data
                          : overviewQuery.data)!.generatedAt,
                        i18n.language
                      ),
                    })}
                  </span>
                </div>
              ) : null
            }
          >
            {(activeTab === "employees"
              ? employeesQuery.isPending
              : overviewQuery.isPending) ? (
              <TableSkeleton columns={8} />
            ) : (activeTab === "employees"
                ? employeesQuery.data
                : overviewQuery.data) ? (
              <ReportDataGrid
                report={
                  (activeTab === "employees"
                    ? employeesQuery.data
                    : overviewQuery.data)!
                }
              />
            ) : null}
          </ListCard>
        </div>
      )}

      {activeTab === "definitions" && (
        <ListCard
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
              tableId="platform-report-definitions"
              columns={defColumns}
              data={defsQuery.data?.items ?? []}
              getRowId={(r) => r.id}
              label={t("platform.tabs.definitions")}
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
            <TableSkeleton columns={5} />
          ) : (runsQuery.data?.items ?? []).length === 0 ? (
            <PageEmptyState
              title={t("empty.runs_title")}
              description={t("empty.runs_desc")}
            />
          ) : (
            <DataTable
              tableId="platform-report-runs"
              columns={runColumns}
              data={runsQuery.data?.items ?? []}
              getRowId={(r) => r.id}
              label={t("platform.tabs.runs")}
            />
          )}
        </ListCard>
      )}

      {/* New Platform Report Definition Dialog */}
      <Dialog open={showDefDialog} onOpenChange={setShowDefDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("platform.def_dialog_title")}</DialogTitle>
            <DialogDescription>
              {t("platform.def_dialog_desc")}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>{t("dialog.report_code")}</Label>
              <Input
                className="mt-1"
                value={defCode}
                onChange={(e) => setDefCode(e.target.value)}
                placeholder="TENANT_GROWTH_SUMMARY"
              />
            </div>
            <div>
              <Label>{t("dialog.report_name")}</Label>
              <Input
                className="mt-1"
                value={defName}
                onChange={(e) => setDefName(e.target.value)}
                placeholder="Tenant Growth & Adoption Summary"
              />
            </div>
            <div>
              <Label>{t("dialog.source_type")}</Label>
              <Select
                items={[
                  { value: "ORGANIZATIONS", label: t("platform.source_organizations") },
                  { value: "EMPLOYEES", label: t("platform.source_employees") },
                ]}
                value={defSourceType}
                onValueChange={(val) =>
                  setDefSourceType(val === "EMPLOYEES" ? "EMPLOYEES" : "ORGANIZATIONS")
                }
              >
                <SelectTrigger className="mt-1">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ORGANIZATIONS">{t("platform.source_organizations")}</SelectItem>
                  <SelectItem value="EMPLOYEES">{t("platform.source_employees")}</SelectItem>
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
                    sourceType: defSourceType,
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

      {/* Platform Forms Dialog */}
      <Dialog
        open={Boolean(formsDefId)}
        onOpenChange={(open) => !open && setFormsDefId("")}
      >
        <DialogContent className="sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>{t("platform.forms_dialog_title")}</DialogTitle>
            <DialogDescription>
              {formsDetailQuery.data
                ? `${formsDetailQuery.data.reportName} (${formsDetailQuery.data.reportCode})`
                : ""}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-4 py-2">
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
                    {f.fields.map((fld) => fld.fieldLabel).join(", ") || "—"}
                  </div>
                </div>
                {canManage && (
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

            {canManage && (
              <div className="flex flex-col gap-3 rounded-lg border p-3">
                <div className="text-sm font-medium">{t("dialog.add_form_version")}</div>
                <Input
                  value={formName}
                  onChange={(e) => setFormName(e.target.value)}
                  placeholder={t("dialog.form_name")}
                />
                {fields.map((fld, idx) => (
                  <div key={idx} className="grid grid-cols-2 gap-2">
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
                  </div>
                ))}
                <Button
                  type="button"
                  loading={createFormMut.isPending}
                  disabled={!formName.trim()}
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
                  {t("actions.save_form_short")}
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
