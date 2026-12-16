import { useMemo, useState } from "react"
import {
  PencilIcon,
  PlusIcon,
  PowerIcon,
  Settings2Icon,
  SparklesIcon,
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
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import { LeaveRuleDialog } from "@/features/leave/components/leave-rule-dialog"
import { LeaveTypeDialog } from "@/features/leave/components/leave-type-dialog"
import { usePermissions } from "@/shared/hooks/use-permissions"
import {
  useDeleteLeaveTypeMutation,
  useLeaveRulesQuery,
  useLeaveTypesPageQuery,
  useSeedDefaultLeaveTypesMutation,
  useUpdateLeaveTypeMutation,
} from "@/shared/queries/leave.query"
import { useWorkflowsQuery } from "@/shared/queries/workflow.query"
import type { LeaveRule, LeaveType } from "@/shared/services/leave.service"
import { toast } from "@/shared/stores/toast.store"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

const typeCol = createDataTableColumns<LeaveType>()

export function LeaveTypesPage() {
  const { t } = useTranslation("leave")
  const { t: tCommon } = useTranslation("common")
  const [searchParams, setSearchParams] = useSearchParams()

  const q = searchParams.get("q") ?? ""
  const status = searchParams.get("status") ?? undefined
  const paidFilter = searchParams.get("isPaid") ?? undefined
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const isPaidParam =
    paidFilter === "paid" ? true : paidFilter === "unpaid" ? false : undefined

  const { can } = usePermissions()
  const canManage = can("org.leave.manage")

  const typesQuery = useLeaveTypesPageQuery({
    page,
    pageSize,
    status,
    isPaid: isPaidParam,
    q: q || undefined,
  })
  const rulesQuery = useLeaveRulesQuery()
  const workflowsQuery = useWorkflowsQuery({ moduleType: "LEAVE", pageSize: 100 })

  const seedMut = useSeedDefaultLeaveTypesMutation()
  const updateMut = useUpdateLeaveTypeMutation()
  const deleteMut = useDeleteLeaveTypeMutation()

  const [showTypeDialog, setShowTypeDialog] = useState(false)
  const [editingType, setEditingType] = useState<LeaveType | null>(null)
  const [ruleType, setRuleType] = useState<LeaveType | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<LeaveType | null>(null)

  const workflows = useMemo(
    () => workflowsQuery.data?.items ?? [],
    [workflowsQuery.data]
  )
  const workflowItems = useMemo(
    () => [
      { value: "none", label: t("rules.form.default_single_step") },
      ...workflows.map((w) => ({
        value: w.id,
        label: t("rules.form.workflow_option", {
          name: w.workflowName,
          count: w.steps?.length ?? 0,
        }),
      })),
    ],
    [workflows, t]
  )

  const workflowNameById = useMemo(() => {
    const map = new Map<string, string>()
    for (const w of workflows) {
      map.set(w.id, w.workflowName)
    }
    return map
  }, [workflows])

  const rulesByType = useMemo(() => {
    const map = new Map<string, LeaveRule>()
    for (const r of rulesQuery.data?.items ?? []) {
      map.set(r.leaveTypeId, r)
    }
    return map
  }, [rulesQuery.data?.items])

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

  function handleSeedDefaults() {
    seedMut.mutate(undefined, {
      onSuccess: (res) => {
        if (res.createdCount > 0) {
          toast.success(t("types.toast.seeded", { count: res.createdCount }))
        } else {
          toast.success(t("types.toast.already_seeded"))
        }
      },
      onError: (err) => notifyApiError(err),
    })
  }

  function handleToggleStatus(lt: LeaveType) {
    const nextStatus = lt.status === "ACTIVE" ? "INACTIVE" : "ACTIVE"
    updateMut.mutate(
      { id: lt.id, input: { status: nextStatus } },
      {
        onSuccess: () =>
          toast.success(
            nextStatus === "ACTIVE"
              ? t("types.toast.activated")
              : t("types.toast.deactivated")
          ),
        onError: (err) => notifyApiError(err),
      }
    )
  }

  const columns = typeCol.columns([
    typeCol.accessor("code", {
      header: t("types.columns.code"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-mono text-xs font-semibold">{getValue()}</span>
      ),
    }),
    typeCol.accessor("name", {
      header: t("types.columns.name"),
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex flex-col">
          <span className="font-medium text-foreground">{row.original.name}</span>
          {row.original.description && (
            <span className="line-clamp-1 max-w-[260px] text-caption text-muted-foreground">
              {row.original.description}
            </span>
          )}
        </div>
      ),
    }),
    typeCol.accessor("annualAllowance", {
      header: t("types.columns.allowance"),
      enableSorting: false,
      cell: ({ row }) =>
        row.original.requiresBalance
          ? t("types.allowance_days", { count: row.original.annualAllowance })
          : t("types.untracked"),
    }),
    typeCol.accessor("isPaid", {
      header: t("types.columns.compensation"),
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex flex-wrap items-center gap-1.5">
          <Badge variant={row.original.isPaid ? "secondary" : "outline"}>
            {row.original.isPaid ? t("types.paid") : t("types.unpaid")}
          </Badge>
          <Badge variant="outline">
            {row.original.requiresBalance
              ? t("types.tracked")
              : t("types.no_balance")}
          </Badge>
        </div>
      ),
    }),
    typeCol.display({
      id: "policy",
      header: t("types.columns.policy"),
      enableSorting: false,
      cell: ({ row }) => {
        const rule = rulesByType.get(row.original.id)
        if (!rule) {
          return <span className="text-caption text-muted-foreground">—</span>
        }
        const wfName = rule.approvalWorkflowId
          ? workflowNameById.get(rule.approvalWorkflowId)
          : undefined
        return (
          <div className="flex flex-col gap-0.5 text-caption text-muted-foreground">
            <span className="text-foreground">
              {t(`rules.accrual.${rule.accrualType}`, {
                defaultValue: rule.accrualType,
              })}
              {rule.minNoticeDays > 0
                ? ` · ${t("types.notice_short", { count: rule.minNoticeDays })}`
                : ""}
              {rule.carryOverLimit > 0
                ? ` · ${t("types.carry_short", { count: rule.carryOverLimit })}`
                : ""}
            </span>
            <span>
              {wfName || t("rules.form.default_single_step")}
              {rule.allowHalfDay ? ` · ${t("types.half_day_ok")}` : ""}
            </span>
          </div>
        )
      },
    }),
    typeCol.accessor("status", {
      header: t("types.columns.status"),
      enableSorting: false,
      cell: ({ getValue }) => <StatusBadge status={getValue()} />,
    }),
    typeCol.display({
      id: "actions",
      header: t("types.columns.actions"),
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) =>
        canManage ? (
          <div className="flex items-center justify-end gap-1">
            <Button
              size="icon-sm"
              variant="outline"
              title={t("types.actions.configure_rule")}
              onClick={() => setRuleType(row.original)}
            >
              <Settings2Icon className="size-4" />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              title={t("types.actions.edit")}
              onClick={() => {
                setEditingType(row.original)
                setShowTypeDialog(true)
              }}
            >
              <PencilIcon className="size-4" />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              title={
                row.original.status === "ACTIVE"
                  ? t("types.actions.deactivate")
                  : t("types.actions.activate")
              }
              disabled={updateMut.isPending}
              onClick={() => handleToggleStatus(row.original)}
            >
              <PowerIcon className="size-4" />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              title={t("types.actions.delete")}
              onClick={() => setDeleteTarget(row.original)}
            >
              <Trash2Icon className="size-4 text-destructive" />
            </Button>
          </div>
        ) : (
          "—"
        ),
    }),
  ])

  const items = typesQuery.data?.items ?? []

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-6">
      <PageHeader
        title={t("types.title")}
        description={t("types.subtitle")}
        actions={
          canManage ? (
            <div className="flex flex-wrap items-center gap-2">
              <Button
                type="button"
                variant="outline"
                loading={seedMut.isPending}
                onClick={handleSeedDefaults}
              >
                <SparklesIcon className="size-4" />
                {t("types.actions.load_defaults")}
              </Button>
              <Button
                type="button"
                onClick={() => {
                  setEditingType(null)
                  setShowTypeDialog(true)
                }}
              >
                <PlusIcon className="size-4" />
                {t("types.actions.create")}
              </Button>
            </div>
          ) : undefined
        }
      />

      <ListCard
        toolbar={
          <FilterBar
            hasFilters={Boolean(q || status || paidFilter)}
            onReset={() => setSearchParams(new URLSearchParams())}
          >
            <SearchBox
              value={q}
              onValueChange={(val) => updateParam("q", val)}
              placeholder={t("types.filters.search_placeholder")}
              className="w-64"
            />
            <FilterSelect
              items={[
                { value: "all", label: t("types.filters.all_status") },
                { value: "ACTIVE", label: tCommon("status.ACTIVE") },
                { value: "INACTIVE", label: tCommon("status.INACTIVE") },
              ]}
              value={status ?? "all"}
              label={t("types.filters.all_status")}
              onValueChange={(val) => updateParam("status", val)}
              className="w-40"
            />
            <FilterSelect
              items={[
                { value: "all", label: t("types.filters.all_paid") },
                { value: "paid", label: t("types.paid") },
                { value: "unpaid", label: t("types.unpaid") },
              ]}
              value={paidFilter ?? "all"}
              label={t("types.filters.all_paid")}
              onValueChange={(val) => updateParam("isPaid", val)}
              className="w-40"
            />
          </FilterBar>
        }
        footer={
          <Pagination
            meta={typesQuery.data?.meta}
            isDisabled={typesQuery.isPending}
          />
        }
      >
        {typesQuery.isPending ? (
          <TableSkeleton columns={7} />
        ) : items.length === 0 ? (
          <PageEmptyState
            title={t("types.empty.title")}
            description={t("types.empty.description")}
            action={
              canManage ? (
                <div className="flex flex-wrap items-center justify-center gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    loading={seedMut.isPending}
                    onClick={handleSeedDefaults}
                  >
                    <SparklesIcon className="size-4" />
                    {t("types.actions.load_defaults")}
                  </Button>
                  <Button
                    type="button"
                    onClick={() => {
                      setEditingType(null)
                      setShowTypeDialog(true)
                    }}
                  >
                    <PlusIcon className="size-4" />
                    {t("types.actions.create")}
                  </Button>
                </div>
              ) : undefined
            }
          />
        ) : (
          <DataTable
            tableId="leave-types-directory"
            columns={columns}
            data={items}
            getRowId={(lt) => lt.id}
            label={t("types.title")}
          />
        )}
      </ListCard>

      <LeaveTypeDialog
        open={showTypeDialog}
        editingType={editingType}
        workflowItems={workflowItems}
        onOpenChange={(open) => {
          setShowTypeDialog(open)
          if (!open) setEditingType(null)
        }}
      />

      <LeaveRuleDialog
        leaveType={ruleType}
        existingRule={ruleType ? rulesByType.get(ruleType.id) : undefined}
        workflowItems={workflowItems}
        onClose={() => setRuleType(null)}
      />

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title={t("types.delete_dialog.title")}
        description={t("types.delete_dialog.description", {
          name: deleteTarget?.name ?? "",
          code: deleteTarget?.code ?? "",
        })}
        confirmLabel={tCommon("actions.delete")}
        confirmVariant="destructive"
        illustration="trash"
        isPending={deleteMut.isPending}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null)
        }}
        onConfirm={() => {
          if (!deleteTarget) return
          deleteMut.mutate(deleteTarget.id, {
            onSuccess: () => {
              setDeleteTarget(null)
              toast.success(t("types.toast.deleted"))
            },
            onError: (err) => notifyApiError(err),
          })
        }}
      />
    </MotionStack>
  )
}
