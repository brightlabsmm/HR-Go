import { useState } from "react"
import { LogInIcon, LogOutIcon } from "lucide-react"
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
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  useCheckInMutation,
  useCheckOutMutation,
} from "@/shared/queries/attendance.query"
import { toast } from "@/shared/stores/toast.store"
import { formatLocalDateInput, localDateTimeToIso } from "@/util/format-date"

interface SelectOption {
  value: string
  label: string
}

interface QuickPunchDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  employeeItems: SelectOption[]
  shiftItems: SelectOption[]
}

function QuickPunchDialogContent({
  onOpenChange,
  employeeItems,
  shiftItems,
}: Omit<QuickPunchDialogProps, "open">) {
  const { t } = useTranslation("attendance")
  const { t: tCommon } = useTranslation("common")
  const checkInMutation = useCheckInMutation()
  const checkOutMutation = useCheckOutMutation()

  const [mode, setMode] = useState<"in" | "out">("in")
  const [employeeId, setEmployeeId] = useState("")
  const [shiftId, setShiftId] = useState("")
  const [time, setTime] = useState(() => new Date().toTimeString().slice(0, 5))
  const [remarks, setRemarks] = useState("")

  const selectedEmp = employeeItems.find((e) => e.value === employeeId)
  const selectedShift = shiftItems.find((s) => s.value === shiftId)

  function handleSubmit() {
    const now = new Date()
    const isoTime =
      (time ? localDateTimeToIso(formatLocalDateInput(now), time) : null) ??
      now.toISOString()

    if (mode === "in") {
      checkInMutation.mutate(
        {
          employeeId,
          checkInTime: isoTime,
          shiftId: shiftId || null,
          source: "WEB_PORTAL",
          remarks: remarks.trim() || null,
        },
        {
          onSuccess: () => {
            onOpenChange(false)
            toast.success(t("punch.in_success"))
          },
          onError: (err) => notifyApiError(err),
        }
      )
    } else {
      checkOutMutation.mutate(
        {
          employeeId,
          checkOutTime: isoTime,
          remarks: remarks.trim() || null,
        },
        {
          onSuccess: () => {
            onOpenChange(false)
            toast.success(t("punch.out_success"))
          },
          onError: (err) => notifyApiError(err),
        }
      )
    }
  }

  return (
    <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("punch.title")}</DialogTitle>
          <DialogDescription>{t("punch.description")}</DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-4 py-2">
          <RadioGroup
            value={mode}
            onValueChange={(v) => setMode(v as "in" | "out")}
            className="flex gap-4"
          >
            <div className="flex items-center gap-2">
              <RadioGroupItem value="in" id="punch-in" />
              <Label
                htmlFor="punch-in"
                className="flex cursor-pointer items-center gap-1.5"
              >
                <LogInIcon className="size-4 text-emerald-500" /> {t("check_in")}
              </Label>
            </div>
            <div className="flex items-center gap-2">
              <RadioGroupItem value="out" id="punch-out" />
              <Label
                htmlFor="punch-out"
                className="flex cursor-pointer items-center gap-1.5"
              >
                <LogOutIcon className="size-4 text-rose-500" /> {t("check_out")}
              </Label>
            </div>
          </RadioGroup>

          <div>
            <Label htmlFor="punch-emp">{t("form.employee")}</Label>
            <Select
              items={employeeItems}
              value={employeeId}
              onValueChange={(val) => setEmployeeId(val ?? "")}
            >
              <SelectTrigger id="punch-emp" className="mt-1 w-full">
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

          {mode === "in" && (
            <div>
              <Label htmlFor="punch-shift">{t("form.shift")}</Label>
              <Select
                items={shiftItems}
                value={shiftId}
                onValueChange={(val) => setShiftId(val ?? "")}
              >
                <SelectTrigger id="punch-shift" className="mt-1 w-full">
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
          )}

          <div>
            <Label htmlFor="punch-time">{t("punch.time_label")}</Label>
            <Input
              id="punch-time"
              type="time"
              className="mt-1"
              value={time}
              onChange={(e) => setTime(e.target.value)}
            />
          </div>

          <div>
            <Label htmlFor="punch-remarks">{t("form.remarks")}</Label>
            <Input
              id="punch-remarks"
              className="mt-1"
              placeholder={t("punch.note_placeholder")}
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
            disabled={!employeeId}
            loading={checkInMutation.isPending || checkOutMutation.isPending}
            onClick={handleSubmit}
          >
            {mode === "in" ? t("check_in") : t("check_out")}
          </Button>
        </DialogFooter>
      </DialogContent>
  )
}

export function QuickPunchDialog({
  open,
  onOpenChange,
  ...rest
}: QuickPunchDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      {open ? (
        <QuickPunchDialogContent onOpenChange={onOpenChange} {...rest} />
      ) : null}
    </Dialog>
  )
}
