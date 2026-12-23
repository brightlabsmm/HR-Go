import type { ReactNode } from "react"
import { FileTextIcon, TriangleAlertIcon } from "lucide-react"
import { cn } from "@/lib/utils"

import { FieldDescription, FieldLegend, FieldSet } from "@/components/ui/field"

export const formStackClassName = "flex min-h-full flex-1 flex-col gap-6"

interface FormSectionProps {
  legend: string
  description?: string
  icon?: ReactNode
  tone?: "default" | "danger"
  className?: string
  children: ReactNode
}

export function FormSection({
  legend,
  description,
  icon,
  tone = "default",
  className,
  children,
}: FormSectionProps) {
  const isDanger = tone === "danger"
  const resolvedIcon =
    icon ?? (isDanger ? <TriangleAlertIcon aria-hidden /> : <FileTextIcon aria-hidden />)

  return (
    <FieldSet
      className={cn(
        "flex flex-col gap-5 rounded-xl border bg-surface p-5 sm:p-6",
        isDanger ? "border-destructive/30" : "border-border",
        className
      )}
    >
      <div className="flex items-center gap-3">
        <span
          aria-hidden
          className={cn(
            "flex size-10 shrink-0 items-center justify-center rounded-full [&_svg]:size-5",
            isDanger
              ? "bg-destructive-muted text-destructive"
              : "bg-accent text-primary"
          )}
        >
          {resolvedIcon}
        </span>
        <div className="min-w-0">
          <FieldLegend
            className={cn(
              "mb-0 text-body-1 font-medium",
              isDanger ? "text-destructive" : "text-foreground"
            )}
          >
            {legend}
          </FieldLegend>
          {description ? (
            <FieldDescription className="mt-0.5 text-small-2">
              {description}
            </FieldDescription>
          ) : null}
        </div>
      </div>
      <div className="min-w-0">{children}</div>
    </FieldSet>
  )
}
