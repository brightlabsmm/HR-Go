import { useEffect, useState } from "react"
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
import { Textarea } from "@/components/ui/textarea"
import { useManualAttendanceMutation } from "@/shared/queries/attendance.query"
import { toast } from "@/shared/stores/toast.store"
import { localDateTimeToIso } from "@/util/format-date"

interface SelectOption {
  value: string
  label: string
}

interface ManualAttendanceDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  defaultDate: string
  employeeItems: SelectOption[]
  shiftItems: SelectOption[]
  statusItems: SelectOption[]
}

export function ManualAttendanceDialog({
  open,
  onOpenChange,
  defaultDate,
  employeeItems,
  shiftItems,
  statusItems,
}: ManualAttendanceDialogProps) {
  const { t } = useTranslation("attendance")
  const { t: tCommon } = useTranslation("common")
  const manualMutation = useManualAttendanceMutation()

  const [employeeId, setEmployeeId] = useState("")
  const [attendanceDate, setAttendanceDate] = useState(defaultDate)
  const [shiftId, setShiftId] = useState("")
  const [checkIn, setCheckIn] = useState("09:00")
  const [checkOut, setCheckOut] = useState("18:00")
  const [status, setStatus] = useState("PRESENT")
  const [remarks, setRemarks] = useState("")

  useEffect(() => {
    if (open) {
      setEmployeeId("")
      setAttendanceDate(defaultDate)
      setShiftId("")
      setCheckIn("09:00")
      setCheckOut("18:00")
      setStatus("PRESENT")
      setRemarks("")
    }
  }, [open, defaultDate])

  const selectedEmp = employeeItems.find((e) => e.value === employeeId)
  const selectedShift = shiftItems.find((s) => s.value === shiftId)
  const selectableStatuses = statusItems.filter((item) => item.value !== "all")

  function handleSubmit() {
    const inIso = checkIn ? localDateTimeToIso(attendanceDate, checkIn) : null
    const outIso = checkOut
      ? localDateTimeToIso(attendanceDate, checkOut)
      : null

    manualMutation.mutate(
      {
        employeeId,
        attendanceDate,
        shiftId: shiftId || null,
        checkIn: inIso,
        checkOut: outIso,
        attendanceStatus: status,
        remarks: remarks.trim() || null,
      },
      {
        onSuccess: () => {
          onOpenChange(false)
          toast.success(t("form.save"))
        },
        onError: (err) => notifyApiError(err),
      }
    )
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("manual_entry")}</DialogTitle>
          <DialogDescription>{t("manual.description")}</DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-4 py-2">
          <div>
            <Label htmlFor="man-emp">{t("form.employee")}</Label>
            <Select
              items={employeeItems}
              value={employeeId}
              onValueChange={(val) => setEmployeeId(val ?? "")}
            >
              <SelectTrigger id="man-emp" className="mt-1 w-full">
                <SelectValue placeholder={t("form.employee_placeholder")}>
                  {selectedEmp?.label}
                </SelectValue>
              </SelectTrigger>
              <SelectContent>
                {employeeItems.map((e) => (
                  <SelectItem key={e.value} value={e.value}>
                    {e.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <Label htmlFor="man-date">{t("form.date")}</Label>
              <Input
                id="man-date"
                type="date"
                className="mt-1"
                value={attendanceDate}
                onChange={(e) => setAttendanceDate(e.target.value)}
              />
            </div>
            <div>
              <Label htmlFor="man-status">{t("form.status")}</Label>
              <Select
                items={selectableStatuses}
                value={status}
                onValueChange={(val) => setStatus(val ?? "PRESENT")}
              >
                <SelectTrigger id="man-status" className="mt-1 w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {selectableStatuses.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <Label htmlFor="man-in">{t("form.check_in")}</Label>
              <Input
                id="man-in"
                type="time"
                className="mt-1"
                value={checkIn}
                onChange={(e) => setCheckIn(e.target.value)}
              />
            </div>
            <div>
              <Label htmlFor="man-out">{t("form.check_out")}</Label>
              <Input
                id="man-out"
                type="time"
                className="mt-1"
                value={checkOut}
                onChange={(e) => setCheckOut(e.target.value)}
              />
            </div>
          </div>

          <div>
            <Label htmlFor="man-shift">{t("form.shift")}</Label>
            <Select
              items={shiftItems}
              value={shiftId}
              onValueChange={(val) => setShiftId(val ?? "")}
            >
              <SelectTrigger id="man-shift" className="mt-1 w-full">
                <SelectValue placeholder={t("form.shift_placeholder")}>
                  {selectedShift?.label}
                </SelectValue>
              </SelectTrigger>
              <SelectContent>
                {shiftItems.map((s) => (
                  <SelectItem key={s.value} value={s.value}>
                    {s.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div>
            <Label htmlFor="man-remarks">{t("form.remarks")}</Label>
            <Textarea
              id="man-remarks"
              className="mt-1"
              placeholder={t("manual.remarks_placeholder")}
              value={remarks}
              onChange={(e) => setRemarks(e.target.value)}
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {tCommon("actions.cancel")}
          </Button>
          <Button
            disabled={!employeeId || !attendanceDate}
            loading={manualMutation.isPending}
            onClick={handleSubmit}
          >
            {t("form.save")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
