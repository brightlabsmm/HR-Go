import { useMemo, useState } from "react"
import { ClockIcon, FileEditIcon, PlusIcon, RefreshCwIcon } from "lucide-react"
import { useTranslation } from "react-i18next"
import { useSearchParams } from "react-router"

import { FilterBar } from "@/components/common/filter-bar"
import { FilterSelect } from "@/components/common/filter-select"
import { ListCard } from "@/components/common/list-card"
import { MotionStack } from "@/components/common/motion-stack"
import { PageHeader } from "@/components/common/page-header"
import { Pagination } from "@/components/common/pagination"
import { SearchBox } from "@/components/common/search-box"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import { AttendanceCorrectionsTable } from "@/features/attendance/components/attendance-corrections-table"
import { AttendanceLocksSection } from "@/features/attendance/components/attendance-locks-section"
import { AttendancePunchesTable } from "@/features/attendance/components/attendance-punches-table"
import { AttendanceRecordsTable } from "@/features/attendance/components/attendance-records-table"
import { AttendanceSummarySection } from "@/features/attendance/components/attendance-summary-section"
import { ManualAttendanceDialog } from "@/features/attendance/components/manual-attendance-dialog"
import { QuickPunchDialog } from "@/features/attendance/components/quick-punch-dialog"
import { RecalculateAttendanceDialog } from "@/features/attendance/components/recalculate-attendance-dialog"
import { ReviewCorrectionDialog } from "@/features/attendance/components/review-correction-dialog"
import { SubmitCorrectionDialog } from "@/features/attendance/components/submit-correction-dialog"
import { useListTableParams } from "@/shared/hooks/use-list-table-params"
import { usePermissions } from "@/shared/hooks/use-permissions"
import {
  useAttendanceCorrectionsQuery,
  useAttendanceLocksQuery,
  useAttendancePunchesQuery,
  useAttendanceRecordsQuery,
  useAttendanceSummaryQuery,
} from "@/shared/queries/attendance.query"
import { useBranchesQuery } from "@/shared/queries/branch.query"
import { useEmployeesQuery } from "@/shared/queries/employee.query"
import { useShiftsQuery } from "@/shared/queries/shift.query"
import { formatLocalDateInput } from "@/util/format-date"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

import type { AttendanceCorrection } from "@/shared/services/attendance.service"

function getMonthRange(monthStr: string): { from: string; to: string } {
  const match = /^(\d{4})-(\d{2})$/.exec(monthStr)
  const now = new Date()
  const year = match ? Number(match[1]) : now.getFullYear()
  const monthIdx = match ? Number(match[2]) - 1 : now.getMonth()
  const from = formatLocalDateInput(new Date(year, monthIdx, 1))
  const to = formatLocalDateInput(new Date(year, monthIdx + 1, 0))
  return { from, to }
}

export function AttendanceListPage() {
  const { t } = useTranslation("attendance")
  const [searchParams, setSearchParams] = useSearchParams()

  const [activeTab, setActiveTab] = useState<
    "records" | "punches" | "corrections" | "locks"
  >("records")

  const today = new Date()
  const currentMonth = `${today.getFullYear()}-${String(today.getMonth() + 1).padStart(2, "0")}`
  const todayDate = formatLocalDateInput(today)

  const {
    sorting,
    setSorting,
    filters,
    applyColumnDialog,
    clearFiltersAndSort,
    hasFilters: hasColumnFilters,
    listSortParams,
    listFilterParams,
  } = useListTableParams()

  // Filters
  const status = searchParams.get("status") ?? undefined
  const month = searchParams.get("month") ?? currentMonth
  const date = searchParams.get("date") ?? undefined
  const search = searchParams.get("search") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const limit = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const { from: firstDayOfMonth, to: lastDayOfMonth } = useMemo(
    () => getMonthRange(month),
    [month]
  )

  // Permissions
  const { can } = usePermissions()
  const canCreate = can("org.attendance.create")
  const canUpdate = can("org.attendance.update")
  const canApprove = can("org.attendance.approve")
  const canCorrect = can("org.attendance.correct")
  const canLock = can("org.attendance.lock")

  // Queries
  const recordsQuery = useAttendanceRecordsQuery({
    page,
    limit,
    status,
    date,
    search: search || undefined,
    from: date ? undefined : firstDayOfMonth,
    to: date ? undefined : lastDayOfMonth,
    ...listSortParams,
    ...listFilterParams,
  })

  const correctionsQuery = useAttendanceCorrectionsQuery({
    page,
    limit,
    status,
    search: search || undefined,
    ...listSortParams,
    ...listFilterParams,
  })

  const punchesQuery = useAttendancePunchesQuery({
    page,
    pageSize: limit,
    date,
    from: date ? undefined : firstDayOfMonth,
    to: date ? undefined : lastDayOfMonth,
  })

  const locksQuery = useAttendanceLocksQuery({
    page,
    pageSize: limit,
    status: activeTab === "locks" ? status : undefined,
  })

  const summaryQuery = useAttendanceSummaryQuery({
    from: firstDayOfMonth,
    to: lastDayOfMonth,
  })

  const employeesQuery = useEmployeesQuery({ limit: 100 })
  const shiftsQuery = useShiftsQuery({ limit: 100 })
  const branchesQuery = useBranchesQuery({ limit: 100 })

  // Dialogs state
  const [showPunchDialog, setShowPunchDialog] = useState(false)
  const [showManualDialog, setShowManualDialog] = useState(false)
  const [showRecalcDialog, setShowRecalcDialog] = useState(false)
  const [showCorrectionDialog, setShowCorrectionDialog] = useState(false)
  const [reviewTarget, setReviewTarget] = useState<AttendanceCorrection | null>(null)

  const branchItems = useMemo(
    () =>
      (branchesQuery.data?.items ?? []).map((b) => ({
        value: b.id,
        label: b.branchName,
      })),
    [branchesQuery.data?.items]
  )

  const employeeItems = useMemo(
    () =>
      (employeesQuery.data?.items ?? []).map((e) => ({
        value: e.id,
        label: `${e.fullName} (${e.employeeCode})`,
      })),
    [employeesQuery.data?.items]
  )

  const shiftItems = useMemo(
    () =>
      (shiftsQuery.data?.items ?? []).map((s) => ({
        value: s.id,
        label: `${s.shiftName} (${s.startTime} - ${s.endTime})`,
      })),
    [shiftsQuery.data?.items]
  )

  function patch(key: string, value: string | null) {
    const next = new URLSearchParams(searchParams)
    if (!value || value === "all") {
      next.delete(key)
    } else {
      next.set(key, value)
    }
    next.delete(PAGE_PARAM)
    setSearchParams(next)
  }

  function handleMonthChange(val: string) {
    const next = new URLSearchParams(searchParams)
    if (!val || val === currentMonth) {
      next.delete("month")
    } else {
      next.set("month", val)
    }
    next.delete("date")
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

  function handleTabChange(
    nextTab: "records" | "punches" | "corrections" | "locks"
  ) {
    if (nextTab === activeTab) return
    setActiveTab(nextTab)
    clearFiltersAndSort()
  }

  function toggleCardStatusFilter(targetStatus: string | null) {
    setActiveTab("records")
    if (targetStatus === null || status === targetStatus) {
      patch("status", null)
    } else {
      patch("status", targetStatus)
    }
  }

  const statusItems = [
    { value: "all", label: t("all_status") },
    { value: "PRESENT", label: t("status.PRESENT") },
    { value: "LATE", label: t("status.LATE") },
    { value: "HALF_DAY", label: t("status.HALF_DAY") },
    { value: "ABSENT", label: t("status.ABSENT") },
    { value: "ON_LEAVE", label: t("status.ON_LEAVE") },
    { value: "HOLIDAY", label: t("status.HOLIDAY") },
  ]

  const correctionStatusItems = [
    { value: "all", label: t("all_status") },
    { value: "PENDING", label: t("correction_status.PENDING") },
    { value: "APPROVED", label: t("correction_status.APPROVED") },
    { value: "REJECTED", label: t("correction_status.REJECTED") },
  ]

  const actionButtons = (
    <div className="flex flex-wrap items-center gap-2">
      {canCreate && (
        <>
          <Button type="button" onClick={() => setShowPunchDialog(true)}>
            <ClockIcon className="size-4" />
            {t("quick_punch")}
          </Button>
          <Button
            type="button"
            variant="outline"
            onClick={() => setShowManualDialog(true)}
          >
            <PlusIcon className="size-4" />
            {t("manual_entry")}
          </Button>
        </>
      )}

      {canUpdate && (
        <Button
          type="button"
          variant="outline"
          onClick={() => setShowRecalcDialog(true)}
        >
          <RefreshCwIcon className="size-4" />
          {t("recalculate")}
        </Button>
      )}

      {canCorrect && (
        <Button
          type="button"
          variant="outline"
          onClick={() => setShowCorrectionDialog(true)}
        >
          <FileEditIcon className="size-4" />
          {t("corrections.submit")}
        </Button>
      )}
    </div>
  )

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-8">
      <PageHeader
        title={t("title")}
        description={t("subtitle")}
        actions={actionButtons}
      />

      <AttendanceSummarySection
        month={month}
        currentMonth={currentMonth}
        activeTab={activeTab}
        status={status}
        summary={summaryQuery.data}
        onMonthChange={handleMonthChange}
        onResetMonth={() => patch("month", null)}
        onToggleStatus={toggleCardStatusFilter}
      />

      <ListCard
        toolbar={
          <FilterBar
            hasFilters={Boolean(
              status ||
                date ||
                search ||
                month !== currentMonth ||
                hasColumnFilters
            )}
            onReset={resetFilters}
          >
            <SearchBox
              value={search}
              onValueChange={(value) => patch("search", value || null)}
              placeholder={t("search_placeholder", {
                defaultValue: "Search employee or shift...",
              })}
              className="w-[18rem] max-w-full shrink-0"
            />
            <FilterSelect
              items={[
                { value: "records", label: t("tab_records") },
                { value: "punches", label: t("tab_punches") },
                { value: "corrections", label: t("tab_corrections") },
                { value: "locks", label: t("tab_locks") },
              ]}
              value={activeTab}
              label={t("tab_records")}
              onValueChange={(val) =>
                handleTabChange(
                  val as "records" | "punches" | "corrections" | "locks"
                )
              }
              className="sm:w-56"
            />
            {activeTab !== "locks" && (
              <div className="flex items-center gap-2">
                <Label
                  htmlFor="date-filter"
                  className="text-small-2 text-muted-foreground"
                >
                  {t("date_label")}
                </Label>
                <Input
                  id="date-filter"
                  type="date"
                  value={date ?? ""}
                  onChange={(e) => patch("date", e.target.value || null)}
                  className="h-11 w-40"
                />
              </div>
            )}
            {(activeTab === "records" || activeTab === "corrections") && (
              <FilterSelect
                items={activeTab === "records" ? statusItems : correctionStatusItems}
                value={status ?? "all"}
                label={t("all_status")}
                onValueChange={(val) => patch("status", val)}
                className="w-40"
              />
            )}
          </FilterBar>
        }
        footer={
          activeTab === "records" ? (
            <Pagination
              meta={recordsQuery.data?.meta}
              isDisabled={recordsQuery.isPending}
            />
          ) : activeTab === "punches" ? (
            <Pagination
              meta={punchesQuery.data?.meta}
              isDisabled={punchesQuery.isPending}
            />
          ) : activeTab === "locks" ? (
            <Pagination
              meta={locksQuery.data?.meta}
              isDisabled={locksQuery.isPending}
            />
          ) : (
            <Pagination
              meta={correctionsQuery.data?.meta}
              isDisabled={correctionsQuery.isPending}
            />
          )
        }
      >
        {activeTab === "records" ? (
          <AttendanceRecordsTable
            data={recordsQuery.data?.items ?? []}
            isPending={recordsQuery.isPending}
            shiftOptions={shiftItems}
            statusOptions={statusItems.filter((item) => item.value !== "all")}
            sorting={sorting}
            onSortingChange={setSorting}
            columnFilters={filters}
            onColumnDialogApply={applyColumnDialog}
          />
        ) : activeTab === "punches" ? (
          <AttendancePunchesTable
            data={punchesQuery.data?.items ?? []}
            isPending={punchesQuery.isPending}
          />
        ) : activeTab === "locks" ? (
          <AttendanceLocksSection
            data={locksQuery.data?.items ?? []}
            isPending={locksQuery.isPending}
            canManageLocks={canLock}
            branchItems={branchItems}
          />
        ) : (
          <AttendanceCorrectionsTable
            data={correctionsQuery.data?.items ?? []}
            isPending={correctionsQuery.isPending}
            canApprove={canApprove}
            statusOptions={correctionStatusItems.filter(
              (item) => item.value !== "all"
            )}
            sorting={sorting}
            onSortingChange={setSorting}
            columnFilters={filters}
            onColumnDialogApply={applyColumnDialog}
            onReview={setReviewTarget}
          />
        )}
      </ListCard>

      <QuickPunchDialog
        open={showPunchDialog}
        onOpenChange={setShowPunchDialog}
        employeeItems={employeeItems}
        shiftItems={shiftItems}
      />

      <ManualAttendanceDialog
        open={showManualDialog}
        onOpenChange={setShowManualDialog}
        defaultDate={date ?? todayDate}
        employeeItems={employeeItems}
        shiftItems={shiftItems}
        statusItems={statusItems}
      />

      <SubmitCorrectionDialog
        open={showCorrectionDialog}
        onOpenChange={setShowCorrectionDialog}
        defaultDate={date ?? todayDate}
        employeeItems={employeeItems}
        onSubmitted={() => setActiveTab("corrections")}
      />

      <ReviewCorrectionDialog
        target={reviewTarget}
        onClose={() => setReviewTarget(null)}
      />

      <RecalculateAttendanceDialog
        open={showRecalcDialog}
        onOpenChange={setShowRecalcDialog}
        defaultFrom={firstDayOfMonth}
        defaultTo={lastDayOfMonth}
        employeeItems={employeeItems}
      />
    </MotionStack>
  )
}
