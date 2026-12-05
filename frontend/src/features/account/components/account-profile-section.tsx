import { useState } from "react"
import { CheckIcon, PencilIcon } from "lucide-react"
import { useTranslation } from "react-i18next"

import { DetailActionButton } from "@/components/common/detail-action-button"
import { DetailList } from "@/components/common/detail-list"
import { FormSkeleton } from "@/components/common/form-skeleton"
import { SplitSectionCard } from "@/components/common/split-section-card"
import { StatusBadge } from "@/components/common/status-badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { toast } from "@/shared/stores/toast.store"

import type { AuthProfile } from "@/shared/services/auth.service"

interface AccountProfileSectionProps {
  user?: AuthProfile
  isLoading?: boolean
  isPlatform?: boolean
  isEditing?: boolean
  onEditingChange: (isEditing: boolean) => void
}

interface ReadOnlyFieldProps {
  id: string
  label: string
  value?: string | null
  hint?: string
}

function ReadOnlyField({ id, label, value, hint }: ReadOnlyFieldProps) {
  return (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor={id} className="text-small-2 text-muted-foreground">
        {label}
      </Label>
      <Input id={id} value={value ?? ""} disabled readOnly />
      {hint ? <p className="text-small-2 text-muted-foreground">{hint}</p> : null}
    </div>
  )
}

export function AccountProfileSection({
  user,
  isLoading = false,
  isPlatform = false,
  isEditing = false,
  onEditingChange,
}: AccountProfileSectionProps) {
  const { t } = useTranslation("account")
  const { t: tCommon } = useTranslation("common")
  const fullName = user?.fullName ?? ""
  const email = user?.email ?? ""
  const [draftName, setDraftName] = useState(fullName)
  const [draftEmail, setDraftEmail] = useState(email)

  const isDirty =
    isEditing && (draftName.trim() !== fullName || draftEmail.trim() !== email)
  const statusBadge = user?.status ? <StatusBadge status={user.status} /> : null

  function handleSaveChanges() {
    onEditingChange(false)
    toast.info(t("profile_edit_coming_soon"))
  }

  const viewItems = isPlatform
    ? [
        { label: t("name"), value: fullName },
        { label: t("email"), value: email },
        { label: t("status"), value: statusBadge },
      ]
    : [
        { label: t("name"), value: fullName },
        { label: t("employee_code"), value: user?.employeeCode },
        { label: t("organization"), value: user?.organizationName },
        { label: t("status"), value: statusBadge },
        ...(email ? [{ label: t("email"), value: email }] : []),
      ]

  const emailField = isPlatform ? (
    <div className="flex flex-col gap-1.5">
      <Label htmlFor="account-email" className="text-small-2 text-muted-foreground">
        {t("email")}
      </Label>
      <Input
        id="account-email"
        type="email"
        value={draftEmail}
        onChange={(event) => setDraftEmail(event.target.value)}
      />
    </div>
  ) : (
    <>
      <ReadOnlyField
        id="account-employee-code"
        label={t("employee_code")}
        value={user?.employeeCode}
        hint={t("employee_code_hint")}
      />
      <ReadOnlyField
        id="account-organization"
        label={t("organization")}
        value={user?.organizationName}
      />
    </>
  )

  const editForm = (
    <div className="grid grid-cols-1 gap-5 sm:grid-cols-2">
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="account-name" className="text-small-2 text-muted-foreground">
          {t("name")}
        </Label>
        <Input
          id="account-name"
          value={draftName}
          autoFocus
          onChange={(event) => setDraftName(event.target.value)}
        />
      </div>
      {emailField}
      <div className="flex flex-col gap-1.5">
        <span className="text-small-2 text-muted-foreground">{t("status")}</span>
        <div className="flex h-input items-center">{statusBadge ?? "—"}</div>
      </div>
    </div>
  )

  const viewContent = (
    <div className="flex flex-col gap-6">
      <DetailList columns={2} items={viewItems} />
      <DetailActionButton
        tone="primary"
        className="w-fit md:hidden"
        onClick={() => onEditingChange(true)}
      >
        <PencilIcon />
        {tCommon("actions.edit")}
      </DetailActionButton>
    </div>
  )

  const footer = isEditing ? (
    <>
      <Button type="button" variant="outline" onClick={() => onEditingChange(false)}>
        {tCommon("actions.cancel")}
      </Button>
      <Button type="button" disabled={!isDirty} onClick={handleSaveChanges}>
        <CheckIcon />
        {t("save_changes")}
      </Button>
    </>
  ) : null

  return (
    <SplitSectionCard
      title={t("sections.profile")}
      description={
        isPlatform
          ? t("sections.profile_description_platform")
          : t("sections.profile_description")
      }
      isHighlighted={isEditing}
      footer={footer}
    >
      {isLoading ? <FormSkeleton fields={4} columns={2} /> : null}
      {!isLoading && isEditing ? editForm : null}
      {!isLoading && !isEditing ? viewContent : null}
    </SplitSectionCard>
  )
}
