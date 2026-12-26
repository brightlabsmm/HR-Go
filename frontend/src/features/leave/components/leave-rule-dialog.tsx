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
import { useUpdateLeaveRuleMutation } from "@/shared/queries/leave.query"
import { toast } from "@/shared/stores/toast.store"

import type { LeaveRule, LeaveType } from "@/shared/services/leave.service"

interface WorkflowOption {
  value: string
  label: string
}

interface LeaveRuleDialogProps {
  leaveType: LeaveType | null
  existingRule?: LeaveRule
  workflowItems: WorkflowOption[]
  onClose: () => void
}

function LeaveRuleDialogContent({
  leaveType,
  existingRule,
  workflowItems,
  onClose,
}: {
  leaveType: LeaveType
  existingRule?: LeaveRule
  workflowItems: WorkflowOption[]
  onClose: () => void
}) {
  const { t } = useTranslation("leave")
  const { t: tCommon } = useTranslation("common")
  const updateRuleMut = useUpdateLeaveRuleMutation()

  const [ruleName, setRuleName] = useState(existingRule?.ruleName ?? "")
  const [workflowId, setWorkflowId] = useState(
    existingRule?.approvalWorkflowId ?? "none"
  )
  const [accrualType, setAccrualType] = useState(
    existingRule?.accrualType ?? "ANNUAL_UPFRONT"
  )
  const [entitlement, setEntitlement] = useState(
    existingRule?.entitlement != null
      ? String(existingRule.entitlement)
      : String(leaveType.annualAllowance)
  )
  const [minNoticeDays, setMinNoticeDays] = useState(
    String(existingRule?.minNoticeDays ?? 0)
  )
  const [maxConsecutiveDays, setMaxConsecutiveDays] = useState(
    existingRule?.maxConsecutiveDays != null
      ? String(existingRule.maxConsecutiveDays)
      : ""
  )
  const [allowHalfDay, setAllowHalfDay] = useState(
    existingRule?.allowHalfDay ?? true
  )
  const [carryOverLimit, setCarryOverLimit] = useState(
    String(existingRule?.carryOverLimit ?? 0)
  )

  function handleSave() {
    updateRuleMut.mutate(
      {
        leaveTypeId: leaveType.id,
        input: {
          ruleName: ruleName.trim() ? ruleName.trim() : null,
          approvalWorkflowId: workflowId === "none" ? "" : workflowId,
          accrualType,
          entitlement: entitlement ? Number(entitlement) : null,
          minNoticeDays: Number(minNoticeDays) || 0,
          maxConsecutiveDays: maxConsecutiveDays
            ? Number(maxConsecutiveDays)
            : null,
          allowHalfDay,
          carryOverLimit: Number(carryOverLimit) || 0,
        },
      },
      {
        onSuccess: () => {
          onClose()
          toast.success(t("rules.toast.saved"))
        },
        onError: (err) => notifyApiError(err),
      }
    )
  }

  return (
    <DialogContent className="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{t("rules.dialog.title")}</DialogTitle>
        <DialogDescription>
          {leaveType.name} ({leaveType.code})
        </DialogDescription>
      </DialogHeader>

      <div className="flex flex-col gap-3 py-2">
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <div>
            <Label htmlFor="lr-name">{t("rules.form.rule_name")}</Label>
            <Input
              id="lr-name"
              className="mt-1"
              value={ruleName}
              onChange={(e) => setRuleName(e.target.value)}
              placeholder={t("rules.form.rule_name_placeholder")}
            />
          </div>
          <div>
            <Label htmlFor="lr-entitlement">{t("rules.form.entitlement")}</Label>
            <Input
              id="lr-entitlement"
              type="number"
              min={0}
              step="0.5"
              className="mt-1"
              value={entitlement}
              onChange={(e) => setEntitlement(e.target.value)}
            />
          </div>
        </div>

        <div>
          <Label>{t("rules.form.workflow")}</Label>
          <Select
            items={workflowItems}
            value={workflowId}
            onValueChange={(v) => setWorkflowId(v ?? "none")}
          >
            <SelectTrigger className="mt-1">
              <SelectValue placeholder={t("rules.form.workflow_placeholder")} />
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

        <div className="grid grid-cols-3 gap-2">
          <div>
            <Label htmlFor="lr-notice">{t("rules.form.min_notice")}</Label>
            <Input
              id="lr-notice"
              type="number"
              min={0}
              className="mt-1"
              value={minNoticeDays}
              onChange={(e) => setMinNoticeDays(e.target.value)}
            />
          </div>
          <div>
            <Label htmlFor="lr-maxc">{t("rules.form.max_consecutive")}</Label>
            <Input
              id="lr-maxc"
              type="number"
              min={1}
              className="mt-1"
              placeholder={t("rules.form.unlimited")}
              value={maxConsecutiveDays}
              onChange={(e) => setMaxConsecutiveDays(e.target.value)}
            />
          </div>
          <div>
            <Label htmlFor="lr-carry">{t("rules.form.carry_over")}</Label>
            <Input
              id="lr-carry"
              type="number"
              min={0}
              step="0.5"
              className="mt-1"
              value={carryOverLimit}
              onChange={(e) => setCarryOverLimit(e.target.value)}
            />
          </div>
        </div>

        <div className="flex items-center justify-between pt-1">
          <Label htmlFor="lr-halfday">{t("rules.form.allow_half_day")}</Label>
          <Switch
            id="lr-halfday"
            checked={allowHalfDay}
            onCheckedChange={setAllowHalfDay}
          />
        </div>
      </div>

      <DialogFooter>
        <Button variant="outline" onClick={onClose}>
          {tCommon("actions.cancel")}
        </Button>
        <Button loading={updateRuleMut.isPending} onClick={handleSave}>
          {t("rules.actions.save")}
        </Button>
      </DialogFooter>
    </DialogContent>
  )
}

export function LeaveRuleDialog({
  leaveType,
  existingRule,
  workflowItems,
  onClose,
}: LeaveRuleDialogProps) {
  return (
    <Dialog open={Boolean(leaveType)} onOpenChange={(open) => !open && onClose()}>
      {leaveType && (
        <LeaveRuleDialogContent
          key={leaveType.id}
          leaveType={leaveType}
          existingRule={existingRule}
          workflowItems={workflowItems}
          onClose={onClose}
        />
      )}
    </Dialog>
  )
}
