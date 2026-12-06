import { useMemo, useState } from "react"
import {
  CalendarPlusIcon,
  CheckIcon,
  EyeIcon,
  PencilIcon,
  PlusIcon,
  RefreshCwIcon,
  Settings2Icon,
  SlidersHorizontalIcon,
  Trash2Icon,
  XIcon,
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
  useAdjustLeaveBalanceMutation,
  useAllocateLeaveBalancesMutation,
  useCreateLeaveRequestMutation,
  useCreateLeaveTypeMutation,
  useCreateManualLeaveRequestMutation,
  useDeleteLeaveTypeMutation,
  useEditRejectedLeaveRequestMutation,
  useLeaveAdjustmentsQuery,
  useLeaveBalancesQuery,
  useLeaveRequestDetailQuery,
  useLeaveRequestsQuery,
  useLeaveRulesQuery,
  useLeaveTypesQuery,
  useReviewLeaveRequestMutation,
  useUpdateLeaveRuleMutation,
  useUpdateLeaveTypeMutation,
} from "@/shared/queries/leave.query"
import { useWorkflowsQuery } from "@/shared/queries/workflow.query"
import type {
  LeaveAdjustmentItem,
  LeaveBalanceItem,
  LeaveRequestItem,
  LeaveType,
} from "@/shared/services/leave.service"
import { toast } from "@/shared/stores/toast.store"
import { formatDate } from "@/util/format-date"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

type TabKey = "requests" | "balances" | "types"

const reqCol = createDataTableColumns<LeaveRequestItem>()
const balCol = createDataTableColumns<LeaveBalanceItem>()
const adjCol = createDataTableColumns<LeaveAdjustmentItem>()
const typeCol = createDataTableColumns<LeaveType>()

export function LeaveListPage() {
  const { i18n } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canCreate = can("org.leave.create")
  const canManage = can("org.leave.manage")
  const canApprove = can("org.leave.approve")

  const rawTab = searchParams.get("tab")
  const activeTab: TabKey =
    rawTab === "balances" || rawTab === "types" ? rawTab : "requests"

  const status = searchParams.get("status") ?? undefined
  const leaveTypeFilter = searchParams.get("leaveTypeId") ?? undefined
  const q = searchParams.get("q") ?? ""
  const year = Number(searchParams.get("year")) || new Date().getFullYear()
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const typesQuery = useLeaveTypesQuery()
  const rulesQuery = useLeaveRulesQuery()
  const employeesQuery = useEmployeesQuery({ page: 1, limit: 100 })
  const workflowsQuery = useWorkflowsQuery({
    page: 1,
    pageSize: 100,
    moduleType: "LEAVE",
  })

  const requestsQuery = useLeaveRequestsQuery({
    page,
    pageSize,
    status,
    leaveTypeId: leaveTypeFilter,
    q: q || undefined,
  })
  const balancesQuery = useLeaveBalancesQuery({
    page,
    pageSize,
    year,
    leaveTypeId: leaveTypeFilter,
    q: q || undefined,
  })
  const adjustmentsQuery = useLeaveAdjustmentsQuery({
    page: 1,
    pageSize: 10,
    q: q || undefined,
  })

  const createTypeMut = useCreateLeaveTypeMutation()
  const updateTypeMut = useUpdateLeaveTypeMutation()
  const deleteTypeMut = useDeleteLeaveTypeMutation()
  const updateRuleMut = useUpdateLeaveRuleMutation()
  const allocateMut = useAllocateLeaveBalancesMutation()
  const adjustMut = useAdjustLeaveBalanceMutation()
  const createReqMut = useCreateLeaveRequestMutation()
  const createManualMut = useCreateManualLeaveRequestMutation()
  const editReqMut = useEditRejectedLeaveRequestMutation()
  const reviewMut = useReviewLeaveRequestMutation()

  // Submit / Manual Leave Dialog
  const [reqDialogMode, setReqDialogMode] = useState<"self" | "manual" | null>(
    null
  )
  const [reqEmpId, setReqEmpId] = useState("")
  const [reqTypeId, setReqTypeId] = useState("")
  const [reqStartDate, setReqStartDate] = useState(
    new Date().toISOString().slice(0, 10)
  )
  const [reqEndDate, setReqEndDate] = useState(
    new Date().toISOString().slice(0, 10)
  )
  const [reqHalfDay, setReqHalfDay] = useState(false)
  const [reqReason, setReqReason] = useState("")
  const [reqRemarks, setReqRemarks] = useState("")

  // Detail & approval timeline dialog
  const [detailId, setDetailId] = useState("")
  const detailQuery = useLeaveRequestDetailQuery(detailId)

  // Review dialog
  const [reviewTarget, setReviewTarget] = useState<{
    item: LeaveRequestItem
    decision: "APPROVED" | "REJECTED"
  } | null>(null)
  const [reviewRemarks, setReviewRemarks] = useState("")

  // Edit rejected request dialog (AT-010)
  const [editTarget, setEditTarget] = useState<LeaveRequestItem | null>(null)
  const [editTypeId, setEditTypeId] = useState("")
  const [editStartDate, setEditStartDate] = useState("")
  const [editEndDate, setEditEndDate] = useState("")
  const [editHalfDay, setEditHalfDay] = useState(false)
  const [editReason, setEditReason] = useState("")

  // Balance allocation & adjustment dialogs
  const [showAllocate, setShowAllocate] = useState(false)
  const [allocYear, setAllocYear] = useState(String(new Date().getFullYear()))
  const [allocEmpId, setAllocEmpId] = useState("all")
  const [allocTypeId, setAllocTypeId] = useState("all")

  const [showAdjust, setShowAdjust] = useState(false)
  const [adjEmpId, setAdjEmpId] = useState("")
  const [adjTypeId, setAdjTypeId] = useState("")
  const [adjYear, setAdjYear] = useState(String(new Date().getFullYear()))
  const [adjDays, setAdjDays] = useState("1")
  const [adjReason, setAdjReason] = useState("")

  // Leave Type create/edit dialog
  const [showTypeDialog, setShowTypeDialog] = useState(false)
  const [editingType, setEditingType] = useState<LeaveType | null>(null)
  const [typeCode, setTypeCode] = useState("")
  const [typeName, setTypeName] = useState("")
  const [typeAllowance, setTypeAllowance] = useState("10")
  const [typeIsPaid, setTypeIsPaid] = useState(true)
  const [typeReqBalance, setTypeReqBalance] = useState(true)

  // Leave Rule dialog
  const [ruleType, setRuleType] = useState<LeaveType | null>(null)
  const [ruleWorkflowId, setRuleWorkflowId] = useState("none")
  const [ruleAccrualType, setRuleAccrualType] = useState("ANNUAL_UPFRONT")
  const [ruleMinNotice, setRuleMinNotice] = useState("0")
  const [ruleMaxConsec, setRuleMaxConsec] = useState("")
  const [ruleHalfDay, setRuleHalfDay] = useState(true)
  const [ruleCarryOver, setRuleCarryOver] = useState("0")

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
  const allocEmployeeItems = useMemo(
    () => [{ value: "all", label: "All Active Employees" }, ...employeeItems],
    [employeeItems]
  )

  const leaveTypes = useMemo(() => typesQuery.data ?? [], [typesQuery.data])
  const leaveTypeItems = useMemo(
    () =>
      leaveTypes.map((lt) => ({
        value: lt.id,
        label: `${lt.name} (${lt.code})`,
      })),
    [leaveTypes]
  )
  const allocTypeItems = useMemo(
    () => [{ value: "all", label: "All Active Leave Types" }, ...leaveTypeItems],
    [leaveTypeItems]
  )

  const workflows = useMemo(
    () => workflowsQuery.data?.items ?? [],
    [workflowsQuery.data]
  )
  const workflowItems = useMemo(
    () => [
      { value: "none", label: "Single-step default approval" },
      ...workflows.map((w) => ({
        value: w.id,
        label: `${w.workflowName} (${w.steps?.length ?? 0} steps)`,
      })),
    ],
    [workflows]
  )

  const rulesItems = rulesQuery.data?.items
  const rulesByType = useMemo(() => {
    const map = new Map<string, (typeof rulesItems extends (infer T)[] | undefined ? T : never)>()
    for (const r of rulesItems ?? []) {
      map.set(r.leaveTypeId, r)
    }
    return map
  }, [rulesItems])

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

  function openEditRejected(item: LeaveRequestItem) {
    setEditTarget(item)
    setEditTypeId(item.leaveTypeId)
    setEditStartDate(item.startDate)
    setEditEndDate(item.endDate)
    setEditHalfDay(item.isHalfDay)
    setEditReason(item.reason)
  }

  function openTypeDialog(lt?: LeaveType) {
    if (lt) {
      setEditingType(lt)
      setTypeCode(lt.code)
      setTypeName(lt.name)
      setTypeAllowance(String(lt.annualAllowance))
      setTypeIsPaid(lt.isPaid)
      setTypeReqBalance(lt.requiresBalance)
    } else {
      setEditingType(null)
      setTypeCode("")
      setTypeName("")
      setTypeAllowance("10")
      setTypeIsPaid(true)
      setTypeReqBalance(true)
    }
    setShowTypeDialog(true)
  }

  function openRuleDialog(lt: LeaveType) {
    const existing = rulesByType.get(lt.id)
    setRuleType(lt)
    setRuleWorkflowId(existing?.approvalWorkflowId ?? "none")
    setRuleAccrualType(existing?.accrualType ?? "ANNUAL_UPFRONT")
    setRuleMinNotice(String(existing?.minNoticeDays ?? 0))
    setRuleMaxConsec(
      existing?.maxConsecutiveDays != null
        ? String(existing.maxConsecutiveDays)
        : ""
    )
    setRuleHalfDay(existing?.allowHalfDay ?? true)
    setRuleCarryOver(String(existing?.carryOverLimit ?? 0))
  }

  const requestColumns = reqCol.columns([
    reqCol.accessor("employeeName", {
      header: "Employee",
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
    reqCol.accessor("leaveTypeName", {
      header: "Leave Type",
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex items-center gap-1.5">
          <Badge variant="outline">{row.original.leaveTypeName}</Badge>
          {row.original.source === "HR_MANUAL" && (
            <ToneBadge tone="brand">HR</ToneBadge>
          )}
        </div>
      ),
    }),
    reqCol.accessor("startDate", {
      header: "Period",
      enableSorting: false,
      cell: ({ row }) =>
        `${formatDate(row.original.startDate, i18n.language)} – ${formatDate(row.original.endDate, i18n.language)}`,
    }),
    reqCol.accessor("requestedDays", {
      header: "Days",
      enableSorting: false,
      cell: ({ row }) =>
        `${row.original.requestedDays}d${row.original.isHalfDay ? " (Half)" : ""}`,
    }),
    reqCol.accessor("requestStatus", {
      header: "Status",
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex items-center gap-1.5">
          <StatusBadge status={row.original.requestStatus} />
          {row.original.revisionCount > 0 && (
            <Badge variant="secondary" className="text-[11px]">
              Rev {row.original.revisionCount}
            </Badge>
          )}
        </div>
      ),
    }),
    reqCol.display({
      id: "actions",
      header: "Actions",
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) => (
        <div className="flex items-center justify-end gap-1">
          <Button
            size="icon-sm"
            variant="ghost"
            title="View details & approval history"
            onClick={() => setDetailId(row.original.id)}
          >
            <EyeIcon className="size-4" />
          </Button>
          {row.original.requestStatus === "REJECTED" && canCreate && (
            <Button
              size="icon-sm"
              variant="outline"
              title="Edit & resubmit rejected leave request"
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
                title="Approve"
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
                title="Reject"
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

  const balanceColumns = balCol.columns([
    balCol.accessor("employeeName", {
      header: "Employee",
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
    balCol.accessor("leaveTypeName", {
      header: "Leave Type",
      enableSorting: false,
      cell: ({ getValue }) => <Badge variant="outline">{getValue()}</Badge>,
    }),
    balCol.accessor("balanceYear", {
      header: "Year",
      enableSorting: false,
    }),
    balCol.accessor("allocatedDays", {
      header: "Allocated",
      enableSorting: false,
      cell: ({ getValue }) => `${getValue()}d`,
    }),
    balCol.accessor("usedDays", {
      header: "Used",
      enableSorting: false,
      cell: ({ getValue }) => `${getValue()}d`,
    }),
    balCol.accessor("pendingDays", {
      header: "Pending",
      enableSorting: false,
      cell: ({ getValue }) => `${getValue()}d`,
    }),
    balCol.accessor("remainingDays", {
      header: "Remaining",
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-semibold text-foreground">{getValue()}d</span>
      ),
    }),
  ])

  const adjustmentColumns = adjCol.columns([
    adjCol.accessor("employeeName", {
      header: "Employee",
      enableSorting: false,
      cell: ({ row }) => (
        <span>
          {row.original.employeeName} ({row.original.employeeCode})
        </span>
      ),
    }),
    adjCol.accessor("leaveTypeName", {
      header: "Leave Type",
      enableSorting: false,
    }),
    adjCol.accessor("adjustmentDays", {
      header: "Adjustment",
      enableSorting: false,
      cell: ({ getValue }) => {
        const v = getValue()
        return (
          <ToneBadge tone={v >= 0 ? "success" : "destructive"}>
            {`${v > 0 ? "+" : ""}${v}d`}
          </ToneBadge>
        )
      },
    }),
    adjCol.accessor("reason", {
      header: "Reason",
      enableSorting: false,
    }),
    adjCol.accessor("adjustedByName", {
      header: "Adjusted By",
      enableSorting: false,
      cell: ({ getValue }) => getValue() || "—",
    }),
    adjCol.accessor("createdAt", {
      header: "Date",
      enableSorting: false,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
  ])

  const typeColumns = typeCol.columns([
    typeCol.accessor("code", {
      header: "Code",
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-mono text-xs font-medium">{getValue()}</span>
      ),
    }),
    typeCol.accessor("name", {
      header: "Leave Type",
      enableSorting: false,
    }),
    typeCol.accessor("annualAllowance", {
      header: "Allowance",
      enableSorting: false,
      cell: ({ row }) =>
        row.original.requiresBalance
          ? `${row.original.annualAllowance}d / year`
          : "Untracked",
    }),
    typeCol.accessor("isPaid", {
      header: "Paid",
      enableSorting: false,
      cell: ({ getValue }) => (
        <Badge variant="secondary">{getValue() ? "Paid" : "Unpaid"}</Badge>
      ),
    }),
    typeCol.accessor("status", {
      header: "Status",
      enableSorting: false,
      cell: ({ getValue }) => <StatusBadge status={getValue()} />,
    }),
    typeCol.display({
      id: "actions",
      header: "Actions",
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) =>
        canManage ? (
          <div className="flex items-center justify-end gap-1">
            <Button
              size="icon-sm"
              variant="outline"
              title="Configure rule & approval workflow"
              onClick={() => openRuleDialog(row.original)}
            >
              <Settings2Icon className="size-4" />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              title="Edit leave type"
              onClick={() => openTypeDialog(row.original)}
            >
              <PencilIcon className="size-4" />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              title="Delete leave type"
              disabled={deleteTypeMut.isPending}
              onClick={() =>
                deleteTypeMut.mutate(row.original.id, {
                  onSuccess: () => toast.success("Leave type deleted."),
                  onError: (err) => notifyApiError(err),
                })
              }
            >
              <Trash2Icon className="size-4 text-destructive" />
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
        title="Leave Management"
        description="Configure leave types and rules, manage balances, record HR entries, and review leave requests"
        actions={
          <div className="flex flex-wrap items-center gap-2">
            {canCreate && (
              <Button
                type="button"
                variant="outline"
                onClick={() => setReqDialogMode("self")}
              >
                <PlusIcon className="size-4" />
                Submit Leave
              </Button>
            )}
            {canManage && (
              <>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setReqDialogMode("manual")}
                >
                  <CalendarPlusIcon className="size-4" />
                  Manual HR Leave
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setShowAllocate(true)}
                >
                  <RefreshCwIcon className="size-4" />
                  Allocate Balances
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => setShowAdjust(true)}
                >
                  <SlidersHorizontalIcon className="size-4" />
                  Adjust Balance
                </Button>
                <Button type="button" onClick={() => openTypeDialog()}>
                  <PlusIcon className="size-4" />
                  Add Leave Type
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
            { key: "requests", label: "Leave Requests" },
            { key: "balances", label: "Balances & Adjustments" },
            { key: "types", label: "Leave Types & Rules" },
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
              hasFilters={Boolean(status || leaveTypeFilter || q)}
              onReset={() => setSearchParams(new URLSearchParams())}
            >
              <SearchBox
                value={q}
                onValueChange={(val) => updateParam("q", val)}
                placeholder="Search employee or reason..."
                className="w-64"
              />
              <FilterSelect
                items={[
                  { value: "all", label: "All status" },
                  { value: "PENDING", label: "Pending" },
                  { value: "APPROVED", label: "Approved" },
                  { value: "REJECTED", label: "Rejected" },
                  { value: "CANCELLED", label: "Cancelled" },
                ]}
                value={status ?? "all"}
                label="All status"
                onValueChange={(val) => updateParam("status", val)}
                className="w-40"
              />
              <FilterSelect
                items={[
                  { value: "all", label: "All leave types" },
                  ...leaveTypeItems,
                ]}
                value={leaveTypeFilter ?? "all"}
                label="All leave types"
                onValueChange={(val) => updateParam("leaveTypeId", val)}
                className="w-48"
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
            <TableSkeleton columns={6} />
          ) : (requestsQuery.data?.items ?? []).length === 0 ? (
            <PageEmptyState
              title="No leave requests"
              description="Employee leave requests submitted via web or mobile will appear here."
            />
          ) : (
            <DataTable
              tableId="leave-requests"
              columns={requestColumns}
              data={requestsQuery.data?.items ?? []}
              getRowId={(r) => r.id}
              label="Leave Requests"
            />
          )}
        </ListCard>
      )}

      {activeTab === "balances" && (
        <div className="flex flex-col gap-6">
          <ListCard
            toolbar={
              <FilterBar
                hasFilters={Boolean(q || leaveTypeFilter)}
                onReset={() =>
                  setSearchParams(new URLSearchParams({ tab: "balances" }))
                }
              >
                <SearchBox
                  value={q}
                  onValueChange={(val) => updateParam("q", val)}
                  placeholder="Search employee..."
                  className="w-64"
                />
                <Input
                  type="number"
                  min={2000}
                  max={2100}
                  value={year}
                  onChange={(e) => updateParam("year", e.target.value)}
                  className="w-28"
                  aria-label="Balance year"
                />
                <FilterSelect
                  items={[
                    { value: "all", label: "All leave types" },
                    ...leaveTypeItems,
                  ]}
                  value={leaveTypeFilter ?? "all"}
                  label="All leave types"
                  onValueChange={(val) => updateParam("leaveTypeId", val)}
                  className="w-48"
                />
              </FilterBar>
            }
            footer={
              <Pagination
                meta={balancesQuery.data?.meta}
                isDisabled={balancesQuery.isPending}
              />
            }
          >
            {balancesQuery.isPending ? (
              <TableSkeleton columns={7} />
            ) : (balancesQuery.data?.items ?? []).length === 0 ? (
              <PageEmptyState
                title="No leave balances found"
                description="Use Allocate Balances to initialize annual leave quotas for active employees."
              />
            ) : (
              <DataTable
                tableId="leave-balances"
                columns={balanceColumns}
                data={balancesQuery.data?.items ?? []}
                getRowId={(b) => b.id}
                label="Leave Balances"
              />
            )}
          </ListCard>

          {(adjustmentsQuery.data?.items ?? []).length > 0 && (
            <ListCard
              toolbar={
                <div className="text-sm font-semibold text-foreground">
                  Recent Balance Adjustments
                </div>
              }
            >
              <DataTable
                tableId="leave-adjustments"
                columns={adjustmentColumns}
                data={adjustmentsQuery.data?.items ?? []}
                getRowId={(a) => a.id}
                label="Leave Adjustments"
              />
            </ListCard>
          )}
        </div>
      )}

      {activeTab === "types" && (
        <ListCard>
          {typesQuery.isPending ? (
            <TableSkeleton columns={6} />
          ) : leaveTypes.length === 0 ? (
            <PageEmptyState
              title="No leave types configured"
              description="Add a leave type to set annual quotas, accrual rules, and approval workflows."
            />
          ) : (
            <DataTable
              tableId="leave-types"
              columns={typeColumns}
              data={leaveTypes}
              getRowId={(t) => t.id}
              label="Leave Types"
            />
          )}
        </ListCard>
      )}

      {/* Submit Leave / Manual HR Leave Dialog */}
      <Dialog
        open={Boolean(reqDialogMode)}
        onOpenChange={(open) => !open && setReqDialogMode(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {reqDialogMode === "manual"
                ? "Record Manual HR Leave"
                : "Submit Leave Request"}
            </DialogTitle>
            <DialogDescription>
              {reqDialogMode === "manual"
                ? "Immediately approves and deducts from the employee's leave balance."
                : "Submit a leave request for approval."}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>Employee</Label>
              <Select
                items={employeeItems}
                value={reqEmpId}
                onValueChange={(v) => setReqEmpId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder="Select employee" />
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
              <Label>Leave Type</Label>
              <Select
                items={leaveTypeItems}
                value={reqTypeId}
                onValueChange={(v) => setReqTypeId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder="Select leave type" />
                </SelectTrigger>
                <SelectContent>
                  {leaveTypeItems.map((t) => (
                    <SelectItem key={t.value} value={t.value}>
                      {t.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <Label>Start Date</Label>
                <Input
                  type="date"
                  className="mt-1"
                  value={reqStartDate}
                  onChange={(e) => setReqStartDate(e.target.value)}
                />
              </div>
              <div>
                <Label>End Date</Label>
                <Input
                  type="date"
                  className="mt-1"
                  value={reqEndDate}
                  onChange={(e) => setReqEndDate(e.target.value)}
                />
              </div>
            </div>
            <div className="flex items-center justify-between">
              <Label>Half-Day Leave</Label>
              <Switch checked={reqHalfDay} onCheckedChange={setReqHalfDay} />
            </div>
            <div>
              <Label>Reason</Label>
              <Textarea
                className="mt-1"
                value={reqReason}
                onChange={(e) => setReqReason(e.target.value)}
                placeholder="Reason for leave..."
              />
            </div>
            {reqDialogMode === "manual" && (
              <div>
                <Label>HR Remarks (Optional)</Label>
                <Input
                  className="mt-1"
                  value={reqRemarks}
                  onChange={(e) => setReqRemarks(e.target.value)}
                  placeholder="Optional approval note"
                />
              </div>
            )}
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setReqDialogMode(null)}>
              Cancel
            </Button>
            <Button
              loading={createReqMut.isPending || createManualMut.isPending}
              disabled={
                !reqTypeId ||
                !reqStartDate ||
                !reqEndDate ||
                !reqReason.trim() ||
                (reqDialogMode === "manual" && !reqEmpId)
              }
              onClick={() => {
                if (reqDialogMode === "manual") {
                  createManualMut.mutate(
                    {
                      employeeId: reqEmpId,
                      leaveTypeId: reqTypeId,
                      startDate: reqStartDate,
                      endDate: reqEndDate,
                      isHalfDay: reqHalfDay,
                      reason: reqReason.trim(),
                      remarks: reqRemarks.trim() || null,
                    },
                    {
                      onSuccess: () => {
                        setReqDialogMode(null)
                        setReqReason("")
                        setReqRemarks("")
                        toast.success("Manual leave record created.")
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                } else {
                  createReqMut.mutate(
                    {
                      employeeId: reqEmpId || undefined,
                      leaveTypeId: reqTypeId,
                      startDate: reqStartDate,
                      endDate: reqEndDate,
                      isHalfDay: reqHalfDay,
                      reason: reqReason.trim(),
                    },
                    {
                      onSuccess: () => {
                        setReqDialogMode(null)
                        setReqReason("")
                        toast.success("Leave request submitted.")
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                }
              }}
            >
              {reqDialogMode === "manual" ? "Record Leave" : "Submit Request"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Edit & Resubmit Rejected Leave Request Dialog (AT-010) */}
      <Dialog
        open={Boolean(editTarget)}
        onOpenChange={(open) => !open && setEditTarget(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Edit & Resubmit Rejected Leave</DialogTitle>
            <DialogDescription>
              Only rejected leave requests can be edited. Resubmitting
              re-reserves leave balance and restarts approval.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>Leave Type</Label>
              <Select
                items={leaveTypeItems}
                value={editTypeId}
                onValueChange={(v) => setEditTypeId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder="Select leave type" />
                </SelectTrigger>
                <SelectContent>
                  {leaveTypeItems.map((t) => (
                    <SelectItem key={t.value} value={t.value}>
                      {t.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <Label>Start Date</Label>
                <Input
                  type="date"
                  className="mt-1"
                  value={editStartDate}
                  onChange={(e) => setEditStartDate(e.target.value)}
                />
              </div>
              <div>
                <Label>End Date</Label>
                <Input
                  type="date"
                  className="mt-1"
                  value={editEndDate}
                  onChange={(e) => setEditEndDate(e.target.value)}
                />
              </div>
            </div>
            <div className="flex items-center justify-between">
              <Label>Half-Day Leave</Label>
              <Switch checked={editHalfDay} onCheckedChange={setEditHalfDay} />
            </div>
            <div>
              <Label>Reason</Label>
              <Textarea
                className="mt-1"
                value={editReason}
                onChange={(e) => setEditReason(e.target.value)}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setEditTarget(null)}>
              Cancel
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
                      leaveTypeId: editTypeId || undefined,
                      startDate: editStartDate,
                      endDate: editEndDate,
                      isHalfDay: editHalfDay,
                      reason: editReason.trim(),
                    },
                  },
                  {
                    onSuccess: () => {
                      setEditTarget(null)
                      toast.success("Leave request resubmitted.")
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }}
            >
              Resubmit Request
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Review Dialog */}
      <Dialog
        open={Boolean(reviewTarget)}
        onOpenChange={(open) => !open && setReviewTarget(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {reviewTarget?.decision === "APPROVED"
                ? "Approve Leave Request"
                : "Reject Leave Request"}
            </DialogTitle>
            <DialogDescription>
              {reviewTarget
                ? `${reviewTarget.item.employeeName} · ${reviewTarget.item.leaveTypeName} (${reviewTarget.item.requestedDays}d)`
                : ""}
            </DialogDescription>
          </DialogHeader>
          <div className="py-2">
            <Label>Remarks (Optional)</Label>
            <Textarea
              className="mt-1"
              value={reviewRemarks}
              onChange={(e) => setReviewRemarks(e.target.value)}
              placeholder="Add decision notes..."
            />
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setReviewTarget(null)}>
              Cancel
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
                          ? "Leave approval recorded."
                          : "Leave request rejected."
                      )
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }}
            >
              Confirm {reviewTarget?.decision === "APPROVED" ? "Approval" : "Rejection"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Detail & Approval Timeline Dialog */}
      <Dialog
        open={Boolean(detailId)}
        onOpenChange={(open) => !open && setDetailId("")}
      >
        <DialogContent className="max-w-lg">
          <DialogHeader>
            <DialogTitle>Leave Request Details</DialogTitle>
            <DialogDescription>
              Leave request timeline, revisions, and approval decisions.
            </DialogDescription>
          </DialogHeader>
          {detailQuery.isPending ? (
            <div className="py-6 text-center text-sm text-muted-foreground">
              Loading request details...
            </div>
          ) : detailQuery.data ? (
            <div className="flex flex-col gap-4 py-2 text-sm">
              <div className="grid grid-cols-2 gap-3 rounded-lg border p-3">
                <div>
                  <div className="text-xs text-muted-foreground">Employee</div>
                  <div className="font-medium">
                    {detailQuery.data.employeeName} (
                    {detailQuery.data.employeeCode})
                  </div>
                </div>
                <div>
                  <div className="text-xs text-muted-foreground">Status</div>
                  <StatusBadge status={detailQuery.data.requestStatus} />
                </div>
                <div>
                  <div className="text-xs text-muted-foreground">Period</div>
                  <div>
                    {formatDate(detailQuery.data.startDate, i18n.language)} –{" "}
                    {formatDate(detailQuery.data.endDate, i18n.language)} (
                    {detailQuery.data.requestedDays}d)
                  </div>
                </div>
                <div>
                  <div className="text-xs text-muted-foreground">
                    Source / Revisions
                  </div>
                  <div>
                    {detailQuery.data.source} · Rev{" "}
                    {detailQuery.data.revisionCount}
                  </div>
                </div>
                <div className="col-span-2">
                  <div className="text-xs text-muted-foreground">Reason</div>
                  <div>{detailQuery.data.reason}</div>
                </div>
              </div>

              <div>
                <div className="mb-2 text-xs font-semibold tracking-wide text-muted-foreground uppercase">
                  Approval History
                </div>
                {(detailQuery.data.approvals ?? []).length === 0 ? (
                  <p className="text-xs text-muted-foreground">
                    No approval decisions recorded yet.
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
                            Level {ap.approvalLevel} ·{" "}
                            {ap.approverName || "Reviewer"}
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
              Close
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Allocate Annual Balances Dialog */}
      <Dialog open={showAllocate} onOpenChange={setShowAllocate}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Allocate Leave Balances</DialogTitle>
            <DialogDescription>
              Initialize annual leave entitlements for all active employees or a
              specific employee.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>Balance Year</Label>
              <Input
                type="number"
                className="mt-1"
                value={allocYear}
                onChange={(e) => setAllocYear(e.target.value)}
              />
            </div>
            <div>
              <Label>Employee Scope</Label>
              <Select
                items={allocEmployeeItems}
                value={allocEmpId}
                onValueChange={(v) => setAllocEmpId(v ?? "all")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder="All Active Employees" />
                </SelectTrigger>
                <SelectContent>
                  {allocEmployeeItems.map((e) => (
                    <SelectItem key={e.value} value={e.value}>
                      {e.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div>
              <Label>Leave Type Scope</Label>
              <Select
                items={allocTypeItems}
                value={allocTypeId}
                onValueChange={(v) => setAllocTypeId(v ?? "all")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder="All Active Leave Types" />
                </SelectTrigger>
                <SelectContent>
                  {allocTypeItems.map((t) => (
                    <SelectItem key={t.value} value={t.value}>
                      {t.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowAllocate(false)}>
              Cancel
            </Button>
            <Button
              loading={allocateMut.isPending}
              onClick={() =>
                allocateMut.mutate(
                  {
                    balanceYear: Number(allocYear) || new Date().getFullYear(),
                    employeeId: allocEmpId === "all" ? null : allocEmpId,
                    leaveTypeId: allocTypeId === "all" ? null : allocTypeId,
                  },
                  {
                    onSuccess: (res) => {
                      setShowAllocate(false)
                      toast.success(
                        `Allocated balances for ${res.processedEmployees} employee(s) (${res.recordsAffected} records).`
                      )
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }
            >
              Allocate Now
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Adjust Balance Dialog */}
      <Dialog open={showAdjust} onOpenChange={setShowAdjust}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Adjust Leave Balance</DialogTitle>
            <DialogDescription>
              Add or deduct leave days with an audited reason.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>Employee</Label>
              <Select
                items={employeeItems}
                value={adjEmpId}
                onValueChange={(v) => setAdjEmpId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder="Select employee" />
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
              <Label>Leave Type</Label>
              <Select
                items={leaveTypeItems}
                value={adjTypeId}
                onValueChange={(v) => setAdjTypeId(v ?? "")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder="Select leave type" />
                </SelectTrigger>
                <SelectContent>
                  {leaveTypeItems.map((t) => (
                    <SelectItem key={t.value} value={t.value}>
                      {t.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <Label>Year</Label>
                <Input
                  type="number"
                  className="mt-1"
                  value={adjYear}
                  onChange={(e) => setAdjYear(e.target.value)}
                />
              </div>
              <div>
                <Label>Adjustment Days (+/-)</Label>
                <Input
                  type="number"
                  step="0.5"
                  className="mt-1"
                  value={adjDays}
                  onChange={(e) => setAdjDays(e.target.value)}
                />
              </div>
            </div>
            <div>
              <Label>Reason</Label>
              <Textarea
                className="mt-1"
                value={adjReason}
                onChange={(e) => setAdjReason(e.target.value)}
                placeholder="Carry-over, correction, or bonus leave..."
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowAdjust(false)}>
              Cancel
            </Button>
            <Button
              loading={adjustMut.isPending}
              disabled={!adjEmpId || !adjTypeId || !Number(adjDays) || !adjReason.trim()}
              onClick={() =>
                adjustMut.mutate(
                  {
                    employeeId: adjEmpId,
                    leaveTypeId: adjTypeId,
                    balanceYear: Number(adjYear) || new Date().getFullYear(),
                    adjustmentDays: Number(adjDays),
                    reason: adjReason.trim(),
                  },
                  {
                    onSuccess: () => {
                      setShowAdjust(false)
                      setAdjReason("")
                      toast.success("Leave balance adjusted.")
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }
            >
              Apply Adjustment
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Create / Edit Leave Type Dialog */}
      <Dialog open={showTypeDialog} onOpenChange={setShowTypeDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {editingType ? "Edit Leave Type" : "Create Leave Type"}
            </DialogTitle>
            <DialogDescription>
              Configure leave type quota and balance tracking.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            {!editingType && (
              <div>
                <Label>Code</Label>
                <Input
                  className="mt-1"
                  value={typeCode}
                  onChange={(e) => setTypeCode(e.target.value)}
                  placeholder="ANNUAL"
                />
              </div>
            )}
            <div>
              <Label>Name</Label>
              <Input
                className="mt-1"
                value={typeName}
                onChange={(e) => setTypeName(e.target.value)}
                placeholder="Annual Leave"
              />
            </div>
            <div>
              <Label>Annual Allowance (Days)</Label>
              <Input
                type="number"
                className="mt-1"
                value={typeAllowance}
                onChange={(e) => setTypeAllowance(e.target.value)}
              />
            </div>
            <div className="flex items-center justify-between pt-1">
              <Label>Paid Leave</Label>
              <Switch checked={typeIsPaid} onCheckedChange={setTypeIsPaid} />
            </div>
            <div className="flex items-center justify-between pt-1">
              <Label>Track Leave Balance</Label>
              <Switch
                checked={typeReqBalance}
                onCheckedChange={setTypeReqBalance}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowTypeDialog(false)}>
              Cancel
            </Button>
            <Button
              loading={createTypeMut.isPending || updateTypeMut.isPending}
              disabled={(!editingType && !typeCode.trim()) || !typeName.trim()}
              onClick={() => {
                if (editingType) {
                  updateTypeMut.mutate(
                    {
                      id: editingType.id,
                      input: {
                        name: typeName.trim(),
                        annualAllowance: Number(typeAllowance) || 0,
                        isPaid: typeIsPaid,
                        requiresBalance: typeReqBalance,
                      },
                    },
                    {
                      onSuccess: () => {
                        setShowTypeDialog(false)
                        toast.success("Leave type updated.")
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                } else {
                  createTypeMut.mutate(
                    {
                      code: typeCode.trim(),
                      name: typeName.trim(),
                      annualAllowance: Number(typeAllowance) || 0,
                      isPaid: typeIsPaid,
                      requiresBalance: typeReqBalance,
                    },
                    {
                      onSuccess: () => {
                        setShowTypeDialog(false)
                        toast.success("Leave type created.")
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                }
              }}
            >
              {editingType ? "Save Changes" : "Create Leave Type"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      {/* Configure Leave Rule & Approval Workflow Dialog */}
      <Dialog
        open={Boolean(ruleType)}
        onOpenChange={(open) => !open && setRuleType(null)}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Configure Leave Rule</DialogTitle>
            <DialogDescription>
              {ruleType ? `${ruleType.name} (${ruleType.code})` : ""}
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>Approval Workflow</Label>
              <Select
                items={workflowItems}
                value={ruleWorkflowId}
                onValueChange={(v) => setRuleWorkflowId(v ?? "none")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue placeholder="Select approval workflow" />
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
            <div>
              <Label>Accrual Type</Label>
              <Select
                items={[
                  { value: "ANNUAL_UPFRONT", label: "Annual Upfront" },
                  { value: "MONTHLY_ACCRUAL", label: "Monthly Accrual" },
                  { value: "NONE", label: "None" },
                ]}
                value={ruleAccrualType}
                onValueChange={(v) => setRuleAccrualType(v ?? "ANNUAL_UPFRONT")}
              >
                <SelectTrigger className="mt-1">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="ANNUAL_UPFRONT">Annual Upfront</SelectItem>
                  <SelectItem value="MONTHLY_ACCRUAL">
                    Monthly Accrual
                  </SelectItem>
                  <SelectItem value="NONE">None</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="grid grid-cols-3 gap-2">
              <div>
                <Label>Min Notice (d)</Label>
                <Input
                  type="number"
                  min={0}
                  className="mt-1"
                  value={ruleMinNotice}
                  onChange={(e) => setRuleMinNotice(e.target.value)}
                />
              </div>
              <div>
                <Label>Max Consec (d)</Label>
                <Input
                  type="number"
                  min={1}
                  className="mt-1"
                  placeholder="Unlimited"
                  value={ruleMaxConsec}
                  onChange={(e) => setRuleMaxConsec(e.target.value)}
                />
              </div>
              <div>
                <Label>Carry-Over (d)</Label>
                <Input
                  type="number"
                  min={0}
                  className="mt-1"
                  value={ruleCarryOver}
                  onChange={(e) => setRuleCarryOver(e.target.value)}
                />
              </div>
            </div>
            <div className="flex items-center justify-between pt-1">
              <Label>Allow Half-Day Requests</Label>
              <Switch checked={ruleHalfDay} onCheckedChange={setRuleHalfDay} />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setRuleType(null)}>
              Cancel
            </Button>
            <Button
              loading={updateRuleMut.isPending}
              onClick={() => {
                if (!ruleType) return
                updateRuleMut.mutate(
                  {
                    leaveTypeId: ruleType.id,
                    input: {
                      approvalWorkflowId:
                        ruleWorkflowId === "none" ? "" : ruleWorkflowId,
                      accrualType: ruleAccrualType,
                      minNoticeDays: Number(ruleMinNotice) || 0,
                      maxConsecutiveDays: ruleMaxConsec
                        ? Number(ruleMaxConsec)
                        : null,
                      allowHalfDay: ruleHalfDay,
                      carryOverLimit: Number(ruleCarryOver) || 0,
                    },
                  },
                  {
                    onSuccess: () => {
                      setRuleType(null)
                      toast.success("Leave rule saved.")
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }}
            >
              Save Rule
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </MotionStack>
  )
}
