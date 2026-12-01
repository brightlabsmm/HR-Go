import { useState } from "react"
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
import { ListCard } from "@/components/common/list-card"
import { MotionStack } from "@/components/common/motion-stack"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { PageHeader } from "@/components/common/page-header"
import { Pagination } from "@/components/common/pagination"
import { SearchBox } from "@/components/common/search-box"
import { StatusBadge } from "@/components/common/status-badge"
import { TableSkeleton } from "@/components/common/table-skeleton"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import { useListTableParams } from "@/shared/hooks/use-list-table-params"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useBranchesQuery } from "@/shared/queries/branch.query"
import { useDepartmentsQuery } from "@/shared/queries/department.query"
import {
  useDeleteEmployeeMutation,
  useEmployeesQuery,
} from "@/shared/queries/employee.query"
import { usePositionsQuery } from "@/shared/queries/position.query"
import { useRolesQuery } from "@/shared/queries/role.query"
import { toast } from "@/shared/stores/toast.store"
import { SELECT_FILTER_OPS } from "@/util/column-filter"
import { formatDate } from "@/util/format-date"
import { getInitials } from "@/util/initials"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

import type { Employee } from "@/shared/services/employee.service"

const column = createDataTableColumns<Employee>()
const SEARCH_PARAM = "search"

export function EmployeeListPage() {
  const { t, i18n } = useTranslation("employees")
  const { t: tCommon } = useTranslation("common")
  const navigate = useNavigate()
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canCreate = can("org.employee.create")
  const canUpdate = can("org.employee.update")
  const canDelete = can("org.employee.delete")

  const {
    sorting,
    setSorting,
    filters,
    applyColumnDialog,
    hasFilters: hasColumnFilters,
    listSortParams,
    listFilterParams,
  } = useListTableParams()

  const search = searchParams.get(SEARCH_PARAM) ?? ""
  const hasFilters = Boolean(search || hasColumnFilters)
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const limit = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const employeesQuery = useEmployeesQuery({
    page,
    limit,
    search: search || undefined,
    ...listSortParams,
    ...listFilterParams,
  })

  const branchesQuery = useBranchesQuery({ limit: 100 })
  const departmentsQuery = useDepartmentsQuery({ limit: 100 })
  const positionsQuery = usePositionsQuery({ limit: 100 })
  const rolesQuery = useRolesQuery()
  const deleteMutation = useDeleteEmployeeMutation()

  const [target, setTarget] = useState<Employee | null>(null)
  const rows = employeesQuery.data?.items ?? []
  const total = employeesQuery.data?.meta.totalItems ?? 0
  const isUnfilteredEmpty = employeesQuery.isSuccess && !hasFilters && total === 0

  function setSearch(value: string) {
    const next = new URLSearchParams(searchParams)
    if (!value) {
      next.delete(SEARCH_PARAM)
    } else {
      next.set(SEARCH_PARAM, value)
    }
    next.delete(PAGE_PARAM)
    setSearchParams(next)
  }

  function resetFilters() {
    const next = new URLSearchParams()
    const limitValue = searchParams.get(PAGE_SIZE_PARAM)
    if (limitValue) {
      next.set(PAGE_SIZE_PARAM, limitValue)
    }
    setSearchParams(next)
  }

  const statusOptions = [
    { value: "ACTIVE", label: t("status.ACTIVE") },
    { value: "PROBATION", label: t("status.PROBATION") },
    { value: "SUSPENDED", label: t("status.SUSPENDED") },
    { value: "TERMINATED", label: t("status.TERMINATED") },
    { value: "RESIGNED", label: t("status.RESIGNED") },
  ]

  const branchOptions = (branchesQuery.data?.items ?? []).map((b) => ({
    value: b.id,
    label: b.branchName,
  }))

  const departmentOptions = (departmentsQuery.data?.items ?? []).map((d) => ({
    value: d.id,
    label: d.departmentName,
  }))

  const positionOptions = (positionsQuery.data?.items ?? []).map((p) => ({
    value: p.id,
    label: p.positionName,
  }))

  const roleOptions = (rolesQuery.data ?? []).map((r) => ({
    value: r.id,
    label: r.roleName,
  }))

  const columns = column.columns([
    column.accessor("fullName", {
      id: "name",
      header: t("columns.name"),
      enableSorting: true,
      meta: {
        filter: {
          field: "name",
          valueType: "text",
          defaultOp: "ilike",
        },
      },
      cell: ({ row }) => (
        <div className="flex items-center gap-3">
          <Avatar className="size-8">
            <AvatarFallback className="text-caption font-semibold">
              {getInitials(row.original.firstName, row.original.lastName)}
            </AvatarFallback>
          </Avatar>
          <div className="flex flex-col">
            <span className="font-medium text-foreground">
              {row.original.fullName}
            </span>
            {row.original.email && (
              <span className="text-small-2 text-muted-foreground">
                {row.original.email}
              </span>
            )}
          </div>
        </div>
      ),
    }),
    column.accessor("employeeCode", {
      id: "code",
      header: t("columns.code"),
      enableSorting: true,
      meta: {
        filter: {
          field: "code",
          valueType: "text",
          defaultOp: "ilike",
        },
      },
      cell: ({ getValue }) => (
        <span className="font-mono text-small-2 text-muted-foreground">
          {getValue()}
        </span>
      ),
    }),
    column.accessor("branchName", {
      id: "branchId",
      header: t("columns.branch"),
      enableSorting: false,
      meta: {
        filter: {
          field: "branchId",
          valueType: "select",
          ops: SELECT_FILTER_OPS,
          defaultOp: "eq",
          options: branchOptions,
        },
      },
      cell: ({ getValue }) => getValue() || "—",
    }),
    column.accessor("departmentName", {
      id: "departmentId",
      header: t("columns.department"),
      enableSorting: false,
      meta: {
        filter: {
          field: "departmentId",
          valueType: "select",
          ops: SELECT_FILTER_OPS,
          defaultOp: "eq",
          options: departmentOptions,
        },
      },
      cell: ({ getValue }) => getValue() || "—",
    }),
    column.accessor("positionTitle", {
      id: "positionId",
      header: t("columns.position"),
      enableSorting: false,
      meta: {
        filter: {
          field: "positionId",
          valueType: "select",
          ops: SELECT_FILTER_OPS,
          defaultOp: "eq",
          options: positionOptions,
        },
      },
      cell: ({ getValue }) => getValue() || "—",
    }),
    column.accessor("roleName", {
      id: "roleId",
      header: t("columns.role"),
      enableSorting: false,
      meta: {
        filter: {
          field: "roleId",
          valueType: "select",
          ops: SELECT_FILTER_OPS,
          defaultOp: "eq",
          options: roleOptions,
        },
      },
      cell: ({ getValue }) => getValue() || "—",
    }),
    column.accessor("employmentStatus", {
      id: "status",
      header: t("columns.status"),
      enableSorting: true,
      meta: {
        filter: {
          field: "status",
          valueType: "select",
          ops: SELECT_FILTER_OPS,
          defaultOp: "eq",
          options: statusOptions,
        },
      },
      cell: ({ getValue }) => <StatusBadge status={getValue()} />,
    }),
    column.accessor("dateOfJoining", {
      id: "dateOfJoining",
      header: t("columns.joined"),
      enableSorting: true,
      cell: ({ getValue }) => {
        const val = getValue()
        return val ? formatDate(val, i18n.language) : "—"
      },
    }),
    ...(canUpdate || canDelete
      ? [
          column.display({
            id: "actions",
            header: t("columns.actions"),
            enableSorting: false,
            enableHiding: false,
            meta: { align: "end" },
            cell: ({ row }) => (
              <DataTableActions
                onEdit={
                  canUpdate
                    ? () => void navigate(`/employees/${row.original.id}/edit`)
                    : undefined
                }
                onDelete={
                  canDelete
                    ? () => window.setTimeout(() => setTarget(row.original), 0)
                    : undefined
                }
              />
            ),
          }),
        ]
      : []),
  ])

  const addButton = canCreate ? (
    <Button type="button" onClick={() => void navigate("/employees/new")}>
      <PlusIcon className="size-4" />
      {t("add")}
    </Button>
  ) : null

  function renderBody() {
    if (employeesQuery.isPending) {
      return <TableSkeleton columns={9} />
    }

    if (isUnfilteredEmpty) {
      return (
        <PageEmptyState
          title={t("empty.title")}
          description={t("empty.description")}
          action={addButton}
        />
      )
    }

    if (rows.length === 0) {
      return (
        <PageEmptyState
          variant="no-results"
          title={tCommon("states.no_results_title")}
          description={tCommon("states.no_results_description")}
          action={
            <Button type="button" variant="outline" onClick={resetFilters}>
              {tCommon("actions.reset_filters")}
            </Button>
          }
        />
      )
    }

    return (
      <DataTable
        tableId="employees"
        columns={columns}
        data={rows}
        getRowId={(employee) => employee.id}
        label={t("title")}
        sorting={sorting}
        onSortingChange={setSorting}
        columnFilters={filters}
        onColumnDialogApply={applyColumnDialog}
        onRowClick={(employee) => void navigate(`/employees/${employee.id}`)}
      />
    )
  }

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-8">
      <PageHeader
        title={t("title")}
        description={t("subtitle")}
        actions={addButton}
      />
      <ListCard
        toolbar={
          <FilterBar hasFilters={hasFilters} onReset={resetFilters}>
            <SearchBox
              value={search}
              onValueChange={setSearch}
              placeholder={t("search_placeholder")}
              className="w-[22rem] max-w-full shrink-0"
            />
            <span className="text-small-2 text-muted-foreground">
              {tCommon("table.filter_hint")}
            </span>
          </FilterBar>
        }
        footer={
          isUnfilteredEmpty ? null : (
            <Pagination
              meta={employeesQuery.data?.meta}
              isDisabled={employeesQuery.isPending && !employeesQuery.data}
            />
          )
        }
      >
        {renderBody()}
      </ListCard>
      <ConfirmDialog
        open={target !== null}
        title={t("delete.title", { name: target?.fullName ?? "" })}
        description={t("delete.description", {
          name: target?.fullName ?? "",
        })}
        confirmLabel={t("delete.confirm")}
        confirmVariant="destructive"
        isPending={deleteMutation.isPending}
        onOpenChange={(open) => {
          if (!open) {
            setTarget(null)
          }
        }}
        onConfirm={() => {
          if (!target) return
          deleteMutation.mutate(target.id, {
            onSuccess: () => {
              setTarget(null)
              toast.success(t("delete.success"))
            },
            onError: (err) => {
              setTarget(null)
              notifyApiError(err)
            },
          })
        }}
      />
    </MotionStack>
  )
}
