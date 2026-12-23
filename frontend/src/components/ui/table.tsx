import type { ComponentProps } from "react"
import { cn } from "@/lib/utils"

function Table({ className, ...props }: ComponentProps<"table">) {
  return (
    <div
      data-slot="table-container"
      className={cn(
        "flex min-h-[400px] flex-1 flex-col overflow-hidden rounded-lg border border-border bg-[linear-gradient(to_bottom,var(--accent)_3.25rem,var(--surface)_3.25rem)] md:bg-[linear-gradient(to_bottom,var(--accent)_3rem,var(--surface)_3rem)]",
        className
      )}
    >
      <div className="min-h-0 w-full flex-1 overflow-auto [scrollbar-width:auto]  [&::-webkit-scrollbar]:size-1.5 [&::-webkit-scrollbar-button]:hidden [&::-webkit-scrollbar-thumb]:rounded-full [&::-webkit-scrollbar-thumb]:bg-muted-foreground/35 hover:[&::-webkit-scrollbar-thumb]:bg-muted-foreground/60 [&::-webkit-scrollbar-track]:bg-transparent">
        <table
          data-slot="table"
          className="w-full min-w-max border-collapse text-small-1 text-foreground"
          {...props}
        />
      </div>
    </div>
  )
}

function TableHeader({ className, ...props }: ComponentProps<"thead">) {
  return (
    <thead
      data-slot="table-header"
      className={cn(
        "sticky top-0 z-10 bg-accent text-accent-foreground",
        className
      )}
      {...props}
    />
  )
}

function TableBody({ className, ...props }: ComponentProps<"tbody">) {
  return (
    <tbody
      data-slot="table-body"
      className={cn("bg-surface [&_tr:last-child_td]:border-b-0", className)}
      {...props}
    />
  )
}

function TableRow({ className, ...props }: ComponentProps<"tr">) {
  return (
    <tr
      data-slot="table-row"
      className={cn("group/table-row transition-colors hover:bg-muted/30", className)}
      {...props}
    />
  )
}

function TableHead({ className, ...props }: ComponentProps<"th">) {
  return (
    <th
      data-slot="table-head"
      className={cn(
        "sticky top-0 z-10 h-13 bg-accent px-4 text-left align-middle text-small-1 font-semibold whitespace-nowrap text-accent-foreground md:h-12",
        className
      )}
      {...props}
    />
  )
}

function TableCell({ className, ...props }: ComponentProps<"td">) {
  return (
    <td
      data-slot="table-cell"
      className={cn(
        "border-b border-hair px-4 py-4 align-middle whitespace-nowrap",
        className
      )}
      {...props}
    />
  )
}

export { Table, TableBody, TableCell, TableHead, TableHeader, TableRow }
