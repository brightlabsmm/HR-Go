import { useState } from "react"
import { PencilIcon, Trash2Icon } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Link, useNavigate, useParams } from "react-router"

import { notifyApiError } from "@/app/api/feedback"
import { ConfirmDialog } from "@/components/common/confirm-dialog"
import { DetailActionButton } from "@/components/common/detail-action-button"
import { DetailList } from "@/components/common/detail-list"
import { FormSkeleton } from "@/components/common/form-skeleton"
import { MotionStack } from "@/components/common/motion-stack"
import { NotFoundState } from "@/components/common/not-found-state"
import { PageHeader } from "@/components/common/page-header"
import { ProfileSummaryCard } from "@/components/common/profile-summary-card"
import { ToneBadge } from "@/components/common/tone-badge"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useDeleteKPIMutation, useKPIQuery } from "@/shared/queries/kpi.query"
import { toast } from "@/shared/stores/toast.store"
import { formatDate, formatDateTime } from "@/util/format-date"
import { getInitials } from "@/util/initials"

function scoreTone(score: number) {
  if (score >= 85) return "success" as const
  if (score >= 70) return "info" as const
  if (score >= 50) return "warning" as const
  return "destructive" as const
}

export function KPIDetailPage() {
  const { i18n } = useTranslation()
  const { t: tCommon } = useTranslation("common")
  const navigate = useNavigate()
  const { id = "" } = useParams()

  const kpiQuery = useKPIQuery(id)
  const record = kpiQuery.data
  const deleteMutation = useDeleteKPIMutation()
  const { can } = usePermissions()
  const canManage = can("org.kpi.manage")
  const [showDeleteDialog, setShowDeleteDialog] = useState(false)

  if (!record && kpiQuery.isFetched) {
    return (
      <NotFoundState
        backTo="/kpis"
        backLabel="KPI Evaluations"
        description="KPI evaluation record not found."
      />
    )
  }

  const displayName = record?.kpiName ?? ""
  const employeeLabel = record?.employeeName || record?.employeeId || "—"

  const detailItems = [
    {
      label: "Employee",
      value: record?.employeeId ? (
        <Link
          to={`/employees/${record.employeeId}`}
          className="font-medium text-primary hover:underline"
        >
          {employeeLabel}
        </Link>
      ) : (
        "—"
      ),
    },
    {
      label: "Employee Code",
      value: record?.employeeCode,
      mono: true,
    },
    {
      label: "KPI Metric",
      value: record?.kpiName,
    },
    {
      label: "Score",
      value:
        record !== undefined ? (
          <ToneBadge tone={scoreTone(record.score)}>
            {String(record.score)}
          </ToneBadge>
        ) : (
          "—"
        ),
    },
    {
      label: "Evaluation Date",
      value: record?.evaluationDate
        ? formatDate(record.evaluationDate, i18n.language)
        : "—",
    },
    {
      label: "Evaluator",
      value: record?.evaluatedByName || "—",
    },
    {
      label: "Notes",
      value: record?.notes || "—",
      fullWidth: true,
    },
    {
      label: "Created At",
      value: record?.createdAt
        ? formatDateTime(record.createdAt, i18n.language)
        : "—",
    },
    {
      label: "Updated At",
      value: record?.updatedAt
        ? formatDateTime(record.updatedAt, i18n.language)
        : "—",
    },
  ]

  return (
    <MotionStack className="flex flex-col gap-8 pb-6">
      <PageHeader
        title={displayName || "KPI Evaluation"}
        description={record ? `${employeeLabel}${record.employeeCode ? ` · ${record.employeeCode}` : ""}` : undefined}
        backTo="/kpis"
        backLabel="KPI Evaluations"
        actions={
          canManage && record ? (
            <div className="flex flex-wrap items-center gap-2">
              <DetailActionButton
                tone="primary"
                onClick={() => void navigate(`/kpis/${record.id}/edit`)}
              >
                <PencilIcon />
                {tCommon("actions.edit")}
              </DetailActionButton>
              <DetailActionButton
                tone="destructive"
                onClick={() => setShowDeleteDialog(true)}
              >
                <Trash2Icon />
                {tCommon("actions.delete")}
              </DetailActionButton>
            </div>
          ) : null
        }
      />

      <div className="grid items-start gap-12 lg:grid-cols-[18.75rem_minmax(0,1fr)]">
        <ProfileSummaryCard
          isLoading={kpiQuery.isPending}
          avatarSize="xl"
          title={displayName}
          subtitle={record?.employeeName || record?.employeeCode}
          initials={getInitials(...(displayName || "KP").split(" "))}
          badges={
            record ? (
              <ToneBadge tone={scoreTone(record.score)}>
                Score: {record.score}
              </ToneBadge>
            ) : null
          }
        />

        <div className="flex min-w-0 flex-col gap-6 rounded-lg border border-border bg-surface p-6">
          <h2 className="text-body-1 font-semibold text-foreground">
            Evaluation Details
          </h2>
          {kpiQuery.isPending ? (
            <FormSkeleton fields={6} columns={2} />
          ) : (
            <DetailList columns={2} items={detailItems} />
          )}
        </div>
      </div>

      <ConfirmDialog
        open={showDeleteDialog}
        title="Delete KPI Evaluation?"
        description="This action permanently deletes this KPI evaluation record."
        confirmLabel={tCommon("actions.delete")}
        confirmVariant="destructive"
        isPending={deleteMutation.isPending}
        onOpenChange={setShowDeleteDialog}
        onConfirm={() => {
          if (!record) return
          deleteMutation.mutate(record.id, {
            onSuccess: () => {
              toast.success("KPI record deleted.")
              setShowDeleteDialog(false)
              void navigate("/kpis", { replace: true })
            },
            onError: (err) => notifyApiError(err),
          })
        }}
      />
    </MotionStack>
  )
}
