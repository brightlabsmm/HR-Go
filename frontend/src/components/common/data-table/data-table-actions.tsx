import type { ReactNode } from "react"
import { cn } from "@/lib/utils"
import { EyeIcon, MoreHorizontalIcon } from "lucide-react"
import { useTranslation } from "react-i18next"

import { DeleteActionIcon } from "@/assets/icons/delete-action-icon"
import { EditActionIcon } from "@/assets/icons/edit-action-icon"
import { buttonVariants } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

interface DataTableActionsProps {
  onView?: () => void
  onEdit?: () => void
  onDelete?: () => void
  extraItems?: ReactNode
  viewLabel?: string
  editLabel?: string
  deleteLabel?: string
}

export function DataTableActions({
  onView,
  onEdit,
  onDelete,
  extraItems,
  viewLabel,
  editLabel,
  deleteLabel,
}: DataTableActionsProps) {
  const { t } = useTranslation("common")
  const hasView = Boolean(onView)
  const hasEdit = Boolean(onEdit)
  const hasDelete = Boolean(onDelete)
  const hasExtra = extraItems != null

  if (!hasView && !hasEdit && !hasDelete && !hasExtra) {
    return null
  }

  const resolvedViewLabel = viewLabel ?? t("actions.view")
  const resolvedEditLabel = editLabel ?? t("actions.edit")
  const resolvedDeleteLabel = deleteLabel ?? t("actions.delete")

  return (
    <div className="inline-flex items-center justify-end gap-1">
      {hasView ? (
        <button
          type="button"
          aria-label={resolvedViewLabel}
          title={resolvedViewLabel}
          onClick={(event) => {
            event.stopPropagation()
            onView?.()
          }}
          className={cn(
            buttonVariants({ variant: "ghost", size: "icon-sm" }),
            "size-8 cursor-pointer rounded-md text-muted-foreground hover:bg-accent hover:text-foreground"
          )}
        >
          <EyeIcon className="size-4.5" aria-hidden />
        </button>
      ) : null}

      {hasEdit ? (
        <button
          type="button"
          aria-label={resolvedEditLabel}
          title={resolvedEditLabel}
          onClick={(event) => {
            event.stopPropagation()
            onEdit?.()
          }}
          className={cn(
            buttonVariants({ variant: "ghost", size: "icon-sm" }),
            "size-8 cursor-pointer rounded-md hover:bg-primary/10"
          )}
        >
          <EditActionIcon className="size-5" />
        </button>
      ) : null}

      {hasDelete ? (
        <button
          type="button"
          aria-label={resolvedDeleteLabel}
          title={resolvedDeleteLabel}
          onClick={(event) => {
            event.stopPropagation()
            onDelete?.()
          }}
          className={cn(
            buttonVariants({ variant: "ghost", size: "icon-sm" }),
            "size-8 cursor-pointer rounded-md hover:bg-destructive/10"
          )}
        >
          <DeleteActionIcon className="size-5" />
        </button>
      ) : null}

      {hasExtra ? (
        <DropdownMenu>
          <DropdownMenuTrigger
            aria-label={t("table.row_actions")}
            className={cn(
              buttonVariants({ variant: "ghost", size: "icon-sm" }),
              "size-8 cursor-pointer rounded-md text-muted-foreground hover:bg-accent hover:text-foreground"
            )}
          >
            <MoreHorizontalIcon className="size-4.5" />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="min-w-44">
            <DropdownMenuGroup>{extraItems}</DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      ) : null}
    </div>
  )
}

export type { DataTableActionsProps }
