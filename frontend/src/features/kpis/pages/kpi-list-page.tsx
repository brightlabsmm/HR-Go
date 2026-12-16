import { useMemo, useState } from "react"
import { PlusIcon } from "lucide-react"
import { useTranslation } from "react-i18next"
import { useNavigate, useSearchParams } from "react-router"

import { notifyApiError } from "@/app/api/feedback"
import { ConfirmDialog } from "@/components/common/confirm-dialog"
import {
  createDataTableColumns,
  DataTable,
  DataTableActions,
} from "@/components/common/data-table"
import { FilterBar } from "@/components/common/filter-bar"
import { FilterSelect } from "@/components/common/filter-select"
import { ListCard } from "@/components/common/list-card"
import { MotionStack } from "@/components/common/motion-stack"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { PageHeader } from "@/components/common/page-header"
import { Pagination } from "@/components/common/pagination"
import { SearchBox } from "@/components/common/search-box"
import { TableSkeleton } from "@/components/common/table-skeleton"
import { ToneBadge } from "@/components/common/tone-badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useEmployeesQuery } from "@/shared/queries/employee.query"
import {
  useDeleteKPIMutation,
  useKPIsQuery,
} from "@/shared/queries/kpi.query"
import type { KPIRecord } from "@/shared/services/kpi.service"
import { toast } from "@/shared/stores/toast.store"
import { formatDate } from "@/util/format-date"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

const col = createDataTableColumns<KPIRecord>()

function scoreTone(score: number) {
  if (score >= 85) return "success" as const
  if (score >= 70) return "info" as const
  if (score >= 50) return "warning" as const
  return "destructive" as const
}

export function KPIListPage() {
  const { t, i18n } = useTranslation("kpis")
  const { t: tCommon } = useTranslation("common")
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canManage = can("org.kpi.manage")

  const employeeId = searchParams.get("employeeId") ?? undefined
  const from = searchParams.get("from") ?? ""
  const to = searchParams.get("to") ?? ""
  const q = searchParams.get("q") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const kpisQuery = useKPIsQuery({
    page,
    pageSize,
    employeeId,
    from: from || undefined,
    to: to || undefined,
    q: q || undefined,
  })
  const employeesQuery = useEmployeesQuery({ page: 1, limit: 100 })
  const deleteMut = useDeleteKPIMutation()
  const [deleteTarget, setDeleteTarget] = useState<KPIRecord | null>(null)

  const employeeItems = useMemo(
    () =>
      (employeesQuery.data?.items ?? []).map((e) => ({
        value: e.id,
        label: `${e.firstName} ${e.lastName} (${e.employeeCode})`,
      })),
    [employeesQuery.data]
  )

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

  const columns = col.columns([
    col.accessor("employeeName", {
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
    col.accessor("kpiName", {
      header: t("columns.metric"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-medium text-foreground">{getValue()}</span>
      ),
    }),
    col.accessor("score", {
      header: t("columns.score"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <ToneBadge tone={scoreTone(getValue())}>{String(getValue())}</ToneBadge>
      ),
    }),
    col.accessor("evaluationDate", {
      header: t("columns.evaluation_date"),
      enableSorting: false,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    col.accessor("evaluatedByName", {
      header: t("columns.evaluator"),
      enableSorting: false,
      cell: ({ getValue }) => getValue() || "—",
    }),
    col.accessor("notes", {
      header: t("columns.notes"),
      enableSorting: false,
      cell: ({ getValue }) => getValue() || "—",
    }),
    col.display({
      id: "actions",
      header: t("columns.actions"),
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) =>
        canManage ? (
          <DataTableActions
            onEdit={() => void navigate(`/kpis/${row.original.id}/edit`)}
            onDelete={() => setDeleteTarget(row.original)}
          />
        ) : (
          "—"
        ),
    }),
  ])

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-6">
      <PageHeader
        title={t("title")}
        description={t("description")}
        actions={
          canManage ? (
            <Button type="button" onClick={() => void navigate("/kpis/new")}>
              <PlusIcon className="size-4" />
              {t("actions.record")}
            </Button>
          ) : null
        }
      />

      <ListCard
        toolbar={
          <FilterBar
            hasFilters={Boolean(employeeId || from || to || q)}
            onReset={() => setSearchParams(new URLSearchParams())}
          >
            <SearchBox
              value={q}
              onValueChange={(val) => updateParam("q", val)}
              placeholder={t("filters.search_placeholder")}
              className="w-64"
            />
            <FilterSelect
              items={[
                { value: "all", label: t("filters.all_employees") },
                ...employeeItems,
              ]}
              value={employeeId ?? "all"}
              label={t("filters.all_employees")}
              onValueChange={(val) => updateParam("employeeId", val)}
              className="w-56"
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
            meta={kpisQuery.data?.meta}
            isDisabled={kpisQuery.isPending}
          />
        }
      >
        {kpisQuery.isPending ? (
          <TableSkeleton columns={7} />
        ) : (kpisQuery.data?.items ?? []).length === 0 ? (
          <PageEmptyState
            title={t("empty.title")}
            description={t("empty.description")}
          />
        ) : (
          <DataTable
            tableId="kpi-records"
            columns={columns}
            data={kpisQuery.data?.items ?? []}
            getRowId={(r) => r.id}
            label={t("title")}
            onRowClick={(r) => void navigate(`/kpis/${r.id}`)}
          />
        )}
      </ListCard>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title={t("delete_dialog.title")}
        description={
          deleteTarget
            ? t("delete_dialog.description_item", {
                name: deleteTarget.kpiName,
                employee: deleteTarget.employeeName || deleteTarget.employeeId,
              })
            : ""
        }
        confirmLabel={tCommon("actions.delete")}
        confirmVariant="destructive"
        isPending={deleteMut.isPending}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null)
        }}
        onConfirm={() => {
          if (!deleteTarget) return
          deleteMut.mutate(deleteTarget.id, {
            onSuccess: () => {
              toast.success(t("toast.deleted"))
              setDeleteTarget(null)
            },
            onError: (err) => notifyApiError(err),
          })
        }}
      />
    </MotionStack>
  )
}
