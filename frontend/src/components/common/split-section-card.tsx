import type { ReactNode } from "react"
import { cn } from "@/lib/utils"
import { motion } from "framer-motion"

import { useMotionVariants } from "@/shared/hooks/use-motion-variants"

interface SplitSectionCardProps {
  title: ReactNode
  description?: string
  footer?: ReactNode
  isHighlighted?: boolean
  className?: string
  children: ReactNode
}

export function SplitSectionCard({
  title,
  description,
  footer,
  isHighlighted = false,
  className,
  children,
}: SplitSectionCardProps) {
  const { staggerItem } = useMotionVariants()

  return (
    <motion.section
      variants={staggerItem}
      className={cn(
        "overflow-hidden rounded-xl border border-border bg-surface shadow-xs transition-colors",
        isHighlighted && "border-primary ring-3 ring-primary/15",
        className
      )}
    >
      <div className="grid gap-5 p-5 md:grid-cols-[16.25rem_minmax(0,1fr)] md:gap-12 md:p-6">
        <div className="flex min-w-0 flex-col gap-1">
          <h2 className="flex flex-wrap items-center gap-2 text-body-1 font-semibold text-secondary">
            {title}
          </h2>
          {description ? (
            <p className="text-small-1 text-muted-foreground">{description}</p>
          ) : null}
        </div>
        <div className="min-w-0">{children}</div>
      </div>
      {footer ? (
        <footer className="flex flex-wrap items-center justify-end gap-3 border-t border-hair bg-background/60 px-5 py-4 md:px-6">
          {footer}
        </footer>
      ) : null}
    </motion.section>
  )
}
