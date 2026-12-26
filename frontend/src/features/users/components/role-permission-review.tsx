import { CheckIcon } from "lucide-react"
import { useTranslation } from "react-i18next"

import { ToneBadge } from "@/components/common/tone-badge"
import { groupPermissions } from "@/features/roles/group-permissions"
import {
  splitPermission,
  usePermissionLabels,
} from "@/features/roles/use-permission-labels"

import type { Role } from "@/shared/services/role.service"

interface RolePermissionReviewProps {
  role?: Role | null
  layout?: "columns" | "rows"
}

export function RolePermissionReview({
  role = null,
  layout = "columns",
}: RolePermissionReviewProps) {
  const { t } = useTranslation("users")
  const { resourceLabel, actionLabel } = usePermissionLabels()
  const groups = role ? groupPermissions([role]) : []

  if (!role) {
    return (
      <p className="text-small-1 text-muted-foreground">{t("permissions.empty")}</p>
    )
  }

  if (groups.length === 0) {
    return (
      <p className="text-small-1 text-muted-foreground">{t("permissions.none")}</p>
    )
  }

  if (layout === "rows") {
    return (
      <div className="flex flex-col divide-y divide-hair">
        {groups.map((group) => (
          <div
            key={group.resource}
            className="flex flex-col gap-2 py-3 first:pt-0 last:pb-0 sm:flex-row sm:items-center sm:gap-6"
          >
            <p className="text-small-1 font-medium text-foreground sm:w-36 sm:shrink-0">
              {resourceLabel(group.resource)}
            </p>
            <ul className="flex flex-wrap gap-1.5">
              {group.permissions.map((permission) => (
                <li key={permission.code}>
                  <ToneBadge tone="brand" className="rounded-md">
                    <CheckIcon className="size-3" aria-hidden />
                    {actionLabel(splitPermission(permission.code).action)}
                  </ToneBadge>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    )
  }

  return (
    <div className="grid gap-5 sm:grid-cols-2">
      {groups.map((group) => {
        const actions = group.permissions
          .map((permission) => actionLabel(splitPermission(permission.code).action))
          .join(", ")

        return (
          <div key={group.resource} className="flex min-w-0 flex-col gap-1.5">
            <p className="text-small-2 font-medium text-muted-foreground">
              {resourceLabel(group.resource)}
            </p>
            <p className="text-body-2 text-foreground">{actions}</p>
          </div>
        )
      })}
    </div>
  )
}
