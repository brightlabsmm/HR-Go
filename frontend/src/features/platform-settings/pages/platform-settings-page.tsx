import { useState } from "react"
import { PencilIcon, PlusIcon } from "lucide-react"
import { useTranslation } from "react-i18next"
import { useSearchParams } from "react-router"

import { notifyApiError } from "@/app/api/feedback"
import {
  createDataTableColumns,
  DataTable,
} from "@/components/common/data-table"
import { FilterBar } from "@/components/common/filter-bar"
import { ListCard } from "@/components/common/list-card"
import { MotionStack } from "@/components/common/motion-stack"
import { PageEmptyState } from "@/components/common/page-empty-state"
import { PageHeader } from "@/components/common/page-header"
import { Pagination } from "@/components/common/pagination"
import { SearchBox } from "@/components/common/search-box"
import { TableSkeleton } from "@/components/common/table-skeleton"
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
import { Label } from "@/components/ui/label"
import { Textarea } from "@/components/ui/textarea"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import { usePermissions } from "@/shared/hooks/use-permissions"
import {
  usePlatformSettingsQuery,
  useUpsertPlatformSettingsMutation,
} from "@/shared/queries/platform-setting.query"
import type { PlatformSetting } from "@/shared/services/platform-setting.service"
import { toast } from "@/shared/stores/toast.store"
import { formatDate } from "@/util/format-date"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

const col = createDataTableColumns<PlatformSetting>()

export function PlatformSettingsPage() {
  const { i18n } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canUpdate = can("platform.setting.update")

  const q = searchParams.get("q") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const settingsQuery = usePlatformSettingsQuery({
    page,
    pageSize,
    q: q || undefined,
  })
  const upsertMut = useUpsertPlatformSettingsMutation()

  const [showDialog, setShowDialog] = useState(false)
  const [editing, setEditing] = useState<PlatformSetting | null>(null)
  const [keyInput, setKeyInput] = useState("")
  const [valueInput, setValueInput] = useState("")
  const [descInput, setDescInput] = useState("")

  function openDialog(item?: PlatformSetting) {
    if (item) {
      setEditing(item)
      setKeyInput(item.key)
      setValueInput(item.value)
      setDescInput(item.description ?? "")
    } else {
      setEditing(null)
      setKeyInput("")
      setValueInput("")
      setDescInput("")
    }
    setShowDialog(true)
  }

  function updateQ(val: string) {
    const next = new URLSearchParams(searchParams)
    if (!val) next.delete("q")
    else next.set("q", val)
    next.delete(PAGE_PARAM)
    setSearchParams(next)
  }

  const columns = col.columns([
    col.accessor("key", {
      header: "Setting Key",
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-mono text-xs font-medium text-foreground">
          {getValue()}
        </span>
      ),
    }),
    col.accessor("value", {
      header: "Value",
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-mono text-xs">{getValue() || "—"}</span>
      ),
    }),
    col.accessor("description", {
      header: "Description",
      enableSorting: false,
      cell: ({ getValue }) => getValue() || "—",
    }),
    col.accessor("updatedAt", {
      header: "Last Updated",
      enableSorting: false,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    col.display({
      id: "actions",
      header: "Actions",
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) =>
        canUpdate ? (
          <Button
            size="icon-sm"
            variant="outline"
            title="Edit setting"
            onClick={() => openDialog(row.original)}
          >
            <PencilIcon className="size-4" />
          </Button>
        ) : (
          "—"
        ),
    }),
  ])

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-6">
      <PageHeader
        title="Platform Settings"
        description="Manage global platform-level configuration key/value settings (all changes are audit-logged)"
        actions={
          canUpdate ? (
            <Button type="button" onClick={() => openDialog()}>
              <PlusIcon className="size-4" />
              Add Setting
            </Button>
          ) : null
        }
      />

      <ListCard
        toolbar={
          <FilterBar
            hasFilters={Boolean(q)}
            onReset={() => setSearchParams(new URLSearchParams())}
          >
            <SearchBox
              value={q}
              onValueChange={updateQ}
              placeholder="Search setting key or description..."
              className="w-72"
            />
          </FilterBar>
        }
        footer={
          <Pagination
            meta={settingsQuery.data?.meta}
            isDisabled={settingsQuery.isPending}
          />
        }
      >
        {settingsQuery.isPending ? (
          <TableSkeleton columns={5} />
        ) : (settingsQuery.data?.items ?? []).length === 0 ? (
          <PageEmptyState
            title="No platform settings configured"
            description="Add a platform configuration key to control global behavior."
          />
        ) : (
          <DataTable
            tableId="platform-settings"
            columns={columns}
            data={settingsQuery.data?.items ?? []}
            getRowId={(r) => r.id}
            label="Platform Settings"
          />
        )}
      </ListCard>

      <Dialog open={showDialog} onOpenChange={setShowDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {editing ? "Edit Platform Setting" : "Add Platform Setting"}
            </DialogTitle>
            <DialogDescription>
              Updates are persisted immediately and recorded in the platform
              audit log.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            <div>
              <Label>Key</Label>
              <Input
                className="mt-1 font-mono"
                disabled={Boolean(editing)}
                value={keyInput}
                onChange={(e) => setKeyInput(e.target.value)}
                placeholder="default_session_ttl_hours"
              />
            </div>
            <div>
              <Label>Value</Label>
              <Input
                className="mt-1"
                value={valueInput}
                onChange={(e) => setValueInput(e.target.value)}
                placeholder="24"
              />
            </div>
            <div>
              <Label>Description</Label>
              <Textarea
                className="mt-1"
                value={descInput}
                onChange={(e) => setDescInput(e.target.value)}
                placeholder="Describe what this platform setting controls..."
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowDialog(false)}>
              Cancel
            </Button>
            <Button
              loading={upsertMut.isPending}
              disabled={!keyInput.trim()}
              onClick={() =>
                upsertMut.mutate(
                  [
                    {
                      key: keyInput.trim(),
                      value: valueInput,
                      description: descInput.trim() || null,
                    },
                  ],
                  {
                    onSuccess: () => {
                      setShowDialog(false)
                      toast.success("Platform setting saved.")
                    },
                    onError: (err) => notifyApiError(err),
                  }
                )
              }
            >
              Save Setting
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </MotionStack>
  )
}
