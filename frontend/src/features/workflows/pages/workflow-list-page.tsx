import { useMemo, useState } from "react"
import {
  ArrowDownIcon,
  ArrowUpIcon,
  PencilIcon,
  PlusIcon,
  Trash2Icon,
} from "lucide-react"
import { useSearchParams } from "react-router"
import { useTranslation } from "react-i18next"

import { notifyApiError } from "@/app/api/feedback"
import { ConfirmDialog } from "@/components/common/confirm-dialog"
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
import { StatusBadge } from "@/components/common/status-badge"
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
import { Label } from "@/components/ui/label"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { PAGE_PARAM, PAGE_SIZE_PARAM } from "@/constants/pagination"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useRolesQuery } from "@/shared/queries/role.query"
import {
  useCreateWorkflowMutation,
  useDeleteWorkflowMutation,
  useUpdateWorkflowMutation,
  useWorkflowsQuery,
} from "@/shared/queries/workflow.query"
import type {
  ApprovalWorkflow,
  WorkflowModuleType,
  WorkflowStepInput,
} from "@/shared/services/workflow.service"
import { toast } from "@/shared/stores/toast.store"
import { parsePageParam, parsePageSizeParam } from "@/util/pagination"

const col = createDataTableColumns<ApprovalWorkflow>()

const MODULE_TYPES: WorkflowModuleType[] = [
  "LEAVE",
  "OVERTIME",
  "ATTENDANCE_CORRECTION",
]

export function WorkflowListPage() {
  const { t } = useTranslation("workflows")
  const [searchParams, setSearchParams] = useSearchParams()
  const { can } = usePermissions()
  const canManage = can("org.workflow.manage")

  const moduleType = searchParams.get("moduleType") ?? undefined
  const q = searchParams.get("q") ?? ""
  const page = parsePageParam(searchParams.get(PAGE_PARAM))
  const pageSize = parsePageSizeParam(searchParams.get(PAGE_SIZE_PARAM))

  const workflowsQuery = useWorkflowsQuery({
    page,
    pageSize,
    moduleType,
    q: q || undefined,
  })
  const rolesQuery = useRolesQuery()

  const createMut = useCreateWorkflowMutation()
  const updateMut = useUpdateWorkflowMutation()
  const deleteMut = useDeleteWorkflowMutation()

  const [showDialog, setShowDialog] = useState(false)
  const [editing, setEditing] = useState<ApprovalWorkflow | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<ApprovalWorkflow | null>(
    null
  )
  const [wfName, setWfName] = useState("")
  const [wfModule, setWfModule] = useState<WorkflowModuleType>("LEAVE")
  const [wfActive, setWfActive] = useState(true)
  const [steps, setSteps] = useState<WorkflowStepInput[]>([
    { stepOrder: 1, approverRoleId: "", approvalType: "ANY", isRequired: true },
  ])

  const roleItems = useMemo(
    () =>
      (rolesQuery.data ?? []).map((r) => ({
        value: r.id,
        label: `${r.roleName} (${r.roleCode})`,
      })),
    [rolesQuery.data]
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

  function openDialog(wf?: ApprovalWorkflow) {
    if (wf) {
      setEditing(wf)
      setWfName(wf.workflowName)
      setWfModule(wf.moduleType)
      setWfActive(wf.isActive)
      setSteps(
        (wf.steps ?? []).length > 0
          ? wf.steps.map((s, i) => ({
              stepOrder: i + 1,
              approverRoleId: s.approverRoleId,
              approvalType: (s.approvalType as "ANY" | "ALL") || "ANY",
              isRequired: s.isRequired,
            }))
          : [
              {
                stepOrder: 1,
                approverRoleId: "",
                approvalType: "ANY",
                isRequired: true,
              },
            ]
      )
    } else {
      setEditing(null)
      setWfName("")
      setWfModule("LEAVE")
      setWfActive(true)
      setSteps([
        {
          stepOrder: 1,
          approverRoleId: roleItems[0]?.value ?? "",
          approvalType: "ANY",
          isRequired: true,
        },
      ])
    }
    setShowDialog(true)
  }

  function addStep() {
    setSteps((prev) => [
      ...prev,
      {
        stepOrder: prev.length + 1,
        approverRoleId: roleItems[0]?.value ?? "",
        approvalType: "ANY",
        isRequired: true,
      },
    ])
  }

  function removeStep(idx: number) {
    setSteps((prev) =>
      prev
        .filter((_, i) => i !== idx)
        .map((s, i) => ({ ...s, stepOrder: i + 1 }))
    )
  }

  function moveStep(idx: number, dir: -1 | 1) {
    setSteps((prev) => {
      const target = idx + dir
      if (target < 0 || target >= prev.length) return prev
      const copy = [...prev]
      const temp = copy[idx]
      copy[idx] = copy[target]
      copy[target] = temp
      return copy.map((s, i) => ({ ...s, stepOrder: i + 1 }))
    })
  }

  const moduleOptions = useMemo(
    () =>
      MODULE_TYPES.map((value) => ({
        value,
        label: t(`modules.${value}`),
      })),
    [t]
  )

  const columns = col.columns([
    col.accessor("workflowName", {
      header: t("columns.name"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <span className="font-medium text-foreground">{getValue()}</span>
      ),
    }),
    col.accessor("moduleType", {
      header: t("columns.module"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <ToneBadge tone="brand">
          {t(`modules.${getValue()}`, { defaultValue: getValue() })}
        </ToneBadge>
      ),
    }),
    col.display({
      id: "steps",
      header: t("columns.chain"),
      enableSorting: false,
      cell: ({ row }) => (
        <div className="flex flex-wrap items-center gap-1.5">
          {(row.original.steps ?? []).length === 0 ? (
            <span className="text-xs text-muted-foreground">
              {t("columns.no_steps")}
            </span>
          ) : (
            row.original.steps.map((s) => (
              <Badge key={s.id} variant="secondary" className="text-xs">
                L{s.stepOrder}:{" "}
                {s.approverRoleName ||
                  s.approverRoleCode ||
                  t("columns.role_fallback")}
              </Badge>
            ))
          )}
        </div>
      ),
    }),
    col.accessor("isActive", {
      header: t("columns.status"),
      enableSorting: false,
      cell: ({ getValue }) => (
        <StatusBadge status={getValue() ? "ACTIVE" : "INACTIVE"} />
      ),
    }),
    col.display({
      id: "actions",
      header: t("columns.actions"),
      enableSorting: false,
      meta: { align: "end" },
      cell: ({ row }) =>
        canManage ? (
          <div className="flex items-center justify-end gap-1">
            <Button
              size="icon-sm"
              variant="outline"
              title={t("actions.edit")}
              onClick={() => openDialog(row.original)}
            >
              <PencilIcon className="size-4" />
            </Button>
            <Button
              size="icon-sm"
              variant="outline"
              title={t("actions.delete")}
              disabled={deleteMut.isPending}
              onClick={() => setDeleteTarget(row.original)}
            >
              <Trash2Icon className="size-4 text-destructive" />
            </Button>
          </div>
        ) : (
          "—"
        ),
    }),
  ])

  const stepsValid =
    steps.length > 0 && steps.every((s) => Boolean(s.approverRoleId))

  return (
    <MotionStack className="flex h-full min-h-0 flex-col gap-6">
      <PageHeader
        title={t("title")}
        description={t("description")}
        actions={
          canManage ? (
            <Button type="button" onClick={() => openDialog()}>
              <PlusIcon className="size-4" />
              {t("actions.new")}
            </Button>
          ) : null
        }
      />

      <ListCard
        toolbar={
          <FilterBar
            hasFilters={Boolean(moduleType || q)}
            onReset={() => setSearchParams(new URLSearchParams())}
          >
            <SearchBox
              value={q}
              onValueChange={(val) => updateParam("q", val)}
              placeholder={t("filters.search_placeholder")}
              className="w-64"
            />
            <FilterSelect
              items={[
                { value: "all", label: t("filters.all_modules") },
                ...moduleOptions,
              ]}
              value={moduleType ?? "all"}
              label={t("filters.all_modules")}
              onValueChange={(val) => updateParam("moduleType", val)}
              className="w-52"
            />
          </FilterBar>
        }
        footer={
          <Pagination
            meta={workflowsQuery.data?.meta}
            isDisabled={workflowsQuery.isPending}
          />
        }
      >
        {workflowsQuery.isPending ? (
          <TableSkeleton columns={5} />
        ) : (workflowsQuery.data?.items ?? []).length === 0 ? (
          <PageEmptyState
            title={t("empty.title")}
            description={t("empty.description")}
          />
        ) : (
          <DataTable
            tableId="approval-workflows"
            columns={columns}
            data={workflowsQuery.data?.items ?? []}
            getRowId={(r) => r.id}
            label={t("title")}
          />
        )}
      </ListCard>

      <Dialog open={showDialog} onOpenChange={setShowDialog}>
        <DialogContent className="sm:max-w-xl">
          <DialogHeader>
            <DialogTitle>
              {editing ? t("dialog.edit_title") : t("dialog.create_title")}
            </DialogTitle>
            <DialogDescription>{t("dialog.description")}</DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-4 py-2">
            <div className="grid gap-3 sm:grid-cols-2">
              <div>
                <Label>{t("dialog.workflow_name")}</Label>
                <Input
                  className="mt-1"
                  value={wfName}
                  onChange={(e) => setWfName(e.target.value)}
                  placeholder={t("dialog.workflow_name_placeholder")}
                />
              </div>
              <div>
                <Label>{t("dialog.module")}</Label>
                <Select
                  items={moduleOptions}
                  value={wfModule}
                  disabled={Boolean(editing)}
                  onValueChange={(v) =>
                    setWfModule((v as WorkflowModuleType) || "LEAVE")
                  }
                >
                  <SelectTrigger className="mt-1">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {moduleOptions.map((m) => (
                      <SelectItem key={m.value} value={m.value}>
                        {m.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>

            <div className="flex items-center justify-between">
              <Label>{t("dialog.workflow_active")}</Label>
              <Switch checked={wfActive} onCheckedChange={setWfActive} />
            </div>

            <div>
              <div className="mb-2 flex items-center justify-between">
                <Label>{t("dialog.approval_steps")}</Label>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={addStep}
                >
                  <PlusIcon className="size-3.5" />
                  {t("actions.add_step")}
                </Button>
              </div>
              <div className="flex flex-col gap-2">
                {steps.map((step, idx) => (
                  <div
                    key={idx}
                    className="flex flex-wrap items-center gap-2 rounded-lg border p-2.5"
                  >
                    <Badge variant="outline" className="shrink-0">
                      L{idx + 1}
                    </Badge>
                    <div className="min-w-48 flex-1">
                      <Select
                        items={roleItems}
                        value={step.approverRoleId}
                        onValueChange={(val) =>
                          setSteps((prev) =>
                            prev.map((item, i) =>
                              i === idx
                                ? { ...item, approverRoleId: val ?? "" }
                                : item
                            )
                          )
                        }
                      >
                        <SelectTrigger size="sm">
                          <SelectValue placeholder={t("dialog.select_approver_role")} />
                        </SelectTrigger>
                        <SelectContent>
                          {roleItems.map((r) => (
                            <SelectItem key={r.value} value={r.value}>
                              {r.label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    </div>
                    <Select
                      items={[
                        { value: "ANY", label: t("dialog.approval_type_any") },
                        { value: "ALL", label: t("dialog.approval_type_all") },
                      ]}
                      value={step.approvalType ?? "ANY"}
                      onValueChange={(val) =>
                        setSteps((prev) =>
                          prev.map((item, i) =>
                            i === idx
                              ? {
                                  ...item,
                                  approvalType: (val as "ANY" | "ALL") || "ANY",
                                }
                              : item
                          )
                        )
                      }
                    >
                      <SelectTrigger size="sm" className="w-24">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="ANY">{t("dialog.approval_type_any")}</SelectItem>
                        <SelectItem value="ALL">{t("dialog.approval_type_all")}</SelectItem>
                      </SelectContent>
                    </Select>
                    <div className="flex items-center gap-0.5">
                      <Button
                        type="button"
                        size="icon-sm"
                        variant="ghost"
                        disabled={idx === 0}
                        onClick={() => moveStep(idx, -1)}
                      >
                        <ArrowUpIcon className="size-3.5" />
                      </Button>
                      <Button
                        type="button"
                        size="icon-sm"
                        variant="ghost"
                        disabled={idx === steps.length - 1}
                        onClick={() => moveStep(idx, 1)}
                      >
                        <ArrowDownIcon className="size-3.5" />
                      </Button>
                      <Button
                        type="button"
                        size="icon-sm"
                        variant="ghost"
                        disabled={steps.length <= 1}
                        onClick={() => removeStep(idx)}
                      >
                        <Trash2Icon className="size-3.5 text-destructive" />
                      </Button>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setShowDialog(false)}>
              {t("actions.cancel")}
            </Button>
            <Button
              loading={createMut.isPending || updateMut.isPending}
              disabled={!wfName.trim() || !stepsValid}
              onClick={() => {
                const payloadSteps = steps.map((s, i) => ({
                  ...s,
                  stepOrder: i + 1,
                }))
                if (editing) {
                  updateMut.mutate(
                    {
                      id: editing.id,
                      input: {
                        workflowName: wfName.trim(),
                        isActive: wfActive,
                        steps: payloadSteps,
                      },
                    },
                    {
                      onSuccess: () => {
                        setShowDialog(false)
                        toast.success(t("toast.updated"))
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                } else {
                  createMut.mutate(
                    {
                      workflowName: wfName.trim(),
                      moduleType: wfModule,
                      isActive: wfActive,
                      steps: payloadSteps,
                    },
                    {
                      onSuccess: () => {
                        setShowDialog(false)
                        toast.success(t("toast.created"))
                      },
                      onError: (err) => notifyApiError(err),
                    }
                  )
                }
              }}
            >
              {editing ? t("actions.save_changes") : t("actions.create")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={Boolean(deleteTarget)}
        title={t("delete_dialog.title")}
        description={t("delete_dialog.description", {
          name: deleteTarget?.workflowName ?? "",
        })}
        isPending={deleteMut.isPending}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null)
        }}
        onConfirm={() => {
          if (!deleteTarget) return
          deleteMut.mutate(deleteTarget.id, {
            onSuccess: () => {
              setDeleteTarget(null)
              toast.success(t("toast.deleted"))
            },
            onError: (err) => notifyApiError(err),
          })
        }}
      />
    </MotionStack>
  )
}
