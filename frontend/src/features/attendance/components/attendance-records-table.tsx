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
import { Badge } from "@/components/ui/badge"
import type { ColumnDialogApply } from "@/shared/hooks/use-list-table-params"
import { SELECT_FILTER_OPS, type ColumnFilterValue } from "@/util/column-filter"
import { formatDate, formatTime } from "@/util/format-date"
import { getInitials } from "@/util/initials"

import type { AttendanceRecord } from "@/shared/services/attendance.service"

const recordCol = createDataTableColumns<AttendanceRecord>()

function attendanceStatusTone(status: string): BadgeTone {
  switch (status.toUpperCase()) {
    case "PRESENT":
      return "success"
    case "LATE":
      return "warning"
    case "HALF_DAY":
    case "EARLY_LEAVE":
      return "info"
    case "ABSENT":
      return "destructive"
    case "ON_LEAVE":
      return "brand"
    default:
      return "neutral"
  }
}

interface FilterOption {
  value: string
  label: string
}

interface AttendanceRecordsTableProps {
  data: AttendanceRecord[]
  isPending: boolean
  shiftOptions: FilterOption[]
  statusOptions: FilterOption[]
  sorting: SortingState
  onSortingChange: (sorting: SortingState) => void
  columnFilters: ColumnFilterValue[]
  onColumnDialogApply: (update: ColumnDialogApply) => void
}

export function AttendanceRecordsTable({
  data,
  isPending,
  shiftOptions,
  statusOptions,
  sorting,
  onSortingChange,
  columnFilters,
  onColumnDialogApply,
}: AttendanceRecordsTableProps) {
  const { t, i18n } = useTranslation("attendance")

  const columns = recordCol.columns([
    recordCol.accessor("employeeName", {
      id: "employeeName",
      header: t("columns.employee"),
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
          <div className="flex items-center gap-3">
            <Avatar className="size-8">
              <AvatarFallback className="text-caption font-semibold">
                {getInitials(name)}
              </AvatarFallback>
            </Avatar>
            <div className="flex flex-col">
              <span className="font-medium text-foreground">{name}</span>
              <span className="font-mono text-small-2 text-muted-foreground">
                {code}
              </span>
            </div>
          </div>
        )
      },
    }),
    recordCol.accessor("attendanceDate", {
      id: "date",
      header: t("columns.date"),
      enableSorting: true,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    recordCol.accessor("shiftName", {
      id: "shiftId",
      header: t("columns.shift"),
      enableSorting: false,
      meta: {
        filter: {
          field: "shiftId",
          valueType: "select",
          ops: SELECT_FILTER_OPS,
          defaultOp: "eq",
          options: shiftOptions,
        },
      },
      cell: ({ getValue }) => getValue() || t("default_shift"),
    }),
    recordCol.accessor("checkIn", {
      id: "checkIn",
      header: t("columns.check_in"),
      enableSorting: true,
      cell: ({ row }) => {
        const val = row.original.checkIn
        if (!val) return "—"
        return (
          <div className="flex items-center gap-1.5 font-mono text-small-2">
            <span>{formatTime(val, i18n.language)}</span>
            {row.original.lateMinutes > 0 && (
              <Badge variant="destructive" className="px-1 py-0 text-[10px]">
                {t("late_badge", { count: row.original.lateMinutes })}
              </Badge>
            )}
          </div>
        )
      },
    }),
    recordCol.accessor("checkOut", {
      id: "checkOut",
      header: t("columns.check_out"),
      enableSorting: true,
      cell: ({ row }) => {
        const val = row.original.checkOut
        if (!val) return "—"
        return (
          <div className="flex items-center gap-1.5 font-mono text-small-2">
            <span>{formatTime(val, i18n.language)}</span>
            {row.original.earlyLeaveMinutes > 0 && (
              <Badge variant="secondary" className="px-1 py-0 text-[10px]">
                {t("early_badge", { count: row.original.earlyLeaveMinutes })}
              </Badge>
            )}
          </div>
        )
      },
    }),
    recordCol.accessor("workedMinutes", {
      id: "workedMinutes",
      header: t("columns.worked"),
      enableSorting: true,
      cell: ({ getValue }) => {
        const mins = getValue()
        if (!mins) return "—"
        const h = Math.floor(mins / 60)
        const m = mins % 60
        return `${h}h ${m}m`
      },
    }),
    recordCol.accessor("attendanceStatus", {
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
      cell: ({ row }) => {
        const val = row.original.attendanceStatus
        return (
          <div className="flex items-center gap-1.5">
            <ToneBadge tone={attendanceStatusTone(val)} dot>
              {t(`status.${val}`, { defaultValue: val })}
            </ToneBadge>
            {row.original.isLocked && (
              <Badge variant="outline" className="px-1.5 py-0 text-[10px]">
                {t("locks.locked_badge")}
              </Badge>
            )}
          </div>
        )
      },
    }),
    recordCol.accessor("source", {
      id: "source",
      header: t("columns.source"),
      enableSorting: true,
      meta: {
        filter: {
          field: "source",
          valueType: "text",
          defaultOp: "ilike",
        },
      },
      cell: ({ getValue }) => (
        <span className="text-[11px] text-small-2 text-muted-foreground uppercase">
          {getValue()}
        </span>
      ),
    }),
  ])

  if (isPending) {
    return <TableSkeleton columns={8} />
  }

  if (data.length === 0) {
    return (
      <PageEmptyState
        title={t("empty.title")}
        description={t("empty.description")}
      />
    )
  }

  return (
    <DataTable
      tableId="attendance-records"
      columns={columns}
      data={data}
      getRowId={(rec) => rec.id}
      label={t("title")}
      sorting={sorting}
      onSortingChange={onSortingChange}
      columnFilters={columnFilters}
      onColumnDialogApply={onColumnDialogApply}
    />
  )
}
