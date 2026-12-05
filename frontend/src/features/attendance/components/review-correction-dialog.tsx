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
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group"
import { useReviewCorrectionMutation } from "@/shared/queries/attendance.query"
import { toast } from "@/shared/stores/toast.store"
import { formatDate, formatTime } from "@/util/format-date"

import type { AttendanceCorrection } from "@/shared/services/attendance.service"

interface ReviewCorrectionDialogProps {
  target: AttendanceCorrection | null
  onClose: () => void
}

function ReviewCorrectionDialogContent({
  target,
  onClose,
}: {
  target: AttendanceCorrection
  onClose: () => void
}) {
  const { t, i18n } = useTranslation("attendance")
  const { t: tCommon } = useTranslation("common")
  const reviewMutation = useReviewCorrectionMutation()

  const [decision, setDecision] = useState<"APPROVED" | "REJECTED">("APPROVED")
  const [reason, setReason] = useState("")

  function handleSubmit() {
    reviewMutation.mutate(
      {
        id: target.id,
        input: {
          decision,
          reason: reason.trim() || null,
        },
      },
      {
        onSuccess: () => {
          onClose()
          toast.success(
            decision === "APPROVED"
              ? t("corrections.approve_success")
              : t("corrections.reject_success")
          )
        },
        onError: (err) => notifyApiError(err),
      }
    )
  }

  return (
    <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("corrections.review")}</DialogTitle>
          <DialogDescription>
            {t("corrections.review_description", {
              name: target?.employeeName ?? "",
              date: target?.attendanceDate
                ? formatDate(target.attendanceDate, i18n.language)
                : "",
            })}
          </DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-4 py-2">
          <div className="rounded-md border border-hair bg-subtle/50 p-3 text-small-2">
            <div className="grid grid-cols-2 gap-2">
              <div>
                <span className="text-muted-foreground">
                  {t("corrections.requested_in")}:
                </span>{" "}
                <span className="font-mono font-medium">
                  {target?.requestedCheckIn
                    ? formatTime(target.requestedCheckIn, i18n.language)
                    : "—"}
                </span>
              </div>
              <div>
                <span className="text-muted-foreground">
                  {t("corrections.requested_out")}:
                </span>{" "}
                <span className="font-mono font-medium">
                  {target?.requestedCheckOut
                    ? formatTime(target.requestedCheckOut, i18n.language)
                    : "—"}
                </span>
              </div>
            </div>
            <div className="mt-2 text-muted-foreground">
              <span className="font-medium text-foreground">
                {t("corrections.reason_label")}:
              </span>{" "}
              {target?.reason}
            </div>
          </div>

          <div>
            <Label>{t("corrections.decision")}</Label>
            <RadioGroup
              value={decision}
              onValueChange={(v) => setDecision(v as "APPROVED" | "REJECTED")}
              className="mt-2 flex gap-4"
            >
              <div className="flex items-center gap-2">
                <RadioGroupItem value="APPROVED" id="dec-app" />
                <Label
                  htmlFor="dec-app"
                  className="cursor-pointer font-medium text-emerald-600"
                >
                  {t("corrections.approve")}
                </Label>
              </div>
              <div className="flex items-center gap-2">
                <RadioGroupItem value="REJECTED" id="dec-rej" />
                <Label
                  htmlFor="dec-rej"
                  className="cursor-pointer font-medium text-rose-600"
                >
                  {t("corrections.reject")}
                </Label>
              </div>
            </RadioGroup>
          </div>

          <div>
            <Label htmlFor="rev-notes">
              {t("corrections.review_notes_label")}
            </Label>
            <Input
              id="rev-notes"
              className="mt-1"
              placeholder={
                decision === "REJECTED"
                  ? t("corrections.rejection_placeholder")
                  : t("corrections.approval_placeholder")
              }
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            {tCommon("actions.cancel")}
          </Button>
          <Button
            loading={reviewMutation.isPending}
            disabled={decision === "REJECTED" && !reason.trim()}
            variant={decision === "REJECTED" ? "destructive" : "default"}
            onClick={handleSubmit}
          >
            {decision === "APPROVED"
              ? t("corrections.confirm_approve")
              : t("corrections.confirm_reject")}
          </Button>
        </DialogFooter>
      </DialogContent>
  )
}

export function ReviewCorrectionDialog({
  target,
  onClose,
}: ReviewCorrectionDialogProps) {
  return (
    <Dialog
      open={target !== null}
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
    >
      {target ? (
        <ReviewCorrectionDialogContent
          key={target.id}
          target={target}
          onClose={onClose}
        />
      ) : null}
    </Dialog>
  )
}
