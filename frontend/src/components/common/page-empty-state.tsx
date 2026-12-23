import type { ReactNode } from "react"
import { cn } from "@/lib/utils"
import { motion } from "framer-motion"
import { FileQuestionIcon } from "lucide-react"

import { EmptyStateIcon } from "@/assets/icons/empty-state-icon"
import { EmptyState } from "@/components/common/empty-state"
import { useMotionVariants } from "@/shared/hooks/use-motion-variants"

interface PageEmptyStateProps {
  variant?: "empty" | "no-results" | "not-found"
  title: string
  description?: string
  action?: ReactNode
  className?: string
}

function NotFoundIcon() {
  return (
    <span className="relative flex size-20 items-center justify-center">
      <span className="absolute inset-0 rounded-full bg-accent" aria-hidden />
      <span
        className="absolute inset-2.5 rounded-full bg-primary/10"
        aria-hidden
      />
      <FileQuestionIcon className="relative size-8 text-primary" aria-hidden />
    </span>
  )
}

export function PageEmptyState({
  variant = "empty",
  title,
  description,
  action,
  className,
}: PageEmptyStateProps) {
  const { scaleIn } = useMotionVariants()
  const isNotFound = variant === "not-found"

  return (
    <motion.div
      initial="hidden"
      animate="visible"
      variants={scaleIn}
      className={cn("flex min-h-0 flex-1 flex-col", className)}
    >
      <EmptyState
        illustration={
          isNotFound ? (
            <NotFoundIcon />
          ) : (
            <EmptyStateIcon className="h-44 w-44 max-w-full" />
          )
        }
        title={title}
        description={description}
        className={isNotFound ? "[&>h2]:mt-6 [&>h2]:text-subtitle-2" : undefined}
      >
        {action}
      </EmptyState>
    </motion.div>
  )
}
