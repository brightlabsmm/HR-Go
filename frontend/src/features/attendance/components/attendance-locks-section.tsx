import { useState } from "react"
import { LockIcon, UnlockIcon } from "lucide-react"
import { useTranslation } from "react-i18next"

import { notifyApiError } from "@/app/api/feedback"
import { DataTable } from "@/components/common/data-table"
import { createDataTableColumns } from "@/components/common/data-table-columns"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { TableSkeleton } from "@/components/common/table-skeleton"
import { ToneBadge } from "@/components/common/tone-badge"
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
import { Textarea } from "@/components/ui/textarea"
import {
  useCreateLockMutation,
  useReleaseLockMutation,
} from "@/shared/queries/attendance.query"
import { toast } from "@/shared/stores/toast.store"
import { formatDate, formatDateTime, formatLocalDateInput } from "@/util/format-date"

import type { AttendanceLock } from "@/shared/services/attendance.service"

interface SelectOption {
  value: string
  label: string
}

interface AttendanceLocksSectionProps {
  data: AttendanceLock[]
  isPending: boolean
  canManageLocks: boolean
  branchItems: SelectOption[]
}

const lockCol = createDataTableColumns<AttendanceLock>()

export function AttendanceLocksSection({
  data,
  isPending,
  canManageLocks,
  branchItems,
}: AttendanceLocksSectionProps) {
  const { t, i18n } = useTranslation("attendance")
  const { t: tCommon } = useTranslation("common")
  const createLockMutation = useCreateLockMutation()
  const releaseLockMutation = useReleaseLockMutation()

  const todayStr = formatLocalDateInput(new Date())
  const [dialogOpen, setDialogOpen] = useState(false)
  const [fromDate, setFromDate] = useState(todayStr)
  const [toDate, setToDate] = useState(todayStr)
  const [branchId, setBranchId] = useState<string>("all")
  const [reason, setReason] = useState("")

  function handleCreateLock() {
    createLockMutation.mutate(
      {
        fromDate,
        toDate,
        branchId: branchId === "all" ? null : branchId,
        reason: reason.trim() || null,
      },
      {
        onSuccess: () => {
          setDialogOpen(false)
          setReason("")
          toast.success(t("locks.create_success"))
        },
        onError: (err) => notifyApiError(err),
      }
    )
  }

  function handleRelease(id: string) {
    releaseLockMutation.mutate(id, {
      onSuccess: () => toast.success(t("locks.release_success")),
      onError: (err) => notifyApiError(err),
    })
  }

  const columns = lockCol.columns([
    lockCol.accessor("fromDate", {
      id: "dateRange",
      header: t("locks.date_range"),
      enableSorting: false,
      cell: ({ row }) => (
        <span className="font-mono text-small-2 font-medium">
          {formatDate(row.original.fromDate, i18n.language)} —{" "}
          {formatDate(row.original.toDate, i18n.language)}
        </span>
      ),
    }),
    lockCol.accessor("branchName", {
      id: "branch",
      header: t("locks.scope"),
      enableSorting: false,
      cell: ({ getValue }) => getValue() || t("locks.all_branches"),
    }),
    lockCol.accessor("status", {
      id: "status",
      header: t("columns.status"),
      enableSorting: false,
      cell: ({ getValue }) => {
        const val = getValue()
        return (
          <ToneBadge tone={val === "LOCKED" ? "warning" : "neutral"} dot>
            {val === "LOCKED" ? t("locks.status_locked") : t("locks.status_released")}
          </ToneBadge>
        )
      },
    }),
    lockCol.accessor("reason", {
      id: "reason",
      header: t("corrections.reason_label"),
      enableSorting: false,
      cell: ({ getValue }) => getValue() || "—",
    }),
    lockCol.accessor("lockedAt", {
      id: "lockedAt",
      header: t("locks.locked_by"),
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex flex-col text-caption text-muted-foreground">
          <span className="text-foreground">{row.original.lockedByName || "—"}</span>
          <span>{formatDateTime(row.original.lockedAt, i18n.language)}</span>
        </div>
      ),
    }),
    lockCol.display({
      id: "actions",
      header: t("columns.actions"),
      enableSorting: false,
      enableHiding: false,
      meta: { align: "end" },
      cell: ({ row }) => {
        if (!canManageLocks || row.original.status !== "LOCKED") {
          return (
            <span className="text-caption text-muted-foreground">
              {row.original.releasedByName || "—"}
            </span>
          )
        }
        return (
          <Button
            size="sm"
            variant="outline"
            disabled={releaseLockMutation.isPending}
            onClick={() => handleRelease(row.original.id)}
          >
            <UnlockIcon className="mr-1.5 size-3.5" />
            {t("locks.release")}
          </Button>
        )
      },
    }),
  ])

  return (
    <div className="flex flex-col gap-3">
      {canManageLocks && (
        <div className="flex items-center justify-end px-4 pt-3">
          <Button size="sm" onClick={() => setDialogOpen(true)}>
            <LockIcon className="mr-1.5 size-4" />
            {t("locks.create")}
          </Button>
        </div>
      )}

      {isPending ? (
        <TableSkeleton columns={6} />
      ) : data.length === 0 ? (
        <PageEmptyState
          title={t("locks.empty_title")}
          description={t("locks.empty_description")}
        />
      ) : (
        <DataTable
          tableId="attendance-locks"
          columns={columns}
          data={data}
          getRowId={(row) => row.id}
          label={t("tab_locks")}
        />
      )}

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("locks.create")}</DialogTitle>
            <DialogDescription>{t("locks.create_description")}</DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-4 py-2">
            <div className="grid grid-cols-2 gap-3">
              <div className="flex flex-col gap-1.5">
                <Label htmlFor="lock-from">{t("imports.export_dialog.from_date")}</Label>
                <Input
                  id="lock-from"
                  type="date"
                  value={fromDate}
                  onChange={(e) => setFromDate(e.target.value)}
                />
              </div>
              <div className="flex flex-col gap-1.5">
                <Label htmlFor="lock-to">{t("imports.export_dialog.to_date")}</Label>
                <Input
                  id="lock-to"
                  type="date"
                  value={toDate}
                  onChange={(e) => setToDate(e.target.value)}
                />
              </div>
            </div>
            <div className="flex flex-col gap-1.5">
              <Label>{t("locks.scope")}</Label>
              <Select
                value={branchId}
                onValueChange={(v) => setBranchId(v ?? "all")}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">{t("locks.all_branches")}</SelectItem>
                  {branchItems.map((b) => (
                    <SelectItem key={b.value} value={b.value}>
                      {b.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="lock-reason">{t("form.remarks")}</Label>
              <Textarea
                id="lock-reason"
                value={reason}
                onChange={(e) => setReason(e.target.value)}
                placeholder={t("locks.reason_placeholder")}
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDialogOpen(false)}>
              {tCommon("actions.cancel")}
            </Button>
            <Button
              onClick={handleCreateLock}
              disabled={!fromDate || !toDate || createLockMutation.isPending}
            >
              {createLockMutation.isPending ? tCommon("states.saving") : t("locks.confirm")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
