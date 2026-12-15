import { useState } from "react"
import { RefreshCwIcon } from "lucide-react"
import { useTranslation } from "react-i18next"

import { notifyApiError } from "@/app/api/feedback"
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
import { useRecalculateAttendanceMutation } from "@/shared/queries/attendance.query"
import { toast } from "@/shared/stores/toast.store"

interface SelectOption {
  value: string
  label: string
}

interface RecalculateAttendanceDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  defaultFrom: string
  defaultTo: string
  employeeItems: SelectOption[]
}

export function RecalculateAttendanceDialog({
  open,
  onOpenChange,
  defaultFrom,
  defaultTo,
  employeeItems,
}: RecalculateAttendanceDialogProps) {
  const { t } = useTranslation("attendance")
  const { t: tCommon } = useTranslation("common")
  const recalculateMutation = useRecalculateAttendanceMutation()

  const [fromDate, setFromDate] = useState(defaultFrom)
  const [toDate, setToDate] = useState(defaultTo)
  const [employeeId, setEmployeeId] = useState("all")

  function handleSubmit() {
    recalculateMutation.mutate(
      {
        fromDate,
        toDate,
        employeeId: employeeId === "all" ? null : employeeId,
      },
      {
        onSuccess: (res) => {
          onOpenChange(false)
          toast.success(
            t("recalculate_dialog.success", {
              count: res.recalculatedDays,
              skipped: res.skippedLocked,
            })
          )
        },
        onError: (err) => notifyApiError(err),
      }
    )
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("recalculate_dialog.title")}</DialogTitle>
          <DialogDescription>{t("recalculate_dialog.description")}</DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-4 py-2">
          <div className="grid grid-cols-2 gap-3">
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="recalc-from">{t("imports.export_dialog.from_date")}</Label>
              <Input
                id="recalc-from"
                type="date"
                value={fromDate}
                onChange={(e) => setFromDate(e.target.value)}
              />
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="recalc-to">{t("imports.export_dialog.to_date")}</Label>
              <Input
                id="recalc-to"
                type="date"
                value={toDate}
                onChange={(e) => setToDate(e.target.value)}
              />
            </div>
          </div>
          <div className="flex flex-col gap-1.5">
            <Label>{t("form.employee")}</Label>
            <Select
              value={employeeId}
              onValueChange={(v) => setEmployeeId(v ?? "all")}
            >
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="all">{t("recalculate_dialog.all_employees")}</SelectItem>
                {employeeItems.map((emp) => (
                  <SelectItem key={emp.value} value={emp.value}>
                    {emp.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {tCommon("actions.cancel")}
          </Button>
          <Button
            onClick={handleSubmit}
            disabled={!fromDate || !toDate || recalculateMutation.isPending}
          >
            <RefreshCwIcon className="mr-1.5 size-4" />
            {recalculateMutation.isPending
              ? tCommon("states.saving")
              : t("recalculate")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
