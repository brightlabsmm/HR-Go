import { useState } from "react"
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
import { useCreateCorrectionMutation } from "@/shared/queries/attendance.query"
import { toast } from "@/shared/stores/toast.store"
import { localDateTimeToIso } from "@/util/format-date"

interface SelectOption {
  value: string
  label: string
}

interface SubmitCorrectionDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  defaultDate: string
  employeeItems: SelectOption[]
  onSubmitted?: () => void
}

function SubmitCorrectionDialogContent({
  onOpenChange,
  defaultDate,
  employeeItems,
  onSubmitted,
}: Omit<SubmitCorrectionDialogProps, "open">) {
  const { t } = useTranslation("attendance")
  const { t: tCommon } = useTranslation("common")
  const createCorrectionMutation = useCreateCorrectionMutation()

  const [employeeId, setEmployeeId] = useState("")
  const [attendanceDate, setAttendanceDate] = useState(defaultDate)
  const [checkIn, setCheckIn] = useState("09:00")
  const [checkOut, setCheckOut] = useState("18:00")
  const [reason, setReason] = useState("")

  const selectedEmp = employeeItems.find((e) => e.value === employeeId)

  function handleSubmit() {
    const inIso = checkIn ? localDateTimeToIso(attendanceDate, checkIn) : null
    const outIso = checkOut
      ? localDateTimeToIso(attendanceDate, checkOut)
      : null

    createCorrectionMutation.mutate(
      {
        employeeId,
        attendanceDate,
        requestedCheckIn: inIso,
        requestedCheckOut: outIso,
        reason: reason.trim(),
      },
      {
        onSuccess: () => {
          onOpenChange(false)
          toast.success(t("corrections.submit_success"))
          onSubmitted?.()
        },
        onError: (err) => notifyApiError(err),
      }
    )
  }

  return (
    <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("corrections.submit")}</DialogTitle>
          <DialogDescription>
            {t("corrections.submit_description")}
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-4 py-2">
          <div>
            <Label htmlFor="corr-emp">{t("form.employee")}</Label>
            <Select
              items={employeeItems}
              value={employeeId}
              onValueChange={(val) => setEmployeeId(val ?? "")}
            >
              <SelectTrigger id="corr-emp" className="mt-1 w-full">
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

          <div>
            <Label htmlFor="corr-date">{t("form.date")}</Label>
            <Input
              id="corr-date"
              type="date"
              className="mt-1"
              value={attendanceDate}
              onChange={(e) => setAttendanceDate(e.target.value)}
            />
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div>
              <Label htmlFor="corr-in">{t("form.check_in")}</Label>
              <Input
                id="corr-in"
                type="time"
                className="mt-1"
                value={checkIn}
                onChange={(e) => setCheckIn(e.target.value)}
              />
            </div>
            <div>
              <Label htmlFor="corr-out">{t("form.check_out")}</Label>
              <Input
                id="corr-out"
                type="time"
                className="mt-1"
                value={checkOut}
                onChange={(e) => setCheckOut(e.target.value)}
              />
            </div>
          </div>

          <div>
            <Label htmlFor="corr-reason">
              {t("corrections.reason_input_label")}
            </Label>
            <Textarea
              id="corr-reason"
              className="mt-1"
              placeholder={t("corrections.reason_placeholder")}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            {tCommon("actions.cancel")}
          </Button>
          <Button
            disabled={!employeeId || !attendanceDate || !reason.trim()}
            loading={createCorrectionMutation.isPending}
            onClick={handleSubmit}
          >
            {t("corrections.submit_button")}
          </Button>
        </DialogFooter>
      </DialogContent>
  )
}

export function SubmitCorrectionDialog({
  open,
  onOpenChange,
  ...rest
}: SubmitCorrectionDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      {open ? (
        <SubmitCorrectionDialogContent onOpenChange={onOpenChange} {...rest} />
      ) : null}
    </Dialog>
  )
}
