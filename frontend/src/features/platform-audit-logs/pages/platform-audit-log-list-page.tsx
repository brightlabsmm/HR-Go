import { useState } from "react"
import { EyeIcon } from "lucide-react"
import { useTranslation } from "react-i18next"
import { useSearchParams } from "react-router"

import {
  createDataTableColumns,
  DataTable,
} from "@/components/common/data-table"
import { FilterBar } from "@/components/common/filter-bar"
import { FilterSelect } from "@/components/common/filter-select"
import { ListCard } from "@/components/common/list-card"
import { MotionStack } from "@/components/common/motion-stack"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { PageHeader } from "@/components/common/page-header"
import { Pagination } from "@/components/common/pagination"
import { SearchBox } from "@/components/common/search-box"
import { TableSkeleton } from "@/components/common/table-skeleton"
import { ToneBadge } from "@/components/common/tone-badge"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import { usePlatformAuditLogsQuery } from "@/shared/queries/platform-audit-log.query"
import type { PlatformAuditLogItem } from "@/shared/services/platform-audit-log.service"
import { formatDate } from "@/util/format-date"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

const col = createDataTableColumns<PlatformAuditLogItem>()

export function PlatformAuditLogListPage() {
  const { i18n } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()

  const q = searchParams.get("q") ?? ""
  const actorType = searchParams.get("actorType") ?? undefined
  const action = searchParams.get("action") ?? undefined
  const from = searchParams.get("from") ?? ""
  const to = searchParams.get("to") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const logsQuery = usePlatformAuditLogsQuery({
    page,
    pageSize,
    q: q || undefined,
    actorType,
    action,
    from: from || undefined,
    to: to || undefined,
  })

  const [selected, setSelected] = useState<PlatformAuditLogItem | null>(null)

  function updateParam(key: string, val: string | null) {
    const next = new URLSearchParams(searchParams)
    if (!val || val === "all") next.delete(key)
    else next.set(key, val)
    next.delete(PAGE_PARAM)
    setSearchParams(next)
  }

  const columns = col.columns([
    col.accessor("createdAt", {
      header: "Timestamp",
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="text-xs whitespace-nowrap">
          {formatDate(getValue(), i18n.language)}
        </span>
      ),
    }),
    col.accessor("organizationName", {
      header: "Organization",
      enableSorting: false,
      cell: ({ getValue }) => getValue() || "Platform",
    }),
    col.accessor("actorName", {
      header: "Actor",
      enableSorting: false,
      cell: ({ row }) => (
        <div>
          <div className="font-medium text-foreground">
            {row.original.actorName || "System"}
          </div>
          <div className="text-xs text-muted-foreground">
            {row.original.actorType}
            {row.original.actorCode ? ` · ${row.original.actorCode}` : ""}
          </div>
        </div>
      ),
    }),
    col.accessor("action", {
      header: "Action",
      enableSorting: false,
      cell: ({ getValue }) => <ToneBadge tone="brand">{getValue()}</ToneBadge>,
    }),
    col.accessor("entityName", {
      header: "Entity",
      enableSorting: false,
      cell: ({ getValue }) => (
        <Badge variant="outline" className="font-mono text-xs">
          {getValue()}
        </Badge>
      ),
    }),
    col.accessor("clientIp", {
      header: "Client IP",
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-mono text-xs text-muted-foreground">
          {getValue() || "—"}
        </span>
      ),
    }),
    col.display({
      id: "inspect",
      header: "Diff",
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) => (
        <Button
          size="icon-sm"
          variant="ghost"
          title="Inspect audit payload"
          onClick={() => setSelected(row.original)}
        >
          <EyeIcon className="size-4" />
        </Button>
      ),
    }),
  ])

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-6">
      <PageHeader
        title="Platform Audit Logs"
        description="Inspect platform-wide administrative and tenant workspace audit trails"
      />

      <ListCard
        toolbar={
          <FilterBar
            hasFilters={Boolean(q || actorType || action || from || to)}
            onReset={() => setSearchParams(new URLSearchParams())}
          >
            <SearchBox
              value={q}
              onValueChange={(val) => updateParam("q", val)}
              placeholder="Search actor, entity, org..."
              className="w-64"
            />
            <FilterSelect
              items={[
                { value: "all", label: "All actors" },
                { value: "PLATFORM", label: "Platform" },
                { value: "WORKSPACE", label: "Workspace" },
              ]}
              value={actorType ?? "all"}
              label="All actors"
              onValueChange={(val) => updateParam("actorType", val)}
              className="w-36"
            />
            <FilterSelect
              items={[
                { value: "all", label: "All actions" },
                { value: "CREATE", label: "CREATE" },
                { value: "UPDATE", label: "UPDATE" },
                { value: "DELETE", label: "DELETE" },
                { value: "REVIEW", label: "REVIEW" },
              ]}
              value={action ?? "all"}
              label="All actions"
              onValueChange={(val) => updateParam("action", val)}
              className="w-36"
            />
            <Input
              type="date"
              value={from}
              onChange={(e) => updateParam("from", e.target.value)}
              className="w-36"
            />
            <Input
              type="date"
              value={to}
              onChange={(e) => updateParam("to", e.target.value)}
              className="w-36"
            />
          </FilterBar>
        }
        footer={
          <Pagination
            meta={logsQuery.data?.meta}
            isDisabled={logsQuery.isPending}
          />
        }
      >
        {logsQuery.isPending ? (
          <TableSkeleton columns={7} />
        ) : (logsQuery.data?.items ?? []).length === 0 ? (
          <PageEmptyState
            title="No audit events found"
            description="Platform and workspace mutation events will appear here."
          />
        ) : (
          <DataTable
            tableId="platform-audit-logs"
            columns={columns}
            data={logsQuery.data?.items ?? []}
            getRowId={(r) => r.id}
            label="Platform Audit Logs"
          />
        )}
      </ListCard>

      <Dialog
        open={Boolean(selected)}
        onOpenChange={(open) => !open && setSelected(null)}
      >
        <DialogContent className="sm:max-w-2xl">
          <DialogHeader>
            <DialogTitle>Audit Event Payload</DialogTitle>
            <DialogDescription>
              {selected
                ? `${selected.action} on ${selected.entityName} (${selected.organizationName || "Platform"})`
                : ""}
            </DialogDescription>
          </DialogHeader>
          {selected && (
            <div className="flex max-h-[60vh] flex-col gap-3 overflow-y-auto py-2 text-xs">
              {selected.oldValues && (
                <div>
                  <div className="mb-1 font-semibold text-muted-foreground">
                    Old Values
                  </div>
                  <pre className="overflow-x-auto rounded-md border bg-muted/40 p-3 font-mono">
                    {JSON.stringify(selected.oldValues, null, 2)}
                  </pre>
                </div>
              )}
              {selected.newValues && (
                <div>
                  <div className="mb-1 font-semibold text-muted-foreground">
                    New Values
                  </div>
                  <pre className="overflow-x-auto rounded-md border bg-muted/40 p-3 font-mono">
                    {JSON.stringify(selected.newValues, null, 2)}
                  </pre>
                </div>
              )}
              {selected.details && (
                <div>
                  <div className="mb-1 font-semibold text-muted-foreground">
                    Request Details
                  </div>
                  <pre className="overflow-x-auto rounded-md border bg-muted/40 p-3 font-mono">
                    {JSON.stringify(selected.details, null, 2)}
                  </pre>
                </div>
              )}
            </div>
          )}
          <DialogFooter>
            <Button variant="outline" onClick={() => setSelected(null)}>
              Close
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </MotionStack>
  )
}
