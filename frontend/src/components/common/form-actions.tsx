import type { ReactNode } from "react"
import { cn } from "@/lib/utils"
import { motion } from "framer-motion"

import { useMotionVariants } from "@/shared/hooks/use-motion-variants"

interface FormActionsProps {
  className?: string
  start?: ReactNode
  children: ReactNode
}

export function FormActions({ className, start, children }: FormActionsProps) {
  const { staggerItem } = useMotionVariants()

  return (
    <motion.div
      variants={staggerItem}
      className={cn(
        "sticky -bottom-14 z-20 -mx-4 mt-auto -mb-14 flex flex-col gap-3 border-t border-border bg-surface/95 px-4 py-4 backdrop-blur-xs sm:flex-row sm:flex-wrap sm:items-center md:-mx-12 md:px-12",
        start ? "sm:justify-between" : "sm:justify-end",
        className
      )}
    >
      {start ? <div className="w-full sm:w-auto">{start}</div> : null}
      <div className="flex w-full flex-col-reverse gap-3 sm:ml-auto sm:w-auto sm:flex-row sm:flex-wrap sm:items-center sm:justify-end [&_button]:sm:min-w-[116px]">
        {children}
      </div>
    </motion.div>
  )
}
