import {
  BarChart3Icon,
  Building2Icon,
  HistoryIcon,
  KeyRoundIcon,
  SettingsIcon,
  ShieldIcon,
  UserRoundIcon,
  UsersIcon,
} from "lucide-react"

import type { PortalNavItem } from "@/portals/types"

export const PLATFORM_NAV: PortalNavItem[] = [
  {
    to: "/",
    end: true,
    labelKey: "nav.organizations",
    groupKey: "nav_groups.tenants",
    icon: Building2Icon,
    matchPrefix: "/organizations",
    permissions: ["platform.organization.read"],
    actionPermissions: {
      new: "platform.organization.create",
      edit: "platform.organization.update",
      "create-admin": "platform.organization.update",
    },
  },
  {
    to: "/users",
    labelKey: "nav.users",
    groupKey: "nav_groups.access",
    icon: UsersIcon,
    matchPrefix: "/users",
    permissions: ["platform.user.read"],
    actionPermissions: {
      new: "platform.user.create",
      edit: "platform.user.update",
    },
  },
  {
    to: "/roles",
    labelKey: "nav.roles",
    groupKey: "nav_groups.access",
    icon: ShieldIcon,
    matchPrefix: "/roles",
    permissions: ["platform.role.read"],
  },
  {
    to: "/permissions",
    labelKey: "nav.permissions",
    groupKey: "nav_groups.access",
    icon: KeyRoundIcon,
    matchPrefix: "/permissions",
    permissions: ["platform.permission.read"],
  },
  {
    to: "/reports",
    labelKey: "nav.reports",
    groupKey: "nav_groups.compliance",
    icon: BarChart3Icon,
    matchPrefix: "/reports",
    permissions: ["platform.report.read"],
  },
  {
    to: "/audit-logs",
    labelKey: "nav.audit_logs",
    groupKey: "nav_groups.compliance",
    icon: HistoryIcon,
    matchPrefix: "/audit-logs",
    permissions: ["platform.audit.read"],
  },
  {
    to: "/settings",
    labelKey: "nav.platform_settings",
    groupKey: "nav_groups.compliance",
    icon: SettingsIcon,
    matchPrefix: "/settings",
    permissions: ["platform.setting.read"],
  },
  {
    to: "/account",
    labelKey: "nav.account",
    groupKey: "nav_groups.account",
    icon: UserRoundIcon,
    matchPrefix: "/account",
  },
]
