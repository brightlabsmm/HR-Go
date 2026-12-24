import type { LucideIcon } from "lucide-react"

export interface PortalNavItem {
  to: string
  end?: boolean
  labelKey: string
  groupKey: string
  icon: LucideIcon
  matchPrefix?: string
  permissions?: string[]
  /** Extra permission per page, keyed by the last path segment (`new`, `edit`). */
  actionPermissions?: Record<string, string>
}
