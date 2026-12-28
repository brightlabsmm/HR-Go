import { useTranslation } from "react-i18next"

import { cn } from "@/lib/utils"
import { resolveStatusBadge, type StatusTone } from "@/util/status-badge"

interface StatusBadgeProps {
  status: string
  className?: string
}

const TONE_CLASS: Record<StatusTone, string> = {
  success: "bg-success-muted text-success",
  neutral: "bg-muted text-muted-foreground",
  danger: "bg-destructive-muted text-destructive",
  warning: "bg-warning-muted text-amber-500 dark:text-warning",
  info: "bg-info-muted text-info",
}

export function StatusBadge({ status, className }: StatusBadgeProps) {
  const { t } = useTranslation("common")
  const { known, tone, fallbackLabel } = resolveStatusBadge(status)

  return (
    <span
      className={cn(
        "inline-flex min-w-[5.25rem] items-center justify-center rounded-md px-3 py-1 text-small-2 font-medium whitespace-nowrap",
        TONE_CLASS[tone],
        className
      )}
    >
      {known ? t(`status.${known}`) : fallbackLabel}
    </span>
  )
}
