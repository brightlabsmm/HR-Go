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
  usePlatformOrgOverviewQuery,
  usePlatformReportDefinitionDetailQuery,
  usePlatformReportDefinitionsQuery,
  usePlatformReportRunsQuery,
} from "@/shared/queries/report.query"
import {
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

type TabKey = "overview" | "definitions" | "runs"

const defCol = createDataTableColumns<ReportDefinition>()
const runCol = createDataTableColumns<ReportRun>()

export function PlatformReportsPage() {
  const { i18n } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canManage = can("platform.report.manage")
  const canExport = can("platform.report.export")

  const rawTab = searchParams.get("tab")
  const activeTab: TabKey =
    rawTab === "definitions" || rawTab === "runs" ? rawTab : "overview"

  const status = searchParams.get("status") ?? undefined
  const from = searchParams.get("from") ?? ""
  const to = searchParams.get("to") ?? ""
  const q = searchParams.get("q") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const overviewFilters = useMemo(
    () => ({
      status,
      from: from || undefined,
      to: to || undefined,
      q: q || undefined,
    }),
    [status, from, to, q]
  )

  const overviewQuery = usePlatformOrgOverviewQuery(overviewFilters)
  const defsQuery = usePlatformReportDefinitionsQuery({
    page,
    pageSize,
    q: q || undefined,
  })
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

  const [formsDefId, setFormsDefId] = useState("")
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
      await downloadPlatformOrgOverview(overviewFilters, format)
      toast.success(`Organization overview exported as ${format.toUpperCase()}.`)
    } catch (err) {
      notifyApiError(err)
    } finally {
      setExporting(false)
    }
  }

  const defColumns = defCol.columns([
    defCol.accessor("reportCode", {
      header: "Code",
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-mono text-xs font-medium">{getValue()}</span>
      ),
    }),
    defCol.accessor("reportName", {
      header: "Report Name",
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex items-center gap-2">
          <span className="font-medium text-foreground">
            {row.original.reportName}
          </span>
          {row.original.isSystemDefault && (
            <ToneBadge tone="info">System Default</ToneBadge>
          )}
        </div>
      ),
    }),
    defCol.accessor("sourceType", {
      header: "Source",
      enableSorting: false,
      cell: ({ getValue }) => <Badge variant="outline">{getValue()}</Badge>,
    }),
    defCol.accessor("status", {
      header: "Status",
      enableSorting: false,
      cell: ({ getValue }) => <StatusBadge status={getValue()} />,
    }),
    defCol.display({
      id: "actions",
      header: "Actions",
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
            Forms
          </Button>
          {canManage && !row.original.isSystemDefault && (
            <Button
              size="icon-sm"
              variant="outline"
              disabled={deleteDefMut.isPending}
              onClick={() =>
                deleteDefMut.mutate(row.original.id, {
                  onSuccess: () => toast.success("Definition deleted."),
                  onError: (err) => notifyApiError(err),
                })
              }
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
      header: "Report",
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
      header: "Rows",
      enableSorting: false,
    }),
    runCol.accessor("status", {
      header: "Status",
      enableSorting: false,
      cell: ({ getValue }) => <StatusBadge status={getValue()} />,
    }),
    runCol.accessor("generatedAt", {
      header: "Generated At",
      enableSorting: false,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    runCol.display({
      id: "actions",
      header: "Export",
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
              CSV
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
              Excel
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
        title="Platform Reports"
        description="View tenant lifecycle analytics, export organization overview reports, and manage report definitions"
        actions={
          <div className="flex items-center gap-2">
            {activeTab === "overview" && canExport && (
              <>
                <Button
                  type="button"
                  variant="outline"
                  loading={exporting}
                  onClick={() => void handleExportOverview("csv")}
                >
                  <DownloadIcon className="size-4" />
                  Export CSV
                </Button>
                <Button
                  type="button"
                  loading={exporting}
                  onClick={() => void handleExportOverview("xlsx")}
                >
                  Export Excel
                </Button>
              </>
            )}
            {activeTab === "definitions" && canManage && (
              <Button type="button" onClick={() => setShowDefDialog(true)}>
                <PlusIcon className="size-4" />
                New Definition
              </Button>
            )}
          </div>
        }
      />

      <div className="flex gap-1 border-b">
        {(
          [
            { key: "overview", label: "Organization Overview" },
            { key: "definitions", label: "Report Definitions & Forms" },
            { key: "runs", label: "Run History" },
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

      {activeTab === "overview" && (
        <div className="flex flex-col gap-5">
          {overviewQuery.data && (
            <ReportSummaryCards summary={overviewQuery.data.summary} />
          )}

          <ListCard
            toolbar={
              <FilterBar
                hasFilters={Boolean(status || from || to || q)}
                onReset={() => setSearchParams(new URLSearchParams())}
              >
                <SearchBox
                  value={q}
                  onValueChange={(val) => updateParam("q", val)}
                  placeholder="Search organization..."
                  className="w-64"
                />
                <FilterSelect
                  items={[
                    { value: "all", label: "All status" },
                    { value: "ACTIVE", label: "Active" },
                    { value: "PENDING", label: "Pending" },
                    { value: "SUSPENDED", label: "Suspended" },
                    { value: "INACTIVE", label: "Inactive" },
                  ]}
                  value={status ?? "all"}
                  label="All status"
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
              </FilterBar>
            }
            footer={
              overviewQuery.data ? (
                <div className="flex items-center justify-between px-4 py-3 text-xs text-muted-foreground">
                  <span>
                    {overviewQuery.data.totalRows} organization(s) included
                  </span>
                  <span>
                    Generated{" "}
                    {formatDate(overviewQuery.data.generatedAt, i18n.language)}
                  </span>
                </div>
              ) : null
            }
          >
            {overviewQuery.isPending ? (
              <TableSkeleton columns={8} />
            ) : overviewQuery.data ? (
              <ReportDataGrid report={overviewQuery.data} />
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
              title="No platform report definitions"
              description="Create a platform report definition to customize reporting forms."
            />
          ) : (
            <DataTable
              tableId="platform-report-definitions"
              columns={defColumns}
              data={defsQuery.data?.items ?? []}
              getRowId={(r) => r.id}
              label="Platform Report Definitions"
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
              title="No platform report runs"
              description="Generated platform reports will appear here for re-export."
            />
          ) : (
            <DataTable
              tableId="platform-report-runs"
              columns={runColumns}
              data={runsQuery.data?.items ?? []}
              getRowId={(r) => r.id}
              label="Platform Report Runs"
            />
          )}
        </ListCard>
      )}

      {/* New Platform Report Definition Dialog */}
      <Dialog open={showDefDialog} onOpenChange={setShowDefDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Create Platform Report Definition</DialogTitle>
            <DialogDescription>
              Create a custom platform-level report definition.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>Report Code</Label>
              <Input
                className="mt-1"
                value={defCode}
                onChange={(e) => setDefCode(e.target.value)}
                placeholder="TENANT_GROWTH_SUMMARY"
              />
            </div>
            <div>
              <Label>Report Name</Label>
              <Input
                className="mt-1"
                value={defName}
                onChange={(e) => setDefName(e.target.value)}
                placeholder="Tenant Growth & Adoption Summary"
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowDefDialog(false)}>
              Cancel
            </Button>
            <Button
              loading={createDefMut.isPending}
              disabled={!defCode.trim() || !defName.trim()}
              onClick={() =>
                createDefMut.mutate(
                  {
                    reportCode: defCode.trim(),
                    reportName: defName.trim(),
                    sourceType: "ORGANIZATIONS",
                  },
                  {
                    onSuccess: () => {
                      setShowDefDialog(false)
                      setDefCode("")
                      setDefName("")
                      toast.success("Platform report definition created.")
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }
            >
              Create Definition
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Platform Forms Dialog */}
      <Dialog
        open={Boolean(formsDefId)}
        onOpenChange={(open) => !open && setFormsDefId("")}
      >
        <DialogContent className="max-w-xl">
          <DialogHeader>
            <DialogTitle>Platform Report Forms</DialogTitle>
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
                    onClick={() =>
                      deleteFormMut.mutate(f.id, {
                        onSuccess: () => toast.success("Form deleted."),
                        onError: (err) => notifyApiError(err),
                      })
                    }
                  >
                    <Trash2Icon className="size-4 text-destructive" />
                  </Button>
                )}
              </div>
            ))}

            {canManage && (
              <div className="flex flex-col gap-3 rounded-lg border p-3">
                <div className="text-sm font-medium">Add New Form Version</div>
                <Input
                  value={formName}
                  onChange={(e) => setFormName(e.target.value)}
                  placeholder="Form name..."
                />
                {fields.map((fld, idx) => (
                  <div key={idx} className="grid grid-cols-2 gap-2">
                    <Input
                      placeholder="fieldKey"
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
                      placeholder="Field Label"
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
                          toast.success("Platform report form saved.")
                        },
                        onError: (err) => notifyApiError(err),
                      }
                    )
                  }
                >
                  Save Form
                </Button>
              </div>
            )}
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setFormsDefId("")}>
              Close
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </MotionStack>
  )
}
