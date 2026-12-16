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
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import {
  useCreateLeaveTypeMutation,
  useUpdateLeaveTypeMutation,
} from "@/shared/queries/leave.query"
import { toast } from "@/shared/stores/toast.store"

import type { LeaveType } from "@/shared/services/leave.service"

interface WorkflowOption {
  value: string
  label: string
}

interface LeaveTypeDialogProps {
  open: boolean
  editingType: LeaveType | null
  workflowItems: WorkflowOption[]
  onOpenChange: (open: boolean) => void
}

function LeaveTypeDialogContent({
  editingType,
  workflowItems,
  onOpenChange,
}: {
  editingType: LeaveType | null
  workflowItems: WorkflowOption[]
  onOpenChange: (open: boolean) => void
}) {
  const { t } = useTranslation("leave")
  const { t: tCommon } = useTranslation("common")
  const createTypeMut = useCreateLeaveTypeMutation()
  const updateTypeMut = useUpdateLeaveTypeMutation()

  const [code, setCode] = useState(editingType?.code ?? "")
  const [name, setName] = useState(editingType?.name ?? "")
  const [description, setDescription] = useState(editingType?.description ?? "")
  const [allowance, setAllowance] = useState(
    editingType ? String(editingType.annualAllowance) : "10"
  )
  const [isPaid, setIsPaid] = useState(editingType?.isPaid ?? true)
  const [requiresBalance, setRequiresBalance] = useState(
    editingType?.requiresBalance ?? true
  )
  const [isActive, setIsActive] = useState(
    (editingType?.status ?? "ACTIVE") === "ACTIVE"
  )

  // Initial rule settings on creation
  const [accrualType, setAccrualType] = useState("ANNUAL_UPFRONT")
  const [workflowId, setWorkflowId] = useState("none")
  const [minNoticeDays, setMinNoticeDays] = useState("0")
  const [maxConsecutiveDays, setMaxConsecutiveDays] = useState("")
  const [carryOverLimit, setCarryOverLimit] = useState("0")
  const [allowHalfDay, setAllowHalfDay] = useState(true)

  function handleSave() {
    if (editingType) {
      updateTypeMut.mutate(
        {
          id: editingType.id,
          input: {
            name: name.trim(),
            description: description.trim() ? description.trim() : null,
            annualAllowance: Number(allowance) || 0,
            isPaid,
            requiresBalance,
            status: isActive ? "ACTIVE" : "INACTIVE",
          },
        },
        {
          onSuccess: () => {
            onOpenChange(false)
            toast.success(t("types.toast.updated"))
          },
          onError: (err) => notifyApiError(err),
        }
      )
      return
    }

    createTypeMut.mutate(
      {
        code: code.trim().toUpperCase(),
        name: name.trim(),
        description: description.trim() ? description.trim() : null,
        annualAllowance: Number(allowance) || 0,
        isPaid,
        requiresBalance,
        accrualType,
        approvalWorkflowId: workflowId === "none" ? null : workflowId,
        minNoticeDays: Number(minNoticeDays) || 0,
        maxConsecutiveDays: maxConsecutiveDays
          ? Number(maxConsecutiveDays)
          : null,
        carryOverLimit: Number(carryOverLimit) || 0,
        allowHalfDay,
      },
      {
        onSuccess: () => {
          onOpenChange(false)
          toast.success(t("types.toast.created"))
        },
        onError: (err) => notifyApiError(err),
      }
    )
  }

  return (
    <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>
          {editingType ? t("types.dialog.edit_title") : t("types.dialog.create_title")}
        </DialogTitle>
        <DialogDescription>{t("types.dialog.description")}</DialogDescription>
      </DialogHeader>

      <div className="flex flex-col gap-3 py-2">
        {!editingType && (
          <div>
            <Label htmlFor="lt-code">{t("types.form.code")}</Label>
            <Input
              id="lt-code"
              className="mt-1 font-mono uppercase"
              value={code}
              onChange={(e) => setCode(e.target.value)}
              placeholder="ANNUAL"
            />
          </div>
        )}

        <div>
          <Label htmlFor="lt-name">{t("types.form.name")}</Label>
          <Input
            id="lt-name"
            className="mt-1"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder={t("types.form.name_placeholder")}
          />
        </div>

        <div>
          <Label htmlFor="lt-desc">{t("types.form.description")}</Label>
          <Textarea
            id="lt-desc"
            className="mt-1"
            rows={2}
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            placeholder={t("types.form.description_placeholder")}
          />
        </div>

        <div>
          <Label htmlFor="lt-allowance">{t("types.form.allowance")}</Label>
          <Input
            id="lt-allowance"
            type="number"
            min={0}
            step="0.5"
            className="mt-1"
            value={allowance}
            onChange={(e) => setAllowance(e.target.value)}
          />
        </div>

        <div className="flex items-center justify-between pt-1">
          <Label htmlFor="lt-paid">{t("types.form.is_paid")}</Label>
          <Switch id="lt-paid" checked={isPaid} onCheckedChange={setIsPaid} />
        </div>

        <div className="flex items-center justify-between pt-1">
          <Label htmlFor="lt-bal">{t("types.form.requires_balance")}</Label>
          <Switch
            id="lt-bal"
            checked={requiresBalance}
            onCheckedChange={setRequiresBalance}
          />
        </div>

        {editingType ? (
          <div className="flex items-center justify-between pt-1">
            <Label htmlFor="lt-active">{t("types.form.active_status")}</Label>
            <Switch
              id="lt-active"
              checked={isActive}
              onCheckedChange={setIsActive}
            />
          </div>
        ) : (
          <div className="mt-2 flex flex-col gap-3 rounded-lg border border-hair bg-subtle/40 p-3">
            <span className="text-small-2 font-medium text-foreground">
              {t("types.form.initial_rule")}
            </span>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <Label>{t("rules.form.accrual_type")}</Label>
                <Select
                  items={[
                    { value: "ANNUAL_UPFRONT", label: t("rules.accrual.ANNUAL_UPFRONT") },
                    { value: "MONTHLY_ACCRUAL", label: t("rules.accrual.MONTHLY_ACCRUAL") },
                    { value: "NONE", label: t("rules.accrual.NONE") },
                  ]}
                  value={accrualType}
                  onValueChange={(v) => setAccrualType(v ?? "ANNUAL_UPFRONT")}
                >
                  <SelectTrigger className="mt-1">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="ANNUAL_UPFRONT">
                      {t("rules.accrual.ANNUAL_UPFRONT")}
                    </SelectItem>
                    <SelectItem value="MONTHLY_ACCRUAL">
                      {t("rules.accrual.MONTHLY_ACCRUAL")}
                    </SelectItem>
                    <SelectItem value="NONE">{t("rules.accrual.NONE")}</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div>
                <Label>{t("rules.form.workflow")}</Label>
                <Select
                  items={workflowItems}
                  value={workflowId}
                  onValueChange={(v) => setWorkflowId(v ?? "none")}
                >
                  <SelectTrigger className="mt-1">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {workflowItems.map((w) => (
                      <SelectItem key={w.value} value={w.value}>
                        {w.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="grid grid-cols-3 gap-2">
              <div>
                <Label htmlFor="lt-notice">{t("rules.form.min_notice")}</Label>
                <Input
                  id="lt-notice"
                  type="number"
                  min={0}
                  className="mt-1"
                  value={minNoticeDays}
                  onChange={(e) => setMinNoticeDays(e.target.value)}
                />
              </div>
              <div>
                <Label htmlFor="lt-maxc">{t("rules.form.max_consecutive")}</Label>
                <Input
                  id="lt-maxc"
                  type="number"
                  min={1}
                  className="mt-1"
                  placeholder={t("rules.form.unlimited")}
                  value={maxConsecutiveDays}
                  onChange={(e) => setMaxConsecutiveDays(e.target.value)}
                />
              </div>
              <div>
                <Label htmlFor="lt-carry">{t("rules.form.carry_over")}</Label>
                <Input
                  id="lt-carry"
                  type="number"
                  min={0}
                  step="0.5"
                  className="mt-1"
                  value={carryOverLimit}
                  onChange={(e) => setCarryOverLimit(e.target.value)}
                />
              </div>
            </div>

            <div className="flex items-center justify-between">
              <Label htmlFor="lt-halfday">{t("rules.form.allow_half_day")}</Label>
              <Switch
                id="lt-halfday"
                checked={allowHalfDay}
                onCheckedChange={setAllowHalfDay}
              />
            </div>
          </div>
        )}
      </div>

      <DialogFooter>
        <Button variant="outline" onClick={() => onOpenChange(false)}>
          {tCommon("actions.cancel")}
        </Button>
        <Button
          loading={createTypeMut.isPending || updateTypeMut.isPending}
          disabled={(!editingType && !code.trim()) || !name.trim()}
          onClick={handleSave}
        >
          {editingType ? tCommon("actions.save") : t("types.actions.create")}
        </Button>
      </DialogFooter>
    </DialogContent>
  )
}

export function LeaveTypeDialog({
  open,
  editingType,
  workflowItems,
  onOpenChange,
}: LeaveTypeDialogProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      {open && (
        <LeaveTypeDialogContent
          key={editingType?.id ?? "new"}
          editingType={editingType}
          workflowItems={workflowItems}
          onOpenChange={onOpenChange}
        />
      )}
    </Dialog>
  )
}
