import { useMemo, useState } from "react"
import {
  CheckIcon,
  ClockIcon,
  EyeIcon,
  PencilIcon,
  PlusIcon,
  Settings2Icon,
  Trash2Icon,
  XIcon,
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
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useEmployeesQuery } from "@/shared/queries/employee.query"
import {
  useCreateManualOvertimeEntryMutation,
  useCreateOvertimeCategoryMutation,
  useCreateOvertimeRequestMutation,
  useDeleteOvertimeCategoryMutation,
  useEditRejectedOvertimeRequestMutation,
  useOvertimeCategoriesQuery,
  useOvertimeEntriesQuery,
  useOvertimeRequestDetailQuery,
  useOvertimeRequestsQuery,
  useReviewOvertimeRequestMutation,
  useUpdateOvertimeCategoryMutation,
  useUpdateOvertimeRuleMutation,
} from "@/shared/queries/overtime.query"
import { useWorkflowsQuery } from "@/shared/queries/workflow.query"
import type {
  OvertimeCategory,
  OvertimeEntryItem,
  OvertimeRequestItem,
} from "@/shared/services/overtime.service"
import { toast } from "@/shared/stores/toast.store"
import { formatDate, formatLocalDateInput } from "@/util/format-date"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

type TabKey = "requests" | "entries" | "categories"

const reqCol = createDataTableColumns<OvertimeRequestItem>()
const entryCol = createDataTableColumns<OvertimeEntryItem>()
const catCol = createDataTableColumns<OvertimeCategory>()

function formatMinutes(mins: number) {
  const h = Math.floor(mins / 60)
  const m = mins % 60
  return h > 0 ? `${h}h ${m}m` : `${m}m`
}

export function OvertimeListPage() {
  const { t, i18n } = useTranslation("overtime")
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canCreate = can("org.overtime.create")
  const canManage = can("org.overtime.manage")
  const canApprove = can("org.overtime.approve")

  const rawTab = searchParams.get("tab")
  const activeTab: TabKey =
    rawTab === "entries" || rawTab === "categories" ? rawTab : "requests"

  const status = searchParams.get("status") ?? undefined
  const q = searchParams.get("q") ?? ""
  const from = searchParams.get("from") ?? ""
  const to = searchParams.get("to") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const catsQuery = useOvertimeCategoriesQuery()
  const employeesQuery = useEmployeesQuery({ page: 1, limit: 100 })
  const workflowsQuery = useWorkflowsQuery({
    page: 1,
    pageSize: 100,
    moduleType: "OVERTIME",
  })

  const requestsQuery = useOvertimeRequestsQuery({
    page,
    pageSize,
    status,
    q: q || undefined,
    from: from || undefined,
    to: to || undefined,
  })
  const entriesQuery = useOvertimeEntriesQuery({
    page,
    pageSize,
    q: q || undefined,
    from: from || undefined,
    to: to || undefined,
  })

  const createCatMut = useCreateOvertimeCategoryMutation()
  const updateCatMut = useUpdateOvertimeCategoryMutation()
  const deleteCatMut = useDeleteOvertimeCategoryMutation()
  const updateRuleMut = useUpdateOvertimeRuleMutation()
  const createReqMut = useCreateOvertimeRequestMutation()
  const editReqMut = useEditRejectedOvertimeRequestMutation()
  const reviewMut = useReviewOvertimeRequestMutation()
  const manualEntryMut = useCreateManualOvertimeEntryMutation()

  // Dialog states
  const [showCreateReq, setShowCreateReq] = useState(false)
  const [reqEmpId, setReqEmpId] = useState("")
  const [reqCatId, setReqCatId] = useState("")
  const [reqWorkDate, setReqWorkDate] = useState(() =>
    formatLocalDateInput(new Date())
  )
  const [reqStartTime, setReqStartTime] = useState("18:00")
  const [reqEndTime, setReqEndTime] = useState("20:00")
  const [reqReason, setReqReason] = useState("")

  // Detail & approval timeline dialog
  const [detailId, setDetailId] = useState<string>("")
  const detailQuery = useOvertimeRequestDetailQuery(detailId)

  // Review dialog
  const [reviewTarget, setReviewTarget] = useState<{
    item: OvertimeRequestItem
    decision: "APPROVED" | "REJECTED"
  } | null>(null)
  const [reviewRemarks, setReviewRemarks] = useState("")

  // Edit rejected request dialog (AT-008)
  const [editTarget, setEditTarget] = useState<OvertimeRequestItem | null>(null)
  const [editCatId, setEditCatId] = useState("")
  const [editWorkDate, setEditWorkDate] = useState("")
  const [editStartTime, setEditStartTime] = useState("")
  const [editEndTime, setEditEndTime] = useState("")
  const [editReason, setEditReason] = useState("")

  // Manual HR Entry dialog (ORG-FR-084)
  const [showManualEntry, setShowManualEntry] = useState(false)
  const [manEmpId, setManEmpId] = useState("")
  const [manCatId, setManCatId] = useState("")
  const [manWorkDate, setManWorkDate] = useState(() =>
    formatLocalDateInput(new Date())
  )
  const [manMinutes, setManMinutes] = useState("120")
  const [manMultiplier, setManMultiplier] = useState("")
  const [manRemarks, setManRemarks] = useState("")

  // Category create/edit dialog
  const [showCatDialog, setShowCatDialog] = useState(false)
  const [editingCat, setEditingCat] = useState<OvertimeCategory | null>(null)
  const [deleteCatTarget, setDeleteCatTarget] =
    useState<OvertimeCategory | null>(null)
  const [catCode, setCatCode] = useState("")
  const [catName, setCatName] = useState("")
  const [catDesc, setCatDesc] = useState("")
  const [catMultiplier, setCatMultiplier] = useState("1.5")
  const [catMinMins, setCatMinMins] = useState("30")
  const [catMaxMins, setCatMaxMins] = useState("480")

  // Rule configuration dialog
  const [ruleCat, setRuleCat] = useState<OvertimeCategory | null>(null)
  const [ruleWorkflowId, setRuleWorkflowId] = useState<string>("none")
  const [ruleName, setRuleName] = useState("")
  const [ruleCalcType, setRuleCalcType] = useState("HOURLY_MULTIPLIER")
  const [ruleMinMins, setRuleMinMins] = useState("30")
  const [ruleMaxMins, setRuleMaxMins] = useState("480")
  const [rulePreApproval, setRulePreApproval] = useState(true)

  const employees = useMemo(
    () => employeesQuery.data?.items ?? [],
    [employeesQuery.data]
  )
  const employeeItems = useMemo(
    () =>
      employees.map((e) => ({
        value: e.id,
        label: `${e.firstName} ${e.lastName} (${e.employeeCode})`,
      })),
    [employees]
  )

  const categories = useMemo(() => catsQuery.data ?? [], [catsQuery.data])
  const categoryItems = useMemo(
    () =>
      categories.map((c) => ({
        value: c.id,
        label: `${c.name} (${c.rateMultiplier}x)`,
      })),
    [categories]
  )

  const workflows = useMemo(
    () => workflowsQuery.data?.items ?? [],
    [workflowsQuery.data]
  )
  const workflowItems = useMemo(
    () => [
      { value: "none", label: t("columns.single_step_default") },
      ...workflows.map((w) => ({
        value: w.id,
        label: t("columns.steps_count", {
          name: w.workflowName,
          count: w.steps?.length ?? 0,
        }),
      })),
    ],
    [workflows, t]
  )

  function switchTab(nextTab: TabKey) {
    const next = new URLSearchParams()
    if (nextTab !== "requests") {
      next.set("tab", nextTab)
    }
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

  function openEditRejected(item: OvertimeRequestItem) {
    setEditTarget(item)
    setEditCatId(item.overtimeCategoryId)
    setEditWorkDate(item.workDate)
    setEditStartTime(item.startTime)
    setEditEndTime(item.endTime)
    setEditReason(item.reason)
  }

  function openCategoryDialog(cat?: OvertimeCategory) {
    if (cat) {
      setEditingCat(cat)
      setCatCode(cat.code)
      setCatName(cat.name)
      setCatDesc(cat.description ?? "")
      setCatMultiplier(String(cat.rateMultiplier))
      setCatMinMins(String(cat.minMinutes ?? 30))
      setCatMaxMins(String(cat.maxDailyMinutes ?? 480))
    } else {
      setEditingCat(null)
      setCatCode("")
      setCatName("")
      setCatDesc("")
      setCatMultiplier("1.5")
      setCatMinMins("30")
      setCatMaxMins("480")
    }
    setShowCatDialog(true)
  }

  function openRuleDialog(cat: OvertimeCategory) {
    setRuleCat(cat)
    setRuleWorkflowId(cat.approvalWorkflowId ?? "none")
    setRuleName(cat.ruleName ?? `${cat.name} Rule`)
    setRuleCalcType(cat.calculationType ?? "HOURLY_MULTIPLIER")
    setRuleMinMins(String(cat.minMinutes ?? 30))
    setRuleMaxMins(String(cat.maxDailyMinutes ?? 480))
    setRulePreApproval(cat.requiresPreApproval ?? true)
  }

  const requestColumns = reqCol.columns([
    reqCol.accessor("employeeName", {
      header: t("columns.employee"),
      enableSorting: false,
      cell: ({ row }) => (
        <div>
          <div className="font-medium text-foreground">
            {row.original.employeeName || row.original.employeeId}
          </div>
          <div className="font-mono text-xs text-muted-foreground">
            {row.original.employeeCode}
          </div>
        </div>
      ),
    }),
    reqCol.accessor("categoryName", {
      header: t("columns.category"),
      enableSorting: false,
      cell: ({ row }) => (
        <Badge variant="outline">
          {row.original.categoryName} ({row.original.multiplier}x)
        </Badge>
      ),
    }),
    reqCol.accessor("workDate", {
      header: t("columns.work_date"),
      enableSorting: false,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    reqCol.accessor("requestedMinutes", {
      header: t("columns.duration"),
      enableSorting: false,
      cell: ({ row }) =>
        `${row.original.startTime}–${row.original.endTime} (${formatMinutes(row.original.requestedMinutes)})`,
    }),
    reqCol.accessor("requestStatus", {
      header: t("columns.status"),
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex items-center gap-1.5">
          <StatusBadge status={row.original.requestStatus} />
          {row.original.revisionCount > 0 && (
            <Badge variant="secondary" className="text-[11px]">
              {t("columns.rev", { count: row.original.revisionCount })}
            </Badge>
          )}
        </div>
      ),
    }),
    reqCol.accessor("currentStepOrder", {
      header: t("columns.step"),
      enableSorting: false,
      cell: ({ row }) => (
        <span className="text-xs text-muted-foreground">
          {t("columns.level", { level: row.original.currentStepOrder || 1 })}
        </span>
      ),
    }),
    reqCol.display({
      id: "actions",
      header: t("columns.actions"),
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) => (
        <div className="flex items-center justify-end gap-1">
          <Button
            size="icon-sm"
            variant="ghost"
            title={t("actions.view_history")}
            onClick={() => setDetailId(row.original.id)}
          >
            <EyeIcon className="size-4" />
          </Button>
          {row.original.requestStatus === "REJECTED" && canCreate && (
            <Button
              size="icon-sm"
              variant="outline"
              title={t("actions.edit_resubmit")}
              onClick={() => openEditRejected(row.original)}
            >
              <PencilIcon className="size-4" />
            </Button>
          )}
          {row.original.requestStatus === "PENDING" && canApprove && (
            <>
              <Button
                size="icon-sm"
                variant="outline"
                title={t("actions.approve")}
                disabled={reviewMut.isPending}
                onClick={() => {
                  setReviewRemarks("")
                  setReviewTarget({ item: row.original, decision: "APPROVED" })
                }}
              >
                <CheckIcon className="size-4 text-emerald-600" />
              </Button>
              <Button
                size="icon-sm"
                variant="outline"
                title={t("actions.reject")}
                disabled={reviewMut.isPending}
                onClick={() => {
                  setReviewRemarks("")
                  setReviewTarget({ item: row.original, decision: "REJECTED" })
                }}
              >
                <XIcon className="size-4 text-destructive" />
              </Button>
            </>
          )}
        </div>
      ),
    }),
  ])

  const entryColumns = entryCol.columns([
    entryCol.accessor("employeeName", {
      header: t("columns.employee"),
      enableSorting: false,
      cell: ({ row }) => (
        <div>
          <div className="font-medium text-foreground">
            {row.original.employeeName || row.original.employeeId}
          </div>
          <div className="font-mono text-xs text-muted-foreground">
            {row.original.employeeCode}
          </div>
        </div>
      ),
    }),
    entryCol.accessor("categoryName", {
      header: t("columns.category"),
      enableSorting: false,
      cell: ({ row }) => (
        <Badge variant="outline">
          {row.original.categoryName} ({row.original.multiplier}x)
        </Badge>
      ),
    }),
    entryCol.accessor("workDate", {
      header: t("columns.work_date"),
      enableSorting: false,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    entryCol.accessor("approvedMinutes", {
      header: t("columns.approved_duration"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-medium">{formatMinutes(getValue())}</span>
      ),
    }),
    entryCol.accessor("source", {
      header: t("columns.source"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <ToneBadge tone={getValue() === "MANUAL" ? "brand" : "info"}>
          {getValue() === "MANUAL"
            ? t("columns.source_manual")
            : t("columns.source_request")}
        </ToneBadge>
      ),
    }),
    entryCol.accessor("remarks", {
      header: t("columns.remarks"),
      enableSorting: false,
      cell: ({ getValue }) => getValue() || "—",
    }),
  ])

  const categoryColumns = catCol.columns([
    catCol.accessor("code", {
      header: t("columns.code"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-mono text-xs font-medium">{getValue()}</span>
      ),
    }),
    catCol.accessor("name", {
      header: t("columns.category_name"),
      enableSorting: false,
    }),
    catCol.accessor("rateMultiplier", {
      header: t("columns.multiplier"),
      enableSorting: false,
      cell: ({ getValue }) => <Badge variant="secondary">{getValue()}x</Badge>,
    }),
    catCol.accessor("minMinutes", {
      header: t("columns.bounds"),
      enableSorting: false,
      cell: ({ row }) =>
        `${row.original.minMinutes}m – ${row.original.maxDailyMinutes}m`,
    }),
    catCol.accessor("status", {
      header: t("columns.status"),
      enableSorting: false,
      cell: ({ getValue }) => <StatusBadge status={getValue()} />,
    }),
    catCol.display({
      id: "actions",
      header: t("columns.actions"),
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) =>
        canManage ? (
          <div className="flex items-center justify-end gap-1">
            <Button
              size="icon-sm"
              variant="outline"
              title={t("actions.configure_rule")}
              onClick={() => openRuleDialog(row.original)}
            >
              <Settings2Icon className="size-4" />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              title={t("actions.edit_category")}
              onClick={() => openCategoryDialog(row.original)}
            >
              <PencilIcon className="size-4" />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              title={t("actions.delete_category")}
              disabled={deleteCatMut.isPending}
              onClick={() => setDeleteCatTarget(row.original)}
            >
              <Trash2Icon className="size-4 text-destructive" />
            </Button>
          </div>
        ) : (
          "—"
        ),
    }),
  ])

  const hasFilters = Boolean(status || q || from || to)

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-6">
      <PageHeader
        title={t("title")}
        description={t("description")}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            {canCreate && (
              <Button
                type="button"
                variant="outline"
                onClick={() => setShowCreateReq(true)}
              >
                <PlusIcon className="size-4" />
                {t("actions.submit_request")}
              </Button>
            )}
            {canManage && (
              <>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setShowManualEntry(true)}
                >
                  <ClockIcon className="size-4" />
                  {t("actions.manual_entry")}
                </Button>
                <Button type="button" onClick={() => openCategoryDialog()}>
                  <PlusIcon className="size-4" />
                  {t("actions.add_category")}
                </Button>
              </>
            )}
          </div>
        }
      />

      {/* Tabs */}
      <div className="flex gap-1 border-b">
        {(
          [
            { key: "requests", label: t("tabs.requests") },
            { key: "entries", label: t("tabs.entries") },
            { key: "categories", label: t("tabs.categories") },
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

      {activeTab === "requests" && (
        <ListCard
          toolbar={
            <FilterBar
              hasFilters={hasFilters}
              onReset={() => setSearchParams(new URLSearchParams())}
            >
              <SearchBox
                value={q}
                onValueChange={(val) => updateParam("q", val)}
                placeholder={t("filters.search_requests")}
                className="w-64"
              />
              <FilterSelect
                items={[
                  { value: "all", label: t("filters.all_status") },
                  { value: "PENDING", label: t("filters.status_pending") },
                  { value: "APPROVED", label: t("filters.status_approved") },
                  { value: "REJECTED", label: t("filters.status_rejected") },
                  { value: "CANCELLED", label: t("filters.status_cancelled") },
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
                aria-label={t("filters.from_date")}
              />
              <Input
                type="date"
                value={to}
                onChange={(e) => updateParam("to", e.target.value)}
                className="w-40"
                aria-label={t("filters.to_date")}
              />
            </FilterBar>
          }
          footer={
            <Pagination
              meta={requestsQuery.data?.meta}
              isDisabled={requestsQuery.isPending}
            />
          }
        >
          {requestsQuery.isPending ? (
            <TableSkeleton columns={7} />
          ) : (requestsQuery.data?.items ?? []).length === 0 ? (
            <PageEmptyState
              title={t("empty.requests_title")}
              description={t("empty.requests_desc")}
            />
          ) : (
            <DataTable
              tableId="overtime-requests"
              columns={requestColumns}
              data={requestsQuery.data?.items ?? []}
              getRowId={(r) => r.id}
              label={t("tabs.requests")}
            />
          )}
        </ListCard>
      )}

      {activeTab === "entries" && (
        <ListCard
          toolbar={
            <FilterBar
              hasFilters={Boolean(q || from || to)}
              onReset={() => setSearchParams(new URLSearchParams({ tab: "entries" }))}
            >
              <SearchBox
                value={q}
                onValueChange={(val) => updateParam("q", val)}
                placeholder={t("filters.search_employee")}
                className="w-64"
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
            <Pagination
              meta={entriesQuery.data?.meta}
              isDisabled={entriesQuery.isPending}
            />
          }
        >
          {entriesQuery.isPending ? (
            <TableSkeleton columns={6} />
          ) : (entriesQuery.data?.items ?? []).length === 0 ? (
            <PageEmptyState
              title={t("empty.entries_title")}
              description={t("empty.entries_desc")}
            />
          ) : (
            <DataTable
              tableId="overtime-entries"
              columns={entryColumns}
              data={entriesQuery.data?.items ?? []}
              getRowId={(r) => r.id}
              label={t("tabs.entries")}
            />
          )}
        </ListCard>
      )}

      {activeTab === "categories" && (
        <ListCard>
          {catsQuery.isPending ? (
            <TableSkeleton columns={6} />
          ) : categories.length === 0 ? (
            <PageEmptyState
              title={t("empty.categories_title")}
              description={t("empty.categories_desc")}
            />
          ) : (
            <DataTable
              tableId="overtime-categories"
              columns={categoryColumns}
              data={categories}
              getRowId={(c) => c.id}
              label={t("tabs.categories")}
            />
          )}
        </ListCard>
      )}

      {/* Submit Overtime Request Dialog */}
      <Dialog open={showCreateReq} onOpenChange={setShowCreateReq}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("dialog.submit_title")}</DialogTitle>
            <DialogDescription>
              {t("dialog.submit_desc")}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>{t("dialog.employee")}</Label>
              <Select
                items={employeeItems}
                value={reqEmpId}
                onValueChange={(v) => setReqEmpId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder={t("dialog.select_employee")} />
                </SelectTrigger>
                <SelectContent>
                  {employeeItems.map((e) => (
                    <SelectItem key={e.value} value={e.value}>
                      {e.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div>
              <Label>{t("dialog.overtime_category")}</Label>
              <Select
                items={categoryItems}
                value={reqCatId}
                onValueChange={(v) => setReqCatId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder={t("dialog.select_category")} />
                </SelectTrigger>
                <SelectContent>
                  {categoryItems.map((c) => (
                    <SelectItem key={c.value} value={c.value}>
                      {c.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-3 gap-2">
              <div>
                <Label>{t("dialog.work_date")}</Label>
                <Input
                  type="date"
                  className="mt-1"
                  value={reqWorkDate}
                  onChange={(e) => setReqWorkDate(e.target.value)}
                />
              </div>
              <div>
                <Label>{t("dialog.start_time")}</Label>
                <Input
                  type="time"
                  className="mt-1"
                  value={reqStartTime}
                  onChange={(e) => setReqStartTime(e.target.value)}
                />
              </div>
              <div>
                <Label>{t("dialog.end_time")}</Label>
                <Input
                  type="time"
                  className="mt-1"
                  value={reqEndTime}
                  onChange={(e) => setReqEndTime(e.target.value)}
                />
              </div>
            </div>
            <div>
              <Label>{t("dialog.reason")}</Label>
              <Textarea
                className="mt-1"
                value={reqReason}
                onChange={(e) => setReqReason(e.target.value)}
                placeholder={t("dialog.reason_placeholder")}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowCreateReq(false)}>
              {t("actions.cancel")}
            </Button>
            <Button
              loading={createReqMut.isPending}
              disabled={!reqCatId || !reqWorkDate || !reqReason.trim()}
              onClick={() =>
                createReqMut.mutate(
                  {
                    employeeId: reqEmpId || undefined,
                    overtimeCategoryId: reqCatId,
                    workDate: reqWorkDate,
                    startTime: reqStartTime,
                    endTime: reqEndTime,
                    reason: reqReason.trim(),
                  },
                  {
                    onSuccess: () => {
                      setShowCreateReq(false)
                      setReqReason("")
                      toast.success(t("toast.req_submitted"))
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }
            >
              {t("actions.submit_request")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Edit & Resubmit Rejected Overtime Request Dialog (AT-008) */}
      <Dialog
        open={Boolean(editTarget)}
        onOpenChange={(open) => !open && setEditTarget(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("dialog.edit_title")}</DialogTitle>
            <DialogDescription>
              {t("dialog.edit_desc")}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>{t("dialog.category")}</Label>
              <Select
                items={categoryItems}
                value={editCatId}
                onValueChange={(v) => setEditCatId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder={t("dialog.select_category")} />
                </SelectTrigger>
                <SelectContent>
                  {categoryItems.map((c) => (
                    <SelectItem key={c.value} value={c.value}>
                      {c.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-3 gap-2">
              <div>
                <Label>{t("dialog.work_date")}</Label>
                <Input
                  type="date"
                  className="mt-1"
                  value={editWorkDate}
                  onChange={(e) => setEditWorkDate(e.target.value)}
                />
              </div>
              <div>
                <Label>{t("dialog.start_time")}</Label>
                <Input
                  type="time"
                  className="mt-1"
                  value={editStartTime}
                  onChange={(e) => setEditStartTime(e.target.value)}
                />
              </div>
              <div>
                <Label>{t("dialog.end_time")}</Label>
                <Input
                  type="time"
                  className="mt-1"
                  value={editEndTime}
                  onChange={(e) => setEditEndTime(e.target.value)}
                />
              </div>
            </div>
            <div>
              <Label>{t("dialog.reason")}</Label>
              <Textarea
                className="mt-1"
                value={editReason}
                onChange={(e) => setEditReason(e.target.value)}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditTarget(null)}>
              {t("actions.cancel")}
            </Button>
            <Button
              loading={editReqMut.isPending}
              disabled={!editTarget || !editReason.trim()}
              onClick={() => {
                if (!editTarget) return
                editReqMut.mutate(
                  {
                    id: editTarget.id,
                    input: {
                      overtimeCategoryId: editCatId || undefined,
                      workDate: editWorkDate,
                      startTime: editStartTime,
                      endTime: editEndTime,
                      reason: editReason.trim(),
                    },
                  },
                  {
                    onSuccess: () => {
                      setEditTarget(null)
                      toast.success(t("toast.req_resubmitted"))
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }}
            >
              {t("actions.resubmit_request")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Review Dialog with Remarks */}
      <Dialog
        open={Boolean(reviewTarget)}
        onOpenChange={(open) => !open && setReviewTarget(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {reviewTarget?.decision === "APPROVED"
                ? t("dialog.approve_title")
                : t("dialog.reject_title")}
            </DialogTitle>
            <DialogDescription>
              {reviewTarget
                ? `${reviewTarget.item.employeeName} · ${reviewTarget.item.workDate} (${formatMinutes(reviewTarget.item.requestedMinutes)})`
                : ""}
            </DialogDescription>
          </DialogHeader>
          <div className="py-2">
            <Label>{t("dialog.remarks_optional")}</Label>
            <Textarea
              className="mt-1"
              value={reviewRemarks}
              onChange={(e) => setReviewRemarks(e.target.value)}
              placeholder={t("dialog.remarks_placeholder")}
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setReviewTarget(null)}>
              {t("actions.cancel")}
            </Button>
            <Button
              variant={
                reviewTarget?.decision === "REJECTED"
                  ? "destructive"
                  : "default"
              }
              loading={reviewMut.isPending}
              onClick={() => {
                if (!reviewTarget) return
                reviewMut.mutate(
                  {
                    id: reviewTarget.item.id,
                    decision: reviewTarget.decision,
                    remarks: reviewRemarks.trim() || null,
                  },
                  {
                    onSuccess: () => {
                      setReviewTarget(null)
                      toast.success(
                        reviewTarget.decision === "APPROVED"
                          ? t("toast.decision_approved")
                          : t("toast.decision_rejected")
                      )
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }}
            >
              {reviewTarget?.decision === "APPROVED"
                ? t("actions.confirm_approval")
                : t("actions.confirm_rejection")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Detail & Approval History Dialog */}
      <Dialog
        open={Boolean(detailId)}
        onOpenChange={(open) => !open && setDetailId("")}
      >
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>{t("dialog.detail_title")}</DialogTitle>
            <DialogDescription>
              {t("dialog.detail_desc")}
            </DialogDescription>
          </DialogHeader>
          {detailQuery.isPending ? (
            <div className="py-6 text-center text-sm text-muted-foreground">
              {t("dialog.loading_details")}
            </div>
          ) : detailQuery.data ? (
            <div className="flex flex-col gap-4 py-2 text-sm">
              <div className="grid grid-cols-2 gap-3 rounded-lg border p-3">
                <div>
                  <div className="text-xs text-muted-foreground">{t("dialog.employee")}</div>
                  <div className="font-medium">
                    {detailQuery.data.employeeName} (
                    {detailQuery.data.employeeCode})
                  </div>
                </div>
                <div>
                  <div className="text-xs text-muted-foreground">{t("columns.status")}</div>
                  <StatusBadge status={detailQuery.data.requestStatus} />
                </div>
                <div>
                  <div className="text-xs text-muted-foreground">{t("dialog.schedule")}</div>
                  <div>
                    {formatDate(detailQuery.data.workDate, i18n.language)} ·{" "}
                    {detailQuery.data.startTime}–{detailQuery.data.endTime}
                  </div>
                </div>
                <div>
                  <div className="text-xs text-muted-foreground">
                    {t("dialog.duration_revisions")}
                  </div>
                  <div>
                    {formatMinutes(detailQuery.data.requestedMinutes)} ·{" "}
                    {t("columns.rev", { count: detailQuery.data.revisionCount })}
                  </div>
                </div>
                <div className="col-span-2">
                  <div className="text-xs text-muted-foreground">{t("dialog.reason")}</div>
                  <div>{detailQuery.data.reason}</div>
                </div>
              </div>

              <div>
                <div className="mb-2 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
                  {t("dialog.approval_history")}
                </div>
                {(detailQuery.data.approvals ?? []).length === 0 ? (
                  <p className="text-xs text-muted-foreground">
                    {t("dialog.no_approvals")}
                  </p>
                ) : (
                  <div className="flex flex-col gap-2">
                    {(detailQuery.data.approvals ?? []).map((ap) => (
                      <div
                        key={ap.id}
                        className="flex items-start justify-between rounded-md border p-2.5 text-xs"
                      >
                        <div>
                          <div className="font-medium">
                            {t("columns.level", { level: ap.approvalLevel })} ·{" "}
                            {ap.approverName || t("dialog.reviewer")}
                          </div>
                          {ap.remarks && (
                            <div className="mt-0.5 text-muted-foreground">
                              {ap.remarks}
                            </div>
                          )}
                        </div>
                        <div className="text-right">
                          <StatusBadge status={ap.decision} />
                          <div className="mt-1 text-[11px] text-muted-foreground">
                            {formatDate(ap.decidedAt, i18n.language)}
                          </div>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            </div>
          ) : null}
          <DialogFooter>
            <Button variant="outline" onClick={() => setDetailId("")}>
              {t("actions.close")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Manual HR Overtime Entry Dialog (ORG-FR-084) */}
      <Dialog open={showManualEntry} onOpenChange={setShowManualEntry}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("dialog.manual_title")}</DialogTitle>
            <DialogDescription>
              {t("dialog.manual_desc")}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>{t("dialog.employee")}</Label>
              <Select
                items={employeeItems}
                value={manEmpId}
                onValueChange={(v) => setManEmpId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder={t("dialog.select_employee")} />
                </SelectTrigger>
                <SelectContent>
                  {employeeItems.map((e) => (
                    <SelectItem key={e.value} value={e.value}>
                      {e.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div>
              <Label>{t("dialog.category")}</Label>
              <Select
                items={categoryItems}
                value={manCatId}
                onValueChange={(v) => setManCatId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder={t("dialog.select_category")} />
                </SelectTrigger>
                <SelectContent>
                  {categoryItems.map((c) => (
                    <SelectItem key={c.value} value={c.value}>
                      {c.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-3 gap-2">
              <div>
                <Label>{t("dialog.work_date")}</Label>
                <Input
                  type="date"
                  className="mt-1"
                  value={manWorkDate}
                  onChange={(e) => setManWorkDate(e.target.value)}
                />
              </div>
              <div>
                <Label>{t("dialog.minutes")}</Label>
                <Input
                  type="number"
                  min={1}
                  className="mt-1"
                  value={manMinutes}
                  onChange={(e) => setManMinutes(e.target.value)}
                />
              </div>
              <div>
                <Label>{t("dialog.multiplier_opt")}</Label>
                <Input
                  type="number"
                  step="0.1"
                  className="mt-1"
                  placeholder={t("dialog.default_placeholder")}
                  value={manMultiplier}
                  onChange={(e) => setManMultiplier(e.target.value)}
                />
              </div>
            </div>
            <div>
              <Label>{t("dialog.remarks")}</Label>
              <Textarea
                className="mt-1"
                value={manRemarks}
                onChange={(e) => setManRemarks(e.target.value)}
                placeholder={t("dialog.hr_notes_placeholder")}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowManualEntry(false)}>
              {t("actions.cancel")}
            </Button>
            <Button
              loading={manualEntryMut.isPending}
              disabled={!manEmpId || !manCatId || !manWorkDate || !Number(manMinutes)}
              onClick={() =>
                manualEntryMut.mutate(
                  {
                    employeeId: manEmpId,
                    overtimeCategoryId: manCatId,
                    workDate: manWorkDate,
                    approvedMinutes: Number(manMinutes),
                    multiplier: manMultiplier ? Number(manMultiplier) : null,
                    remarks: manRemarks.trim() || null,
                  },
                  {
                    onSuccess: () => {
                      setShowManualEntry(false)
                      setManRemarks("")
                      toast.success(t("toast.manual_recorded"))
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }
            >
              {t("actions.record_entry")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Create / Edit Overtime Category Dialog */}
      <Dialog open={showCatDialog} onOpenChange={setShowCatDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {editingCat
                ? t("dialog.edit_cat_title")
                : t("dialog.create_cat_title")}
            </DialogTitle>
            <DialogDescription>
              {t("dialog.cat_desc")}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            {!editingCat && (
              <div>
                <Label>{t("dialog.code")}</Label>
                <Input
                  className="mt-1"
                  value={catCode}
                  onChange={(e) => setCatCode(e.target.value)}
                  placeholder="WEEKDAY_OT"
                />
              </div>
            )}
            <div>
              <Label>{t("dialog.name")}</Label>
              <Input
                className="mt-1"
                value={catName}
                onChange={(e) => setCatName(e.target.value)}
                placeholder="Weekday Overtime"
              />
            </div>
            <div>
              <Label>{t("dialog.description")}</Label>
              <Input
                className="mt-1"
                value={catDesc}
                onChange={(e) => setCatDesc(e.target.value)}
                placeholder={t("dialog.optional_desc")}
              />
            </div>
            <div className="grid grid-cols-3 gap-2">
              <div>
                <Label>{t("dialog.multiplier")}</Label>
                <Input
                  type="number"
                  step="0.1"
                  className="mt-1"
                  value={catMultiplier}
                  onChange={(e) => setCatMultiplier(e.target.value)}
                />
              </div>
              {!editingCat && (
                <>
                  <div>
                    <Label>{t("dialog.min_minutes")}</Label>
                    <Input
                      type="number"
                      className="mt-1"
                      value={catMinMins}
                      onChange={(e) => setCatMinMins(e.target.value)}
                    />
                  </div>
                  <div>
                    <Label>{t("dialog.max_daily_mins")}</Label>
                    <Input
                      type="number"
                      className="mt-1"
                      value={catMaxMins}
                      onChange={(e) => setCatMaxMins(e.target.value)}
                    />
                  </div>
                </>
              )}
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowCatDialog(false)}>
              {t("actions.cancel")}
            </Button>
            <Button
              loading={createCatMut.isPending || updateCatMut.isPending}
              disabled={(!editingCat && !catCode.trim()) || !catName.trim()}
              onClick={() => {
                if (editingCat) {
                  updateCatMut.mutate(
                    {
                      id: editingCat.id,
                      input: {
                        name: catName.trim(),
                        description: catDesc.trim() || null,
                        rateMultiplier: Number(catMultiplier) || 1.5,
                      },
                    },
                    {
                      onSuccess: () => {
                        setShowCatDialog(false)
                        toast.success(t("toast.cat_updated"))
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                } else {
                  createCatMut.mutate(
                    {
                      code: catCode.trim(),
                      name: catName.trim(),
                      description: catDesc.trim() || null,
                      rateMultiplier: Number(catMultiplier) || 1.5,
                      minMinutes: Number(catMinMins) || 30,
                      maxDailyMinutes: Number(catMaxMins) || 480,
                    },
                    {
                      onSuccess: () => {
                        setShowCatDialog(false)
                        toast.success(t("toast.cat_created"))
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                }
              }}
            >
              {editingCat
                ? t("actions.save_changes")
                : t("actions.create_category")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Configure Overtime Rule & Approval Workflow Dialog */}
      <Dialog
        open={Boolean(ruleCat)}
        onOpenChange={(open) => !open && setRuleCat(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("dialog.rule_title")}</DialogTitle>
            <DialogDescription>
              {ruleCat ? `${ruleCat.name} (${ruleCat.code})` : ""}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>{t("dialog.rule_name")}</Label>
              <Input
                className="mt-1"
                value={ruleName}
                onChange={(e) => setRuleName(e.target.value)}
              />
            </div>
            <div>
              <Label>{t("dialog.approval_workflow")}</Label>
              <Select
                items={workflowItems}
                value={ruleWorkflowId}
                onValueChange={(v) => setRuleWorkflowId(v ?? "none")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder={t("dialog.select_workflow")} />
                </SelectTrigger>
                <SelectContent>
                  {workflowItems.map((w) => (
                    <SelectItem key={w.value} value={w.value}>
                      {w.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <Label>{t("dialog.min_minutes")}</Label>
                <Input
                  type="number"
                  className="mt-1"
                  value={ruleMinMins}
                  onChange={(e) => setRuleMinMins(e.target.value)}
                />
              </div>
              <div>
                <Label>{t("dialog.max_daily_minutes")}</Label>
                <Input
                  type="number"
                  className="mt-1"
                  value={ruleMaxMins}
                  onChange={(e) => setRuleMaxMins(e.target.value)}
                />
              </div>
            </div>
            <div className="flex items-center justify-between pt-1">
              <Label>{t("dialog.requires_pre_approval")}</Label>
              <Switch
                checked={rulePreApproval}
                onCheckedChange={setRulePreApproval}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setRuleCat(null)}>
              {t("actions.cancel")}
            </Button>
            <Button
              loading={updateRuleMut.isPending}
              onClick={() => {
                if (!ruleCat) return
                updateRuleMut.mutate(
                  {
                    categoryId: ruleCat.id,
                    input: {
                      approvalWorkflowId:
                        ruleWorkflowId === "none" ? "" : ruleWorkflowId,
                      ruleName: ruleName.trim() || null,
                      calculationType: ruleCalcType,
                      minMinutes: Number(ruleMinMins) || 0,
                      maxDailyMinutes: Number(ruleMaxMins) || 480,
                      requiresPreApproval: rulePreApproval,
                    },
                  },
                  {
                    onSuccess: () => {
                      setRuleCat(null)
                      toast.success(t("toast.rule_saved"))
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }}
            >
              {t("actions.save_rule")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteCatTarget)}
        title={t("delete_dialog.title")}
        description={t("delete_dialog.description", {
          name: deleteCatTarget?.name ?? "",
        })}
        isPending={deleteCatMut.isPending}
        onOpenChange={(open) => {
          if (!open) setDeleteCatTarget(null)
        }}
        onConfirm={() => {
          if (!deleteCatTarget) return
          deleteCatMut.mutate(deleteCatTarget.id, {
            onSuccess: () => {
              setDeleteCatTarget(null)
              toast.success(t("toast.cat_deleted"))
            },
            onError: (err) => notifyApiError(err),
          })
        }}
      />
    </MotionStack>
  )
}
