import { useMemo, useState } from "react"
import { PencilIcon, PlusIcon, Trash2Icon } from "lucide-react"
import { useTranslation } from "react-i18next"
import { useSearchParams } from "react-router"

import { notifyApiError } from "@/app/api/feedback"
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Textarea } from "@/components/ui/textarea"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useEmployeesQuery } from "@/shared/queries/employee.query"
import {
  useCreateKPIMutation,
  useDeleteKPIMutation,
  useKPIsQuery,
  useUpdateKPIMutation,
} from "@/shared/queries/kpi.query"
import type { KPIRecord } from "@/shared/services/kpi.service"
import { toast } from "@/shared/stores/toast.store"
import { formatDate } from "@/util/format-date"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

const col = createDataTableColumns<KPIRecord>()

function scoreTone(score: number) {
  if (score >= 85) return "success" as const
  if (score >= 70) return "info" as const
  if (score >= 50) return "warning" as const
  return "destructive" as const
}

export function KPIListPage() {
  const { i18n } = useTranslation()
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canManage = can("org.kpi.manage")

  const employeeId = searchParams.get("employeeId") ?? undefined
  const from = searchParams.get("from") ?? ""
  const to = searchParams.get("to") ?? ""
  const q = searchParams.get("q") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const kpisQuery = useKPIsQuery({
    page,
    pageSize,
    employeeId,
    from: from || undefined,
    to: to || undefined,
    q: q || undefined,
  })
  const employeesQuery = useEmployeesQuery({ page: 1, limit: 100 })

  const createMut = useCreateKPIMutation()
  const updateMut = useUpdateKPIMutation()
  const deleteMut = useDeleteKPIMutation()

  const [showDialog, setShowDialog] = useState(false)
  const [editing, setEditing] = useState<KPIRecord | null>(null)
  const [formEmpId, setFormEmpId] = useState("")
  const [formName, setFormName] = useState("")
  const [formScore, setFormScore] = useState("85")
  const [formDate, setFormDate] = useState(new Date().toISOString().slice(0, 10))
  const [formNotes, setFormNotes] = useState("")

  const employeeItems = useMemo(
    () =>
      (employeesQuery.data?.items ?? []).map((e) => ({
        value: e.id,
        label: `${e.firstName} ${e.lastName} (${e.employeeCode})`,
      })),
    [employeesQuery.data]
  )

  function updateParam(key: string, val: string | null) {
    const next = new URLSearchParams(searchParams)
    if (!val || val === "all") {
      next.delete(key)
    } else {
      next.set(key, val)
    }
    next.delete(PAGE_PARAM)
    setSearchParams(next)
  }

  function openDialog(rec?: KPIRecord) {
    if (rec) {
      setEditing(rec)
      setFormEmpId(rec.employeeId)
      setFormName(rec.kpiName)
      setFormScore(String(rec.score))
      setFormDate(rec.evaluationDate)
      setFormNotes(rec.notes ?? "")
    } else {
      setEditing(null)
      setFormEmpId("")
      setFormName("")
      setFormScore("85")
      setFormDate(new Date().toISOString().slice(0, 10))
      setFormNotes("")
    }
    setShowDialog(true)
  }

  const columns = col.columns([
    col.accessor("employeeName", {
      header: "Employee",
      enableSorting: false,
      cell: ({ row }) => (
        <div>
          <div className="font-medium text-foreground">
            {row.original.employeeName || row.original.employeeId}
          </div>
          <div className="font-mono text-xs text-muted-foreground">
            {row.original.employeeCode}
          </div>
        </div>
      ),
    }),
    col.accessor("kpiName", {
      header: "KPI Metric",
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-medium text-foreground">{getValue()}</span>
      ),
    }),
    col.accessor("score", {
      header: "Score",
      enableSorting: false,
      cell: ({ getValue }) => (
        <ToneBadge tone={scoreTone(getValue())}>{String(getValue())}</ToneBadge>
      ),
    }),
    col.accessor("evaluationDate", {
      header: "Evaluation Date",
      enableSorting: false,
      cell: ({ getValue }) => formatDate(getValue(), i18n.language),
    }),
    col.accessor("evaluatedByName", {
      header: "Evaluator",
      enableSorting: false,
      cell: ({ getValue }) => getValue() || "—",
    }),
    col.accessor("notes", {
      header: "Notes",
      enableSorting: false,
      cell: ({ getValue }) => getValue() || "—",
    }),
    col.display({
      id: "actions",
      header: "Actions",
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) =>
        canManage ? (
          <div className="flex items-center justify-end gap-1">
            <Button
              size="icon-sm"
              variant="outline"
              title="Edit KPI record"
              onClick={() => openDialog(row.original)}
            >
              <PencilIcon className="size-4" />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              title="Delete KPI record"
              disabled={deleteMut.isPending}
              onClick={() =>
                deleteMut.mutate(row.original.id, {
                  onSuccess: () => toast.success("KPI record deleted."),
                  onError: (err) => notifyApiError(err),
                })
              }
            >
              <Trash2Icon className="size-4 text-destructive" />
            </Button>
          </div>
        ) : (
          "—"
        ),
    }),
  ])

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-6">
      <PageHeader
        title="KPI Evaluations"
        description="Track and manage employee Key Performance Indicator scores and evaluation history"
        actions={
          canManage ? (
            <Button type="button" onClick={() => openDialog()}>
              <PlusIcon className="size-4" />
              Record KPI
            </Button>
          ) : null
        }
      />

      <ListCard
        toolbar={
          <FilterBar
            hasFilters={Boolean(employeeId || from || to || q)}
            onReset={() => setSearchParams(new URLSearchParams())}
          >
            <SearchBox
              value={q}
              onValueChange={(val) => updateParam("q", val)}
              placeholder="Search KPI name or employee..."
              className="w-64"
            />
            <FilterSelect
              items={[
                { value: "all", label: "All employees" },
                ...employeeItems,
              ]}
              value={employeeId ?? "all"}
              label="All employees"
              onValueChange={(val) => updateParam("employeeId", val)}
              className="w-56"
            />
            <Input
              type="date"
              value={from}
              onChange={(e) => updateParam("from", e.target.value)}
              className="w-40"
            />
            <Input
              type="date"
              value={to}
              onChange={(e) => updateParam("to", e.target.value)}
              className="w-40"
            />
          </FilterBar>
        }
        footer={
          <Pagination
            meta={kpisQuery.data?.meta}
            isDisabled={kpisQuery.isPending}
          />
        }
      >
        {kpisQuery.isPending ? (
          <TableSkeleton columns={7} />
        ) : (kpisQuery.data?.items ?? []).length === 0 ? (
          <PageEmptyState
            title="No KPI records found"
            description="Record employee KPI evaluations to track performance over time."
          />
        ) : (
          <DataTable
            tableId="kpi-records"
            columns={columns}
            data={kpisQuery.data?.items ?? []}
            getRowId={(r) => r.id}
            label="KPI Evaluations"
          />
        )}
      </ListCard>

      <Dialog open={showDialog} onOpenChange={setShowDialog}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {editing ? "Edit KPI Evaluation" : "Record KPI Evaluation"}
            </DialogTitle>
            <DialogDescription>
              Enter the evaluation score, date, and remarks for the employee.
            </DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-3 py-2">
            {!editing && (
              <div>
                <Label>Employee</Label>
                <Select
                  items={employeeItems}
                  value={formEmpId}
                  onValueChange={(v) => setFormEmpId(v ?? "")}
                >
                  <SelectTrigger className="mt-1">
                    <SelectValue placeholder="Select employee" />
                  </SelectTrigger>
                  <SelectContent>
                    {employeeItems.map((e) => (
                      <SelectItem key={e.value} value={e.value}>
                        {e.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            )}
            <div>
              <Label>KPI Metric Name</Label>
              <Input
                className="mt-1"
                value={formName}
                onChange={(e) => setFormName(e.target.value)}
                placeholder="Q4 Delivery Quality"
              />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <Label>Score</Label>
                <Input
                  type="number"
                  step="0.5"
                  min={0}
                  max={1000}
                  className="mt-1"
                  value={formScore}
                  onChange={(e) => setFormScore(e.target.value)}
                />
              </div>
              <div>
                <Label>Evaluation Date</Label>
                <Input
                  type="date"
                  className="mt-1"
                  value={formDate}
                  onChange={(e) => setFormDate(e.target.value)}
                />
              </div>
            </div>
            <div>
              <Label>Notes (Optional)</Label>
              <Textarea
                className="mt-1"
                value={formNotes}
                onChange={(e) => setFormNotes(e.target.value)}
                placeholder="Performance review notes..."
              />
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowDialog(false)}>
              Cancel
            </Button>
            <Button
              loading={createMut.isPending || updateMut.isPending}
              disabled={
                (!editing && !formEmpId) || !formName.trim() || !formDate
              }
              onClick={() => {
                if (editing) {
                  updateMut.mutate(
                    {
                      id: editing.id,
                      input: {
                        kpiName: formName.trim(),
                        score: Number(formScore) || 0,
                        evaluationDate: formDate,
                        notes: formNotes.trim() || null,
                      },
                    },
                    {
                      onSuccess: () => {
                        setShowDialog(false)
                        toast.success("KPI evaluation updated.")
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                } else {
                  createMut.mutate(
                    {
                      employeeId: formEmpId,
                      kpiName: formName.trim(),
                      score: Number(formScore) || 0,
                      evaluationDate: formDate,
                      notes: formNotes.trim() || null,
                    },
                    {
                      onSuccess: () => {
                        setShowDialog(false)
                        toast.success("KPI evaluation recorded.")
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                }
              }}
            >
              {editing ? "Save Changes" : "Record KPI"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </MotionStack>
  )
}
