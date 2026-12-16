import { useTranslation } from "react-i18next"

import { DataTable } from "@/components/common/data-table"
import { createDataTableColumns } from "@/components/common/data-table-columns"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { TableSkeleton } from "@/components/common/table-skeleton"
import { ToneBadge } from "@/components/common/tone-badge"
import { formatDate, formatTime } from "@/util/format-date"

import type { AttendancePunch } from "@/shared/services/attendance.service"

interface AttendancePunchesTableProps {
  data: AttendancePunch[]
  isPending: boolean
}

const punchCol = createDataTableColumns<AttendancePunch>()

export function AttendancePunchesTable({
  data,
  isPending,
}: AttendancePunchesTableProps) {
  const { t, i18n } = useTranslation("attendance")

  const columns = punchCol.columns([
    punchCol.accessor("employeeName", {
      id: "employeeName",
      header: t("columns.employee"),
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex flex-col">
          <span className="font-medium text-foreground">
            {row.original.employeeName || row.original.employeeId}
          </span>
          <span className="font-mono text-small-2 text-muted-foreground">
            {row.original.employeeCode || "—"}
          </span>
        </div>
      ),
    }),
    punchCol.accessor("workDate", {
      id: "workDate",
      header: t("columns.date"),
      enableSorting: false,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    punchCol.accessor("punchType", {
      id: "punchType",
      header: t("punches.type"),
      enableSorting: false,
      cell: ({ getValue }) => {
        const val = getValue()
        return (
          <ToneBadge tone={val === "CHECK_IN" ? "success" : "info"} dot>
            {val === "CHECK_IN" ? t("check_in") : t("check_out")}
          </ToneBadge>
        )
      },
    }),
    punchCol.accessor("punchTime", {
      id: "punchTime",
      header: t("punches.time"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-mono text-small-2">
          {formatTime(getValue(), i18n.language)}
        </span>
      ),
    }),
    punchCol.accessor("source", {
      id: "source",
      header: t("columns.source"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="text-[11px] uppercase text-muted-foreground">
          {getValue()}
        </span>
      ),
    }),
    punchCol.accessor("notes", {
      id: "notes",
      header: t("form.remarks"),
      enableSorting: false,
      cell: ({ row }) => (
        <span className="block max-w-[240px] truncate text-small-2 text-muted-foreground">
          {row.original.notes || row.original.locationName || "—"}
        </span>
      ),
    }),
  ])

  if (isPending) {
    return <TableSkeleton columns={6} />
  }

  if (data.length === 0) {
    return (
      <PageEmptyState
        title={t("punches.empty_title")}
        description={t("punches.empty_description")}
      />
    )
  }

  return (
    <DataTable
      tableId="attendance-punches"
      columns={columns}
      data={data}
      getRowId={(row) => row.id}
      label={t("tab_punches")}
    />
  )
}
