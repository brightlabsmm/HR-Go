import { useMemo, useState } from "react"
import { useTranslation } from "react-i18next"
import { useSearchParams } from "react-router"

import { isPlatformPortal } from "@/app/portal"
import { RolesHeroIllustration } from "@/assets/icons/roles-hero-illustration"
import { MotionStack } from "@/components/common/motion-stack"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { TableSkeleton } from "@/components/common/table-skeleton"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { RolePermissionGrantEditor } from "@/features/roles/components/role-permission-grant-editor"
import { usePermissionsQuery, useRolesQuery } from "@/shared/queries/role.query"

export function RoleListPage() {
  const { t } = useTranslation("roles")
  const [searchParams, setSearchParams] = useSearchParams()

  const rolesQuery = useRolesQuery()
  const permissionsQuery = usePermissionsQuery(
    isPlatformPortal() ? undefined : "ORG"
  )

  const roles = useMemo(() => rolesQuery.data ?? [], [rolesQuery.data])
  const allPermissions = useMemo(
    () => permissionsQuery.data?.items ?? [],
    [permissionsQuery.data?.items]
  )

  const queryRoleId = searchParams.get("roleId")
  const [selectedRoleId, setSelectedRoleId] = useState<string | null>(null)

  const activeRoleId = useMemo(() => {
    if (queryRoleId && roles.some((r) => r.id === queryRoleId)) {
      return queryRoleId
    }
    if (selectedRoleId && roles.some((r) => r.id === selectedRoleId)) {
      return selectedRoleId
    }
    return roles[0]?.id ?? null
  }, [roles, queryRoleId, selectedRoleId])

  function handleSelectRole(roleId: string | null) {
    if (!roleId) return
    setSelectedRoleId(roleId)
    setSearchParams((prev) => {
      const next = new URLSearchParams(prev)
      next.set("roleId", roleId)
      return next
    })
  }

  const selectedRole = roles.find((r) => r.id === activeRoleId) ?? null
  const roleItems = useMemo(
    () =>
      roles.map((r) => ({
        value: r.id,
        label: r.roleName,
      })),
    [roles]
  )

  const isPlatform = isPlatformPortal()

  return (
    <MotionStack className="flex flex-col gap-6 pb-10 md:h-full md:min-h-0">
      {/* Top Hero Header with Role Selector & Illustration */}
      <div className="flex flex-col justify-between gap-6 sm:flex-row sm:items-center">
        <div className="flex min-w-0 flex-1 flex-col gap-4">
          <div className="flex flex-col gap-1">
            <h1 className="text-title-1 font-semibold text-foreground">
              {t(isPlatform ? "system_title" : "title", {
                defaultValue: isPlatform ? "Platform roles" : "Roles",
              })}
            </h1>
            <p className="text-body-2 text-muted-foreground">
              {t(isPlatform ? "system_subtitle" : "catalog_subtitle", {
                defaultValue: isPlatform
                  ? "Manage and review role permission across the platform."
                  : "Manage and review role permissions across your organization.",
              })}
            </p>
          </div>

          {roles.length > 0 && (
            <div className="flex max-w-sm flex-col gap-1.5">
              <Select
                items={roleItems}
                value={activeRoleId ?? ""}
                onValueChange={handleSelectRole}
              >
                <SelectTrigger
                  id="role-selector"
                  className="h-11 w-full bg-surface text-body-2 font-medium"
                >
                  <SelectValue
                    placeholder={t("select_role_placeholder", {
                      defaultValue: "Select a role",
                    })}
                  >
                    {selectedRole?.roleName}
                  </SelectValue>
                </SelectTrigger>
                <SelectContent>
                  {roleItems.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          )}
        </div>

        <RolesHeroIllustration className="hidden h-40 w-auto shrink-0 sm:block" />
      </div>

      {/* Main Content */}
      {rolesQuery.isPending ? (
        <TableSkeleton columns={4} rows={8} />
      ) : roles.length === 0 ? (
        <PageEmptyState
          title={t("empty.title", { defaultValue: "No roles yet" })}
          description={t("empty.description", {
            defaultValue: "Roles are provided by the platform.",
          })}
        />
      ) : selectedRole ? (
        <RolePermissionGrantEditor
          key={selectedRole.id}
          role={selectedRole}
          allPermissions={allPermissions}
        />
      ) : null}
    </MotionStack>
  )
}
