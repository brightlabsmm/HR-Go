import type { SortingState } from "@tanstack/react-table"
import { useTranslation } from "react-i18next"

import {
  createDataTableColumns,
  DataTable,
} from "@/components/common/data-table"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { TableSkeleton } from "@/components/common/table-skeleton"
import { ToneBadge, type BadgeTone } from "@/components/common/tone-badge"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Button } from "@/components/ui/button"
import type { ColumnDialogApply } from "@/shared/hooks/use-list-table-params"
import { SELECT_FILTER_OPS, type ColumnFilterValue } from "@/util/column-filter"
import { formatDate, formatTime } from "@/util/format-date"
import { getInitials } from "@/util/initials"

import type { AttendanceCorrection } from "@/shared/services/attendance.service"

const correctionCol = createDataTableColumns<AttendanceCorrection>()

function correctionStatusTone(status: string): BadgeTone {
  switch (status.toUpperCase()) {
    case "APPROVED":
      return "success"
    case "REJECTED":
      return "destructive"
    case "PENDING":
      return "warning"
    default:
      return "neutral"
  }
}

interface FilterOption {
  value: string
  label: string
}

interface AttendanceCorrectionsTableProps {
  data: AttendanceCorrection[]
  isPending: boolean
  canApprove: boolean
  statusOptions: FilterOption[]
  sorting: SortingState
  onSortingChange: (sorting: SortingState) => void
  columnFilters: ColumnFilterValue[]
  onColumnDialogApply: (update: ColumnDialogApply) => void
  onReview: (correction: AttendanceCorrection) => void
}

export function AttendanceCorrectionsTable({
  data,
  isPending,
  canApprove,
  statusOptions,
  sorting,
  onSortingChange,
  columnFilters,
  onColumnDialogApply,
  onReview,
}: AttendanceCorrectionsTableProps) {
  const { t, i18n } = useTranslation("attendance")

  const columns = correctionCol.columns([
    correctionCol.accessor("employeeName", {
      id: "employeeName",
      header: t("corrections.columns.employee"),
      enableSorting: true,
      meta: {
        filter: {
          field: "employeeName",
          valueType: "text",
          defaultOp: "ilike",
        },
      },
      cell: ({ row }) => {
        const name = row.original.employeeName || row.original.employeeId
        const code = row.original.employeeCode || "—"
        return (
          <div className="flex items-center gap-2">
            <Avatar className="size-7">
              <AvatarFallback className="text-[10px] font-semibold">
                {getInitials(name)}
              </AvatarFallback>
            </Avatar>
            <div className="flex flex-col">
              <span className="font-medium text-foreground">{name}</span>
              <span className="font-mono text-caption text-muted-foreground">
                {code}
              </span>
            </div>
          </div>
        )
      },
    }),
    correctionCol.accessor("attendanceDate", {
      id: "date",
      header: t("corrections.columns.date"),
      enableSorting: true,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    correctionCol.accessor("requestedCheckIn", {
      header: t("corrections.columns.requested_in"),
      enableSorting: false,
      cell: ({ getValue }) => {
        const val = getValue()
        return val ? formatTime(val, i18n.language) : "—"
      },
    }),
    correctionCol.accessor("requestedCheckOut", {
      header: t("corrections.columns.requested_out"),
      enableSorting: false,
      cell: ({ getValue }) => {
        const val = getValue()
        return val ? formatTime(val, i18n.language) : "—"
      },
    }),
    correctionCol.accessor("reason", {
      id: "reason",
      header: t("corrections.columns.reason"),
      enableSorting: false,
      meta: {
        filter: {
          field: "reason",
          valueType: "text",
          defaultOp: "ilike",
        },
      },
      cell: ({ getValue }) => (
        <span
          className="block max-w-[200px] truncate text-small-2 text-foreground"
          title={getValue()}
        >
          {getValue()}
        </span>
      ),
    }),
    correctionCol.accessor("requestStatus", {
      id: "status",
      header: t("corrections.columns.status"),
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
      cell: ({ row }) => {
        const val = row.original.requestStatus
        const total = row.original.totalSteps ?? 1
        const current = row.original.currentStepOrder ?? 1
        return (
          <div className="flex items-center gap-1.5">
            <ToneBadge tone={correctionStatusTone(val)} dot>
              {t(`correction_status.${val}`, { defaultValue: val })}
            </ToneBadge>
            {total > 1 && val === "PENDING" && (
              <span className="rounded bg-subtle px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground">
                {t("corrections.workflow_step", { current, total })}
              </span>
            )}
          </div>
        )
      },
    }),
    correctionCol.display({
      id: "actions",
      header: t("columns.actions"),
      enableSorting: false,
      enableHiding: false,
      meta: { align: "end" },
      cell: ({ row }) => {
        if (row.original.requestStatus !== "PENDING" || !canApprove) {
          return (
            <span className="text-caption text-muted-foreground">
              {row.original.reviewerName || "—"}
            </span>
          )
        }
        return (
          <Button
            size="sm"
            variant="outline"
            onClick={() => onReview(row.original)}
          >
            {t("corrections.review")}
          </Button>
        )
      },
    }),
  ])

  if (isPending) {
    return <TableSkeleton columns={7} />
  }

  if (data.length === 0) {
    return (
      <PageEmptyState
        title={t("corrections.empty_title")}
        description={t("corrections.empty_description")}
      />
    )
  }

  return (
    <DataTable
      tableId="attendance-corrections"
      columns={columns}
      data={data}
      getRowId={(c) => c.id}
      label={t("corrections.title")}
      sorting={sorting}
      onSortingChange={onSortingChange}
      columnFilters={columnFilters}
      onColumnDialogApply={onColumnDialogApply}
    />
  )
}
