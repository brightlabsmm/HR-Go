import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { PageEmptyState } from "@/components/common/page-empty-state"
import type { GeneratedReport } from "@/shared/services/report.service"

function humanizeKey(key: string) {
  return key
    .replace(/([A-Z])/g, " $1")
    .replace(/_/g, " ")
    .replace(/^./, (s) => s.toUpperCase())
    .trim()
}

function formatCellValue(value: unknown): string {
  if (value === null || value === undefined || value === "") return "—"
  if (typeof value === "boolean") return value ? "Yes" : "No"
  return String(value)
}

export function ReportSummaryCards({
  summary,
}: {
  summary: Record<string, unknown>
}) {
  const scalarEntries = Object.entries(summary).filter(
    ([, v]) => typeof v === "number" || typeof v === "string"
  )

  if (scalarEntries.length === 0) return null

  return (
    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
      {scalarEntries.map(([key, value]) => (
        <div
          key={key}
          className="rounded-xl border bg-surface px-4 py-3 shadow-xs"
        >
          <div className="text-xs text-muted-foreground">
            {humanizeKey(key)}
          </div>
          <div className="mt-1 text-2xl font-semibold tracking-tight text-foreground">
            {String(value)}
          </div>
        </div>
      ))}
    </div>
  )
}

export function ReportDataGrid({ report }: { report: GeneratedReport }) {
  if (!report.rows || report.rows.length === 0) {
    return (
      <PageEmptyState
        title="No records match these filters"
        description="Try widening the date range or resetting filters to see report results."
      />
    )
  }

  return (
    <div className="overflow-x-auto">
      <Table>
        <TableHeader>
          <TableRow>
            {report.columns.map((col) => (
              <TableHead key={col.key} className="whitespace-nowrap">
                {col.label}
              </TableHead>
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {report.rows.map((row, idx) => (
            <TableRow key={idx}>
              {report.columns.map((col) => (
                <TableCell key={col.key} className="whitespace-nowrap text-sm">
                  {formatCellValue(row[col.key])}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
