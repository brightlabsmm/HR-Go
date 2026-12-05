import { useState } from "react"
import { cn } from "cn"
import {
  LockIcon,
  PencilIcon,
  SaveIcon,
  ShieldCheckIcon,
  UserIcon,
} from "lucide-react"
import { useTranslation } from "react-i18next"

import { isPlatformPortal } from "@/app/portal"
import { AccountHeroIllustration } from "@/assets/icons/account-hero-illustration"
import { FormActions } from "@/components/common/form-actions"
import { FormSkeleton } from "@/components/common/form-skeleton"
import { StatusBadge } from "@/components/common/status-badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { AccountPasswordForm } from "@/features/account/components/account-password-form"
import { useCurrentUserQuery } from "@/shared/queries/auth.query"
import { toast } from "@/shared/stores/toast.store"
import { getInitials } from "@/util/initials"

type AccountTab = "profile" | "role" | "security"

const PASSWORD_FORM_ID = "account-password-form"

function formatPermissionLabel(code: string) {
  const parts = code.split(".").filter(Boolean)
  const relevant = parts.length > 2 ? parts.slice(1) : parts
  return relevant
    .join(" ")
    .replace(/[_-]+/g, " ")
    .replace(/\b\w/g, (char) => char.toUpperCase())
}

function ProfileInfoRow({
  label,
  value,
}: {
  label: string
  value?: string | null
}) {
  return (
    <div className="flex flex-col gap-1">
      <span className="text-small-2 font-medium text-muted-foreground">
        {label}
      </span>
      <span className="text-small-1 font-semibold text-foreground break-words">
        {value?.trim() ? value : "—"}
      </span>
    </div>
  )
}

export function AccountPage() {
  const { t } = useTranslation("account")
  const { t: tCommon } = useTranslation("common")
  const { data: user, isPending } = useCurrentUserQuery()
  const isPlatform = isPlatformPortal()

  const [activeTab, setActiveTab] = useState<AccountTab>("profile")
  const [isEditingProfile, setIsEditingProfile] = useState(false)
  const [draftName, setDraftName] = useState("")
  const [draftEmail, setDraftEmail] = useState("")

  const [isChangingPassword, setIsChangingPassword] = useState(false)
  const [isPasswordDirty, setIsPasswordDirty] = useState(false)
  const [isPasswordPending, setIsPasswordPending] = useState(false)

  const fullName = user?.fullName ?? ""
  const email = user?.email ?? ""
  const roles = user?.roles ?? []
  const permissions = user?.permissions ?? []
  const primaryRoleName = roles.map((r) => r.roleName).join(", ")
  const initials = getInitials(fullName || email || "U")

  const isProfileDirty =
    isEditingProfile &&
    (draftName.trim() !== fullName || draftEmail.trim() !== email)

  function startEditingProfile() {
    setDraftName(fullName)
    setDraftEmail(email)
    setIsEditingProfile(true)
  }

  function handleTabChange(nextTab: AccountTab) {
    setActiveTab(nextTab)
    if (nextTab !== "profile") {
      setIsEditingProfile(false)
    }
    if (nextTab !== "security") {
      setIsChangingPassword(false)
      setIsPasswordDirty(false)
    }
  }

  function handleCancel() {
    if (activeTab === "profile" && isEditingProfile) {
      setIsEditingProfile(false)
      setDraftName(fullName)
      setDraftEmail(email)
    } else if (activeTab === "security" && isChangingPassword) {
      setIsChangingPassword(false)
      setIsPasswordDirty(false)
    }
  }

  function handleSaveProfile() {
    setIsEditingProfile(false)
    toast.info(t("profile_edit_coming_soon"))
  }

  const tabs: Array<{
    id: AccountTab
    label: string
    icon: typeof UserIcon
  }> = [
    {
      id: "profile",
      label: t("sections.profile"),
      icon: UserIcon,
    },
    {
      id: "role",
      label: isPlatform
        ? t("sections.platform_role")
        : t("sections.organization_role"),
      icon: ShieldCheckIcon,
    },
    ...(!isPlatform
      ? [
          {
            id: "security" as const,
            label: t("sections.security"),
            icon: LockIcon,
          },
        ]
      : []),
  ]

  const isCancelDisabled =
    isPasswordPending ||
    (activeTab === "profile" && !isEditingProfile) ||
    activeTab === "role" ||
    (activeTab === "security" && !isChangingPassword)

  const canSubmitPassword =
    activeTab === "security" && isChangingPassword && isPasswordDirty
  const canSaveProfile = activeTab === "profile" && isProfileDirty

  return (
    <section className="flex min-h-full flex-1 flex-col gap-6">
      <div className="relative flex flex-col gap-5 pt-1">
        <h1 className="text-title-1 font-bold tracking-[-0.02em] text-foreground">
          {t("title")}
        </h1>

        <div className="relative flex items-center rounded-lg bg-accent px-2 md:pr-56">
          <div
            role="tablist"
            aria-label={t("title")}
            className="flex flex-wrap items-center gap-1"
          >
            {tabs.map((tab) => {
              const Icon = tab.icon
              const isActive = activeTab === tab.id
              return (
                <button
                  key={tab.id}
                  type="button"
                  role="tab"
                  aria-selected={isActive}
                  onClick={() => handleTabChange(tab.id)}
                  className={cn(
                    "inline-flex cursor-pointer items-center gap-2 border-b-2 px-4 py-3 text-xl font-semibold transition-colors",
                    isActive
                      ? "border-primary text-primary"
                      : "border-transparent text-dark-grey hover:text-foreground"
                  )}
                >
                  <Icon className="size-4.5" aria-hidden />
                  <span>{tab.label}</span>
                </button>
              )
            })}
          </div>
        </div>

        <AccountHeroIllustration className="pointer-events-none hidden select-none md:block md:absolute md:right-4 md:bottom-0 md:h-38 md:w-auto" />
      </div>

      {activeTab === "profile" ? (
        <div className="rounded-lg border border-border bg-surface p-6 sm:p-8">
          <div className="flex flex-wrap items-start justify-between gap-4">
            <div>
              <h2 className="text-subtitle-2 font-bold text-foreground">
                {t("sections.profile")}
              </h2>
              <p className="mt-1 text-small-1 text-muted-foreground">
                {isPlatform
                  ? t("sections.profile_description_platform")
                  : t("sections.profile_description")}
              </p>
            </div>
            {!isPending && !isEditingProfile ? (
              <Button type="button" onClick={startEditingProfile}>
                <PencilIcon />
                {t("edit_profile")}
              </Button>
            ) : null}
          </div>

          {isPending ? (
            <div className="mt-8">
              <FormSkeleton fields={4} columns={2} />
            </div>
          ) : isEditingProfile ? (
            <div className="mt-8 grid grid-cols-1 gap-5 md:grid-cols-2">
              <div className="flex flex-col gap-1.5">
                <Label
                  htmlFor="account-name"
                  className="text-small-1 font-semibold text-foreground"
                >
                  {t("name")}
                </Label>
                <Input
                  id="account-name"
                  value={draftName}
                  autoFocus
                  onChange={(event) => setDraftName(event.target.value)}
                />
              </div>
              {isPlatform ? (
                <div className="flex flex-col gap-1.5">
                  <Label
                    htmlFor="account-email"
                    className="text-small-1 font-semibold text-foreground"
                  >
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
                  <div className="flex flex-col gap-1.5">
                    <Label
                      htmlFor="account-employee-code"
                      className="text-small-1 font-semibold text-foreground"
                    >
                      {t("employee_code")}
                    </Label>
                    <Input
                      id="account-employee-code"
                      value={user?.employeeCode ?? ""}
                      disabled
                      readOnly
                    />
                  </div>
                  <div className="flex flex-col gap-1.5">
                    <Label
                      htmlFor="account-organization"
                      className="text-small-1 font-semibold text-foreground"
                    >
                      {t("organization")}
                    </Label>
                    <Input
                      id="account-organization"
                      value={user?.organizationName ?? ""}
                      disabled
                      readOnly
                    />
                  </div>
                </>
              )}
            </div>
          ) : (
            <div className="mt-8 grid grid-cols-1 gap-8 md:grid-cols-3 md:divide-x md:divide-border">
              <div className="flex flex-col items-center justify-center text-center md:pr-6">
                <div className="relative">
                  <div className="flex size-28 items-center justify-center rounded-lg bg-accent text-title-1 font-bold text-foreground">
                    {initials}
                  </div>
                  <button
                    type="button"
                    aria-label={t("edit_profile")}
                    onClick={startEditingProfile}
                    className="absolute -right-2.5 -bottom-2.5 flex size-8 cursor-pointer items-center justify-center rounded-full border border-primary/40 bg-surface text-primary shadow-sm transition-colors hover:bg-accent"
                  >
                    <PencilIcon className="size-3.5" aria-hidden />
                  </button>
                </div>
                <p className="mt-4 text-body-1 font-bold text-foreground">
                  {fullName || "—"}
                </p>
                {user?.status ? (
                  <StatusBadge status={user.status} className="mt-2.5" />
                ) : null}
              </div>

              <div className="flex flex-col justify-center gap-5 md:pl-8">
                <ProfileInfoRow label={t("name")} value={fullName} />
                <ProfileInfoRow
                  label={email ? t("email") : t("employee_code")}
                  value={email || user?.employeeCode}
                />
                <ProfileInfoRow
                  label={t("role", "Role")}
                  value={primaryRoleName}
                />
              </div>

              <div className="flex flex-col justify-center gap-5 md:pl-8">
                {!isPlatform ? (
                  <>
                    <ProfileInfoRow
                      label={t("employee_code")}
                      value={user?.employeeCode}
                    />
                    <ProfileInfoRow
                      label={t("organization")}
                      value={user?.organizationName}
                    />
                  </>
                ) : (
                  <ProfileInfoRow
                    label={t("email")}
                    value={email}
                  />
                )}
                <ProfileInfoRow
                  label={t("status")}
                  value={
                    user?.status
                      ? tCommon(`status.${user.status.toLowerCase()}`, {
                          defaultValue: user.status,
                        })
                      : undefined
                  }
                />
              </div>
            </div>
          )}
        </div>
      ) : null}

      {activeTab === "role" ? (
        <div className="rounded-lg border border-border bg-surface p-6 sm:p-8">
          <div>
            <h2 className="text-subtitle-2 font-bold text-foreground">
              {isPlatform
                ? t("sections.platform_role")
                : t("sections.organization_role")}
            </h2>
            <p className="mt-1 text-small-1 text-muted-foreground">
              {isPlatform
                ? t("sections.platform_role_description")
                : t("sections.organization_role_description")}
            </p>
          </div>

          {isPending ? (
            <div className="mt-8 flex flex-wrap gap-3">
              <Skeleton className="h-9 w-40 rounded-lg" />
              <Skeleton className="h-9 w-36 rounded-full" />
              <Skeleton className="h-9 w-36 rounded-full" />
            </div>
          ) : (
            <div className="mt-8 grid grid-cols-1 gap-8 md:grid-cols-[240px_minmax(0,1fr)] md:divide-x md:divide-border">
              <div className="flex flex-col gap-1.5 md:pr-6">
                <span className="text-small-2 font-medium text-muted-foreground">
                  {t("role", "Role")}
                </span>
                <p className="text-body-2 font-bold text-foreground">
                  {primaryRoleName || "—"}
                </p>
              </div>

              <div className="flex flex-col gap-3 md:pl-8">
                <span className="text-small-2 font-medium text-muted-foreground">
                  {t("permission", "Permission")}
                </span>
                {permissions.length > 0 ? (
                  <div className="flex flex-wrap gap-2.5">
                    {permissions.map((perm) => (
                      <span
                        key={perm}
                        className="inline-flex items-center rounded-full bg-accent px-4 py-1.5 text-small-1 font-medium text-primary"
                      >
                        {formatPermissionLabel(perm)}
                      </span>
                    ))}
                  </div>
                ) : (
                  <p className="text-small-1 text-muted-foreground">—</p>
                )}
              </div>
            </div>
          )}
        </div>
      ) : null}

      {activeTab === "security" && !isPlatform ? (
        <div className="rounded-lg border border-border bg-surface p-6 sm:p-8">
          <div>
            <h2 className="text-subtitle-2 font-bold text-foreground">
              {t("sections.security")}
            </h2>
            <p className="mt-1 text-small-1 text-muted-foreground">
              {t("sections.security_description")}
            </p>
          </div>

          {!isChangingPassword ? (
            <div className="flex items-center justify-center py-12">
              <Button
                type="button"
                onClick={() => setIsChangingPassword(true)}
              >
                <LockIcon />
                {t("change_password.submit", "Change Password")}
              </Button>
            </div>
          ) : (
            <div className="mt-6">
              <AccountPasswordForm
                formId={PASSWORD_FORM_ID}
                onPendingChange={setIsPasswordPending}
                onDirtyChange={setIsPasswordDirty}
                onSuccess={() => {
                  setIsChangingPassword(false)
                  setIsPasswordDirty(false)
                }}
              />
            </div>
          )}
        </div>
      ) : null}

      <FormActions>
        <Button
          type="button"
          variant="outline"
          disabled={isCancelDisabled}
          onClick={handleCancel}
        >
          {tCommon("actions.cancel")}
        </Button>
        {activeTab === "security" && isChangingPassword ? (
          <Button
            type="submit"
            form={PASSWORD_FORM_ID}
            disabled={!canSubmitPassword}
            loading={isPasswordPending}
          >
            <SaveIcon />
            {t("save_changes")}
          </Button>
        ) : (
          <Button
            type="button"
            disabled={!canSaveProfile}
            onClick={handleSaveProfile}
          >
            <SaveIcon />
            {t("save_changes")}
          </Button>
        )}
      </FormActions>
    </section>
  )
}
