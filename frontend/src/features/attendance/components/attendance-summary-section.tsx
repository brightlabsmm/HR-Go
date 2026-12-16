import {
  AlertCircleIcon,
  CalendarCheckIcon,
  ClockIcon,
  UserXIcon,
} from "lucide-react"
import { useTranslation } from "react-i18next"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"

import type { AttendanceSummary } from "@/shared/services/attendance.service"

interface AttendanceSummarySectionProps {
  month: string
  currentMonth: string
  activeTab: "records" | "punches" | "corrections" | "locks"
  status?: string
  summary?: AttendanceSummary
  onMonthChange: (month: string) => void
  onResetMonth: () => void
  onToggleStatus: (status: string | null) => void
}

export function AttendanceSummarySection({
  month,
  currentMonth,
  activeTab,
  status,
  summary,
  onMonthChange,
  onResetMonth,
  onToggleStatus,
}: AttendanceSummarySectionProps) {
  const { t } = useTranslation("attendance")

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <Label
            htmlFor="month-filter"
            className="text-small-2 text-muted-foreground"
          >
            {t("month_label")}
          </Label>
          <Input
            id="month-filter"
            type="month"
            value={month}
            onChange={(e) => onMonthChange(e.target.value)}
            className="h-9 w-44"
          />
        </div>
        {month !== currentMonth && (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            onClick={onResetMonth}
          >
            {t("metrics.this_month")}
          </Button>
        )}
      </div>

      <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
        <button
          type="button"
          onClick={() => onToggleStatus("PRESENT")}
          aria-pressed={activeTab === "records" && status === "PRESENT"}
          className={`flex cursor-pointer flex-col gap-1 rounded-xl border bg-surface p-4 text-left shadow-sm transition hover:border-primary/50 ${
            activeTab === "records" && status === "PRESENT"
              ? "border-primary bg-primary/5 ring-2 ring-primary/20"
              : "border-hair"
          }`}
        >
          <div className="flex items-center gap-2 text-caption font-medium text-muted-foreground">
            <CalendarCheckIcon className="size-4 text-emerald-500" />
            {t("metrics.present")}
          </div>
          <span className="text-2xl font-bold text-foreground">
            {summary?.presentDays ?? 0}
          </span>
          <span className="text-caption text-muted-foreground">
            {month === currentMonth ? t("metrics.this_month") : month}
          </span>
        </button>

        <button
          type="button"
          onClick={() => onToggleStatus("LATE")}
          aria-pressed={activeTab === "records" && status === "LATE"}
          className={`flex cursor-pointer flex-col gap-1 rounded-xl border bg-surface p-4 text-left shadow-sm transition hover:border-primary/50 ${
            activeTab === "records" && status === "LATE"
              ? "border-primary bg-primary/5 ring-2 ring-primary/20"
              : "border-hair"
          }`}
        >
          <div className="flex items-center gap-2 text-caption font-medium text-muted-foreground">
            <AlertCircleIcon className="size-4 text-amber-500" />
            {t("metrics.late")}
          </div>
          <span className="text-2xl font-bold text-foreground">
            {summary?.lateDays ?? 0}
          </span>
          <span className="text-caption text-muted-foreground">
            {t("metrics.mins_total", { count: summary?.totalLateMinutes ?? 0 })}
          </span>
        </button>

        <button
          type="button"
          onClick={() => onToggleStatus("ABSENT")}
          aria-pressed={activeTab === "records" && status === "ABSENT"}
          className={`flex cursor-pointer flex-col gap-1 rounded-xl border bg-surface p-4 text-left shadow-sm transition hover:border-primary/50 ${
            activeTab === "records" && status === "ABSENT"
              ? "border-primary bg-primary/5 ring-2 ring-primary/20"
              : "border-hair"
          }`}
        >
          <div className="flex items-center gap-2 text-caption font-medium text-muted-foreground">
            <UserXIcon className="size-4 text-rose-500" />
            {t("metrics.absent")}
          </div>
          <span className="text-2xl font-bold text-foreground">
            {summary?.absentDays ?? 0}
          </span>
          <span className="text-caption text-muted-foreground">
            {t("metrics.unexcused")}
          </span>
        </button>

        <button
          type="button"
          onClick={() => onToggleStatus("HALF_DAY")}
          aria-pressed={activeTab === "records" && status === "HALF_DAY"}
          className={`flex cursor-pointer flex-col gap-1 rounded-xl border bg-surface p-4 text-left shadow-sm transition hover:border-primary/50 ${
            activeTab === "records" && status === "HALF_DAY"
              ? "border-primary bg-primary/5 ring-2 ring-primary/20"
              : "border-hair"
          }`}
        >
          <div className="flex items-center gap-2 text-caption font-medium text-muted-foreground">
            <ClockIcon className="size-4 text-indigo-500" />
            {t("metrics.half_day")}
          </div>
          <span className="text-2xl font-bold text-foreground">
            {summary?.halfDays ?? 0}
          </span>
          <span className="text-caption text-muted-foreground">
            {t("metrics.recorded")}
          </span>
        </button>

        <button
          type="button"
          onClick={() => onToggleStatus(null)}
          aria-pressed={activeTab === "records" && !status}
          className={`flex cursor-pointer flex-col gap-1 rounded-xl border bg-surface p-4 text-left shadow-sm transition hover:border-primary/50 ${
            activeTab === "records" && !status
              ? "border-primary bg-primary/5 ring-2 ring-primary/20"
              : "border-hair"
          }`}
        >
          <div className="flex items-center gap-2 text-caption font-medium text-muted-foreground">
            <ClockIcon className="size-4 text-primary" />
            {t("metrics.total_worked")}
          </div>
          <span className="text-2xl font-bold text-foreground">
            {summary ? Math.floor(summary.totalWorkedMinutes / 60) : 0}h
          </span>
          <span className="text-caption text-muted-foreground">
            {t("metrics.accumulated")}
          </span>
        </button>
      </div>
    </div>
  )
}
