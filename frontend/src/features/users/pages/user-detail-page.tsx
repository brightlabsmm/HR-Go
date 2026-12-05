import { useState } from "react"
import { CheckCircleIcon, MailIcon, PencilIcon, ShieldCheckIcon, UserXIcon } from "lucide-react"
import { useTranslation } from "react-i18next"
import { useNavigate, useParams } from "react-router"

import { isPlatformPortal } from "@/app/portal"
import { ConfirmDialog } from "@/components/common/confirm-dialog"
import { DetailActionButton } from "@/components/common/detail-action-button"
import { DetailList } from "@/components/common/detail-list"
import { FormSkeleton } from "@/components/common/form-skeleton"
import { MotionStack } from "@/components/common/motion-stack"
import { NotFoundState } from "@/components/common/not-found-state"
import { SplitSectionCard } from "@/components/common/split-section-card"
import { StatusBadge } from "@/components/common/status-badge"
import { ToneBadge } from "@/components/common/tone-badge"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Skeleton } from "@/components/ui/skeleton"
import { RolePermissionReview } from "@/features/users/components/role-permission-review"
import { UserDetailHeader } from "@/features/users/components/user-detail-header"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useCurrentUserQuery } from "@/shared/queries/auth.query"
import { useRolesQuery } from "@/shared/queries/role.query"
import {
  useDeactivateUserMutation,
  useReactivateUserMutation,
  useUserQuery,
} from "@/shared/queries/user.query"
import { formatDateTime } from "@/util/format-date"
import { getInitials } from "@/util/initials"

export function UserDetailPage() {
  const { t, i18n } = useTranslation("users")
  const { t: tCommon } = useTranslation("common")
  const navigate = useNavigate()
  const { id = "" } = useParams()
  const userQuery = useUserQuery(id)
  const meQuery = useCurrentUserQuery()
  const { can } = usePermissions()
  const isPlatform = isPlatformPortal()
  const canUpdate = isPlatform
    ? can("platform.user.update")
    : can("org.user.update") || can("org.role.assign")
  const canDeactivate = isPlatform
    ? can("platform.user.deactivate")
    : can("org.user.deactivate") || can("org.role.assign")
  const deactivateMutation = useDeactivateUserMutation()
  const reactivateMutation = useReactivateUserMutation()
  const [showDeactivateDialog, setShowDeactivateDialog] = useState(false)
  const [showReactivateDialog, setShowReactivateDialog] = useState(false)
  const rolesQuery = useRolesQuery()
  const user = userQuery.data
  const isSelf = meQuery.data?.id === id
  const isInactive = user?.status.toUpperCase() === "INACTIVE"
  const assignedRole =
    rolesQuery.data?.find(
      (role) => role.roleCode === user?.roles[0]?.roleCode
    ) ?? null
  const roleName = assignedRole?.roleName ?? user?.roles[0]?.roleName

  if (!user && userQuery.isFetched) {
    return (
      <NotFoundState backTo="/users" backLabel={t("title")} description={t("not_found")} />
    )
  }

  const name = user?.fullName ?? ""
  const roleBadge = roleName ? (
    <ToneBadge tone="brand">
      <ShieldCheckIcon className="size-3.5" aria-hidden />
      {roleName}
    </ToneBadge>
  ) : null
  const profileItems = [
    { label: t("form.full_name"), value: user?.fullName },
    { label: t("form.email"), value: user?.email },
    {
      label: t("last_login_at"),
      value: user ? formatDateTime(user.lastLoginAt, i18n.language) : null,
    },
    {
      label: t("columns.status"),
      value: user ? <StatusBadge status={user.status} /> : null,
    },
  ]

  const avatar = userQuery.isPending ? (
    <Skeleton className="size-14 rounded-xl sm:size-16" />
  ) : (
    <Avatar className="size-14 rounded-xl after:rounded-xl sm:size-16">
      <AvatarFallback className="rounded-xl bg-accent text-body-1 font-semibold text-accent-foreground sm:text-subtitle-2">
        {getInitials(...name.split(" "))}
      </AvatarFallback>
    </Avatar>
  )

  const headerDescription = user ? (
    <div className="flex flex-col items-start gap-2">
      <span className="inline-flex min-w-0 items-center gap-1.5 break-all">
        <MailIcon className="size-4 shrink-0" aria-hidden />
        {user.email}
      </span>
      {roleBadge}
    </div>
  ) : null

  const actions = (
    <>
      {canUpdate ? (
        <DetailActionButton
          tone="primary"
          className="max-sm:flex-1"
          onClick={() => void navigate(`/users/${id}/edit`)}
        >
          <PencilIcon />
          {tCommon("actions.edit")}
        </DetailActionButton>
      ) : null}
      {canUpdate && user && isInactive && !isSelf ? (
        <DetailActionButton
          tone="success"
          className="max-sm:flex-1"
          loading={reactivateMutation.isPending}
          onClick={() => setShowReactivateDialog(true)}
        >
          <CheckCircleIcon />
          {t("detail.reactivate")}
        </DetailActionButton>
      ) : null}
      {canDeactivate && user && !isInactive && !isSelf ? (
        <DetailActionButton
          tone="destructive"
          className="max-sm:flex-1"
          onClick={() => setShowDeactivateDialog(true)}
        >
          <UserXIcon />
          {t("detail.deactivate")}
        </DetailActionButton>
      ) : null}
    </>
  )

  return (
    <MotionStack className="flex flex-col gap-6 pb-2">
      <UserDetailHeader
        userId={id}
        leading={avatar}
        description={headerDescription}
        actions={actions}
      />
      <SplitSectionCard
        title={t("sections.profile")}
        description={t("sections.profile_description")}
      >
        {userQuery.isPending ? (
          <FormSkeleton fields={4} columns={2} />
        ) : (
          <DetailList columns={2} items={profileItems} />
        )}
      </SplitSectionCard>
      <SplitSectionCard
        title={t("sections.access")}
        description={t("sections.access_description")}
      >
        {userQuery.isPending ? (
          <FormSkeleton fields={2} columns={1} />
        ) : (
          <div className="flex flex-col gap-6">
            <DetailList items={[{ label: t("form.role"), value: roleBadge }]} />
            <div className="flex flex-col gap-3">
              <h3 className="text-small-2 font-medium text-muted-foreground">
                {t("form.permissions")}
              </h3>
              <RolePermissionReview role={assignedRole} layout="rows" />
            </div>
          </div>
        )}
      </SplitSectionCard>
      <ConfirmDialog
        open={showDeactivateDialog}
        title={t("deactivate.title")}
        description={t("deactivate.description")}
        confirmLabel={t("deactivate.confirm")}
        confirmVariant="destructive"
        illustration="suspend"
        isPending={deactivateMutation.isPending}
        onOpenChange={setShowDeactivateDialog}
        onConfirm={() => {
          deactivateMutation.mutate(id, {
            onSuccess: () => setShowDeactivateDialog(false),
          })
        }}
      />
      <ConfirmDialog
        open={showReactivateDialog}
        title={t("reactivate.title")}
        description={t("reactivate.description")}
        confirmLabel={t("reactivate.confirm")}
        isPending={reactivateMutation.isPending}
        onOpenChange={setShowReactivateDialog}
        onConfirm={() => {
          reactivateMutation.mutate(id, {
            onSuccess: () => setShowReactivateDialog(false),
          })
        }}
      />
    </MotionStack>
  )
}
