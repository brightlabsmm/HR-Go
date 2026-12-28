import { useMemo, useState } from "react"
import { cn } from "@/lib/utils"
import {
  Building2Icon,
  CheckIcon,
  ChevronDownIcon,
  ChevronUpIcon,
  LayersIcon,
  LayoutListIcon,
  MinusIcon,
  SaveIcon,
  SettingsIcon,
} from "lucide-react"
import { useTranslation } from "react-i18next"

import { isPlatformPortal } from "@/app/portal"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { Button } from "@/components/ui/button"
import {
  groupPermissionsByGrouping,
  resolvePermissionGrouping,
} from "@/features/roles/group-permissions"
import { usePermissionLabels } from "@/features/roles/use-permission-labels"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useUpdateRolePermissionsMutation } from "@/shared/queries/role.query"
import { toast } from "@/shared/stores/toast.store"

import type { Permission, Role } from "@/shared/services/role.service"

interface RolePermissionGrantEditorProps {
  role: Role
  allPermissions: Permission[]
}

const ACTION_ORDER: Record<string, number> = {
  read: 1,
  create: 2,
  update: 3,
  status_update: 4,
  assign: 5,
  deactivate: 6,
  delete: 7,
}

function resolvePermissionScope(p: {
  code: string
  scope?: string
}): "PLATFORM" | "ORG" {
  if (p.scope && p.scope.toUpperCase() === "ORG") return "ORG"
  if (p.scope && p.scope.toUpperCase() === "PLATFORM") return "PLATFORM"
  if (p.code.toLowerCase().startsWith("org.")) return "ORG"
  return "PLATFORM"
}

function sortPermissions(perms: Permission[]): Permission[] {
  return [...perms].sort((a, b) => {
    const actA = a.action?.toLowerCase().replaceAll(".", "_") || ""
    const actB = b.action?.toLowerCase().replaceAll(".", "_") || ""
    const orderA = ACTION_ORDER[actA] ?? 99
    const orderB = ACTION_ORDER[actB] ?? 99
    if (orderA !== orderB) return orderA - orderB
    return a.code.localeCompare(b.code)
  })
}

export function RolePermissionGrantEditor({
  role,
  allPermissions,
}: RolePermissionGrantEditorProps) {
  const { t } = useTranslation("roles")
  const { t: tCommon } = useTranslation("common")
  const { groupingLabel, permissionLabel } = usePermissionLabels()
  const updateMutation = useUpdateRolePermissionsMutation()
  const isPlatform = isPlatformPortal()
  const { can } = usePermissions()
  const canManage = isPlatform && can("platform.role.assign")

  const [activeTab, setActiveTab] = useState<"overview" | "manage">("overview")
  const [activeScope, setActiveScope] = useState<"PLATFORM" | "ORG">(
    isPlatform ? "PLATFORM" : "ORG"
  )

  const [selectedIds, setSelectedIds] = useState<Set<string>>(
    () => new Set(role.permissions.map((p) => p.id))
  )

  const initialIds = useMemo(
    () => new Set(role.permissions.map((p) => p.id)),
    [role.permissions]
  )

  const isDirty = useMemo(() => {
    if (selectedIds.size !== initialIds.size) return true
    for (const id of selectedIds) {
      if (!initialIds.has(id)) return true
    }
    return false
  }, [selectedIds, initialIds])

  const platformPermissions = useMemo(
    () =>
      allPermissions.filter((p) => resolvePermissionScope(p) === "PLATFORM"),
    [allPermissions]
  )

  const orgPermissions = useMemo(
    () => allPermissions.filter((p) => resolvePermissionScope(p) === "ORG"),
    [allPermissions]
  )

  const platformGroups = useMemo(
    () =>
      groupPermissionsByGrouping(platformPermissions).map((g) => ({
        ...g,
        permissions: sortPermissions(g.permissions),
      })),
    [platformPermissions]
  )

  const orgGroups = useMemo(
    () =>
      groupPermissionsByGrouping(orgPermissions).map((g) => ({
        ...g,
        permissions: sortPermissions(g.permissions),
      })),
    [orgPermissions]
  )

  const visibleGroups = activeScope === "PLATFORM" ? platformGroups : orgGroups

  // Expand the first group in each scope by default (like the design mockup)
  const [expandedGroups, setExpandedGroups] = useState<Set<string>>(() => {
    const initial = new Set<string>()
    if (platformGroups[0]) {
      initial.add(`PLATFORM:${platformGroups[0].grouping}`)
    }
    if (orgGroups[0]) {
      initial.add(`ORG:${orgGroups[0].grouping}`)
    }
    return initial
  })

  // Currently selected/granted permissions for the Overview table
  const grantedPermissions = useMemo(() => {
    const source = allPermissions.length > 0 ? allPermissions : role.permissions
    const list = source.filter((p) => selectedIds.has(p.id))
    return sortPermissions(list).sort((a, b) => {
      const scopeA = resolvePermissionScope(a)
      const scopeB = resolvePermissionScope(b)
      if (scopeA !== scopeB) return scopeA.localeCompare(scopeB)

      const groupA = resolvePermissionGrouping(a)
      const groupB = resolvePermissionGrouping(b)
      const cmp = groupA.localeCompare(groupB)
      if (cmp !== 0) return cmp
      return a.code.localeCompare(b.code)
    })
  }, [allPermissions, role.permissions, selectedIds])

  const platformSelectedCount = useMemo(
    () => platformPermissions.filter((p) => selectedIds.has(p.id)).length,
    [platformPermissions, selectedIds]
  )

  const orgSelectedCount = useMemo(
    () => orgPermissions.filter((p) => selectedIds.has(p.id)).length,
    [orgPermissions, selectedIds]
  )

  function togglePermission(id: string) {
    setSelectedIds((prev) => {
      const next = new Set(prev)
      if (next.has(id)) {
        next.delete(id)
      } else {
        next.add(id)
      }
      return next
    })
  }

  function toggleGroupPermissions(permissions: Permission[]) {
    const allChecked = permissions.every((p) => selectedIds.has(p.id))
    setSelectedIds((prev) => {
      const next = new Set(prev)
      for (const p of permissions) {
        if (allChecked) {
          next.delete(p.id)
        } else {
          next.add(p.id)
        }
      }
      return next
    })
  }

  function toggleGroupExpanded(key: string) {
    setExpandedGroups((prev) => {
      const next = new Set(prev)
      if (next.has(key)) {
        next.delete(key)
      } else {
        next.add(key)
      }
      return next
    })
  }

  function handleReset() {
    setSelectedIds(new Set(role.permissions.map((p) => p.id)))
  }

  async function handleSave() {
    try {
      await updateMutation.mutateAsync({
        roleId: role.id,
        permissionIds: Array.from(selectedIds),
      })
      toast.success(
        t("save_success", {
          defaultValue: "Role permissions updated successfully.",
        })
      )
    } catch {
      // Handled globally
    }
  }

  const currentTab = canManage ? activeTab : "overview"

  return (
    <div className="flex flex-col gap-5">
      {/* Tabs Bar (Platform Portal, only with permission to assign) */}
      {canManage && (
        <div
          role="tablist"
          className="flex items-center gap-6 rounded-xl border border-border bg-surface px-5 shadow-sm"
        >
          <button
            type="button"
            role="tab"
            aria-selected={currentTab === "overview"}
            onClick={() => setActiveTab("overview")}
            className={cn(
              "-mb-px inline-flex cursor-pointer items-center gap-2 border-b-2 px-1 py-3.5 text-small-1 font-medium transition-colors outline-none",
              currentTab === "overview"
                ? "border-primary text-primary"
                : "border-transparent text-muted-foreground hover:text-foreground"
            )}
          >
            <LayoutListIcon className="size-4" />
            {t("tabs.overview", { defaultValue: "Overview" })}
          </button>

          <button
            type="button"
            role="tab"
            aria-selected={currentTab === "manage"}
            onClick={() => setActiveTab("manage")}
            className={cn(
              "-mb-px inline-flex cursor-pointer items-center gap-2 border-b-2 px-1 py-3.5 text-small-1 font-medium transition-colors outline-none",
              currentTab === "manage"
                ? "border-primary text-primary"
                : "border-transparent text-muted-foreground hover:text-foreground"
            )}
          >
            <SettingsIcon className="size-4" />
            {t("tabs.manage_permission", { defaultValue: "Manage Permission" })}
          </button>
        </div>
      )}

      {/* Tab Panel Card */}
      <div className="rounded-xl border border-border bg-surface p-5 sm:p-6 shadow-sm">
        {currentTab === "overview" ? (
          <div className="flex flex-col gap-5">
            {/* Overview Header */}
            <div className="flex flex-wrap items-start justify-between gap-4">
              <div className="flex flex-col gap-1">
                <h2 className="text-body-2 font-semibold text-foreground">
                  {t("overview.title", {
                    defaultValue: "Granted Permission Overview",
                  })}
                </h2>
                <p className="text-small-2 text-muted-foreground">
                  {t("overview.description", {
                    defaultValue:
                      "Here are the permissions currently granted for this role.",
                  })}
                </p>
              </div>

              <span className="inline-flex shrink-0 items-center rounded-lg bg-primary/10 px-3.5 py-1.5 text-small-1 font-semibold text-primary">
                {t("overview.granted_count", {
                  count: grantedPermissions.length,
                  defaultValue: `${grantedPermissions.length} granted permissions`,
                })}
              </span>
            </div>

            {/* Granted Permissions Table */}
            {grantedPermissions.length === 0 ? (
              <PageEmptyState
                title={t("overview.empty_title", {
                  defaultValue: "No granted permissions",
                })}
                description={t("overview.empty_description", {
                  defaultValue:
                    "Switch to Manage Permission to grant permissions for this role.",
                })}
              />
            ) : (
              <div className="overflow-x-auto rounded-lg border border-border">
                <table className="w-full min-w-[36rem] border-collapse text-left text-small-1">
                  <thead>
                    <tr className="bg-primary text-primary-foreground">
                      <th
                        scope="col"
                        className="px-4 py-3 font-medium whitespace-nowrap"
                      >
                        {t("columns.grouping", { defaultValue: "Grouping" })}
                      </th>
                      <th
                        scope="col"
                        className="px-4 py-3 font-medium whitespace-nowrap"
                      >
                        {t("columns.scope", { defaultValue: "Scope" })}
                      </th>
                      <th
                        scope="col"
                        className="px-4 py-3 font-medium whitespace-nowrap"
                      >
                        {t("columns.permission", {
                          defaultValue: "Permission",
                        })}
                      </th>
                      <th
                        scope="col"
                        className="px-4 py-3 font-medium whitespace-nowrap"
                      >
                        {t("columns.description", {
                          defaultValue: "Description",
                        })}
                      </th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-hair bg-surface">
                    {grantedPermissions.map((permission) => {
                      const grouping = resolvePermissionGrouping(permission)
                      const scope = resolvePermissionScope(permission)

                      return (
                        <tr
                          key={permission.id}
                          className="transition-colors hover:bg-muted/30"
                        >
                          <td className="px-4 py-3.5 font-medium text-foreground">
                            {groupingLabel(grouping)}
                          </td>
                          <td className="px-4 py-3.5 text-muted-foreground">
                            {scope === "PLATFORM"
                              ? t("scopes.platform_short", {
                                  defaultValue: "Platform",
                                })
                              : t("scopes.org_short", {
                                  defaultValue: "Organization",
                                })}
                          </td>
                          <td className="px-4 py-3.5 font-medium text-foreground">
                            {permissionLabel(permission)}
                          </td>
                          <td className="px-4 py-3.5 text-muted-foreground">
                            {permission.description || "—"}
                          </td>
                        </tr>
                      )
                    })}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        ) : (
          <div className="flex flex-col gap-5">
            {/* Permission Scope Cards (Platform Portal) */}
            {isPlatform && (
              <div className="flex flex-col gap-3">
                <h2 className="text-small-1 font-semibold text-foreground">
                  {t("scopes.heading", { defaultValue: "Permission Scope" })}
                </h2>
                <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                  <button
                    type="button"
                    onClick={() => setActiveScope("PLATFORM")}
                    className={cn(
                      "flex cursor-pointer items-center gap-3 rounded-xl border px-4 py-3.5 text-left transition-all outline-none",
                      activeScope === "PLATFORM"
                        ? "border-primary bg-primary/8"
                        : "border-border bg-surface hover:border-primary/40"
                    )}
                  >
                    <span
                      className={cn(
                        "flex size-9 shrink-0 items-center justify-center rounded-lg",
                        activeScope === "PLATFORM"
                          ? "bg-primary/15 text-primary"
                          : "bg-muted text-muted-foreground"
                      )}
                    >
                      <LayersIcon className="size-4" />
                    </span>
                    <div className="flex min-w-0 flex-col">
                      <span
                        className={cn(
                          "text-small-1 font-semibold",
                          activeScope === "PLATFORM"
                            ? "text-primary"
                            : "text-foreground"
                        )}
                      >
                        {t("scopes.platform", {
                          defaultValue: "Platform permissions",
                        })}
                      </span>
                      <span className="text-caption text-muted-foreground">
                        {platformSelectedCount}/{platformPermissions.length}{" "}
                        {t("selected_suffix", { defaultValue: "selected" })}
                      </span>
                    </div>
                  </button>

                  <button
                    type="button"
                    onClick={() => setActiveScope("ORG")}
                    className={cn(
                      "flex cursor-pointer items-center gap-3 rounded-xl border px-4 py-3.5 text-left transition-all outline-none",
                      activeScope === "ORG"
                        ? "border-primary bg-primary/8"
                        : "border-border bg-surface hover:border-primary/40"
                    )}
                  >
                    <span
                      className={cn(
                        "flex size-9 shrink-0 items-center justify-center rounded-lg",
                        activeScope === "ORG"
                          ? "bg-primary/15 text-primary"
                          : "bg-muted text-muted-foreground"
                      )}
                    >
                      <Building2Icon className="size-4" />
                    </span>
                    <div className="flex min-w-0 flex-col">
                      <span
                        className={cn(
                          "text-small-1 font-semibold",
                          activeScope === "ORG"
                            ? "text-primary"
                            : "text-foreground"
                        )}
                      >
                        {t("scopes.organization", {
                          defaultValue: "Organization permissions",
                        })}
                      </span>
                      <span className="text-caption text-muted-foreground">
                        {orgSelectedCount}/{orgPermissions.length}{" "}
                        {t("selected_suffix", { defaultValue: "selected" })}
                      </span>
                    </div>
                  </button>
                </div>
              </div>
            )}

            {/* Collapsible Permission Groups */}
            {visibleGroups.length === 0 ? (
              <PageEmptyState
                title={t("empty.permissions_title", {
                  defaultValue: "No permissions available",
                })}
                description={t("empty.permissions_description", {
                  defaultValue:
                    "There are no permissions configured for this scope.",
                })}
              />
            ) : (
              <div className="flex flex-col gap-3">
                {visibleGroups.map((group) => {
                  const key = `${activeScope}:${group.grouping}`
                  const isExpanded = expandedGroups.has(key)
                  const selectedInGroup = group.permissions.filter((p) =>
                    selectedIds.has(p.id)
                  ).length
                  const allSelected =
                    group.permissions.length > 0 &&
                    selectedInGroup === group.permissions.length
                  const someSelected = selectedInGroup > 0 && !allSelected

                  return (
                    <div
                      key={key}
                      className="overflow-hidden rounded-xl border border-border bg-surface"
                    >
                      {/* Group Header */}
                      <div
                        role="button"
                        tabIndex={0}
                        aria-expanded={isExpanded}
                        onClick={() => toggleGroupExpanded(key)}
                        onKeyDown={(e) => {
                          if (e.key === "Enter" || e.key === " ") {
                            e.preventDefault()
                            toggleGroupExpanded(key)
                          }
                        }}
                        className="flex cursor-pointer items-center justify-between gap-3 px-4 py-3.5 transition-colors select-none hover:bg-muted/25"
                      >
                        <div className="flex min-w-0 items-center gap-3">
                          <button
                            type="button"
                            role="checkbox"
                            aria-checked={
                              allSelected
                                ? true
                                : someSelected
                                  ? "mixed"
                                  : false
                            }
                            aria-label={groupingLabel(group.grouping)}
                            onClick={(e) => {
                              e.stopPropagation()
                              toggleGroupPermissions(group.permissions)
                            }}
                            className={cn(
                              "flex size-4 shrink-0 cursor-pointer items-center justify-center rounded-[4px] border transition-colors",
                              allSelected || someSelected
                                ? "border-primary bg-primary text-primary-foreground"
                                : "border-border bg-surface hover:border-primary/60"
                            )}
                          >
                            {allSelected ? (
                              <CheckIcon className="size-3 stroke-[3]" />
                            ) : someSelected ? (
                              <MinusIcon className="size-3 stroke-[3]" />
                            ) : null}
                          </button>

                          <span className="text-small-1 font-semibold text-foreground">
                            {groupingLabel(group.grouping)}
                          </span>

                          <span className="inline-flex items-center rounded-md bg-primary/10 px-2 py-0.5 text-xs font-medium text-primary">
                            {t("group_permission_count", {
                              count: group.permissions.length,
                              defaultValue: `${group.permissions.length} permissions`,
                            })}
                          </span>
                        </div>

                        <div className="flex shrink-0 items-center gap-2 text-small-2 text-muted-foreground">
                          <span>
                            {selectedInGroup}/{group.permissions.length}{" "}
                            {t("granted_suffix", { defaultValue: "granted" })}
                          </span>
                          {isExpanded ? (
                            <ChevronUpIcon className="size-4" />
                          ) : (
                            <ChevronDownIcon className="size-4" />
                          )}
                        </div>
                      </div>

                      {/* Expanded Permissions List */}
                      {isExpanded && (
                        <div className="divide-y divide-hair border-t border-hair">
                          {group.permissions.map((permission) => {
                            const isChecked = selectedIds.has(permission.id)
                            return (
                              <div
                                key={permission.id}
                                role="button"
                                tabIndex={0}
                                onClick={() => togglePermission(permission.id)}
                                onKeyDown={(e) => {
                                  if (e.key === "Enter" || e.key === " ") {
                                    e.preventDefault()
                                    togglePermission(permission.id)
                                  }
                                }}
                                className="flex cursor-pointer flex-wrap items-center justify-between gap-3 px-4 py-3.5 pl-11 transition-colors hover:bg-muted/20"
                              >
                                <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-6 gap-y-1">
                                  <div className="flex min-w-[13rem] items-center gap-3">
                                    <span
                                      aria-hidden
                                      className={cn(
                                        "flex size-4 shrink-0 items-center justify-center rounded-[4px] border transition-colors",
                                        isChecked
                                          ? "border-primary bg-primary text-primary-foreground"
                                          : "border-border bg-surface"
                                      )}
                                    >
                                      {isChecked ? (
                                        <CheckIcon className="size-3 stroke-[3]" />
                                      ) : null}
                                    </span>
                                    <span className="text-small-1 font-semibold text-foreground">
                                      {permissionLabel(permission)}
                                    </span>
                                  </div>
                                  <span className="text-small-2 text-muted-foreground">
                                    {permission.description || "—"}
                                  </span>
                                </div>

                                <span
                                  className={cn(
                                    "inline-flex shrink-0 items-center rounded-md px-2.5 py-1 text-xs font-medium",
                                    isChecked
                                      ? "bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400"
                                      : "bg-muted text-muted-foreground"
                                  )}
                                >
                                  {isChecked
                                    ? t("status.granted", {
                                        defaultValue: "Granted",
                                      })
                                    : t("status.not_granted", {
                                        defaultValue: "Not granted",
                                      })}
                                </span>
                              </div>
                            )
                          })}
                        </div>
                      )}
                    </div>
                  )
                })}
              </div>
            )}
          </div>
        )}
      </div>

      {/* Bottom Action Bar (Platform Portal, only with permission to assign) */}
      {canManage && (
        <div className="flex items-center justify-end gap-3">
          <Button
            type="button"
            variant="outline"
            disabled={!isDirty || updateMutation.isPending}
            onClick={handleReset}
          >
            {tCommon("actions.cancel", { defaultValue: "Cancel" })}
          </Button>
          <Button
            type="button"
            disabled={!isDirty}
            loading={updateMutation.isPending}
            onClick={() => void handleSave()}
          >
            <SaveIcon className="size-4" />
            {t("save_changes", { defaultValue: "Save Changes" })}
          </Button>
        </div>
      )}
    </div>
  )
}
