import { cn } from "cn"
import { useTranslation } from "react-i18next"

export type StatusBadgeStatus =
  | "active"
  | "inactive"
  | "suspended"
  | "pending"

interface StatusBadgeProps {
  status: string
  className?: string
}

const STATUS_CLASS: Record<StatusBadgeStatus, string> = {
  active: "bg-success-muted text-success",
  inactive: "bg-muted text-muted-foreground",
  suspended: "bg-destructive-muted text-destructive",
  pending: "bg-warning-muted text-amber-500 dark:text-warning",
}

function resolveStatus(status: string): StatusBadgeStatus {
  const normalized = status.toLowerCase()
  if (
    normalized === "active" ||
    normalized === "suspended" ||
    normalized === "pending"
  ) {
    return normalized
  }

  return "inactive"
}

export function StatusBadge({ status, className }: StatusBadgeProps) {
  const { t } = useTranslation("common")
  const resolved = resolveStatus(status)

  return (
    <span
      className={cn(
        "inline-flex min-w-[5.25rem] items-center justify-center rounded-md px-3 py-1 text-small-2 font-medium whitespace-nowrap",
        STATUS_CLASS[resolved],
        className
      )}
    >
      {t(`status.${resolved}`)}
    </span>
  )
}
