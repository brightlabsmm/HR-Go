import { useMemo } from "react"
import { zodResolver } from "@hookform/resolvers/zod"
import { TargetIcon } from "lucide-react"
import { useForm } from "react-hook-form"
import { useTranslation } from "react-i18next"
import { useNavigate, useParams } from "react-router"
import { z } from "zod"

import { applyApiFieldErrors, notifyApiError } from "@/app/api/feedback"
import { ForbiddenState } from "@/components/common/forbidden-state"
import { FormActions } from "@/components/common/form-actions"
import { FormFieldGrid } from "@/components/common/form-field-grid"
import { FormPageHeader } from "@/components/common/form-page-header"
import { FormSection, formStackClassName } from "@/components/common/form-section"
import { FormSkeleton } from "@/components/common/form-skeleton"
import { FormSelectInput } from "@/components/common/form/form-select-input"
import { FormTextInput } from "@/components/common/form/form-text-input"
import { FormTextareaInput } from "@/components/common/form/form-textarea-input"
import { NotFoundState } from "@/components/common/not-found-state"
import { StayAfterCreateCheckbox } from "@/components/common/stay-after-create-checkbox"
import { Button } from "@/components/ui/button"
import { usePermissions } from "@/shared/hooks/use-permissions"
import { useStayAfterCreate } from "@/shared/hooks/use-stay-after-create"
import { useEmployeesQuery } from "@/shared/queries/employee.query"
import {
  useCreateKPIMutation,
  useKPIQuery,
  useUpdateKPIMutation,
} from "@/shared/queries/kpi.query"
import { toast } from "@/shared/stores/toast.store"
import { formatLocalDateInput } from "@/util/format-date"

export function KPIFormPage() {
  const { t } = useTranslation("kpis")
  const { t: tCommon } = useTranslation("common")
  const navigate = useNavigate()
  const { id } = useParams()
  const isEdit = Boolean(id)

  const { can, isPending: isPermissionsPending } = usePermissions()
  const canManage = can("org.kpi.manage")

  const kpiQuery = useKPIQuery(id ?? "")
  const employeesQuery = useEmployeesQuery({ page: 1, limit: 100 })
  const createMutation = useCreateKPIMutation()
  const updateMutation = useUpdateKPIMutation()
  const { stayAfterCreate, setStayAfterCreate, finishCreate } =
    useStayAfterCreate("/kpis")

  const isPending = createMutation.isPending || updateMutation.isPending
  const isLoading = isEdit && kpiQuery.isPending
  const record = kpiQuery.data

  const employeeOptions = useMemo(
    () =>
      (employeesQuery.data?.items ?? []).map((e) => ({
        value: e.id,
        label: `${e.firstName} ${e.lastName} (${e.employeeCode})`,
      })),
    [employeesQuery.data]
  )

  const schema = useMemo(
    () =>
      z.object({
        employeeId: isEdit
          ? z.string()
          : z.string().trim().min(1, t("validation.employee_required")),
        kpiName: z
          .string()
          .trim()
          .min(1, t("validation.metric_required"))
          .max(200, t("validation.metric_max")),
        score: z
          .string()
          .trim()
          .min(1, t("validation.score_required"))
          .refine(
            (val) => {
              const num = Number(val)
              return !Number.isNaN(num) && num >= 0 && num <= 1000
            },
            { message: t("validation.score_range") }
          ),
        evaluationDate: z
          .string()
          .trim()
          .min(1, t("validation.date_required")),
        notes: z
          .string()
          .max(2000, t("validation.notes_max"))
          .optional(),
      }),
    [isEdit, t]
  )

  type FormValues = z.infer<typeof schema>

  const { control, handleSubmit, setError, reset } = useForm<FormValues>({
    resolver: zodResolver(schema),
    values: {
      employeeId: record?.employeeId ?? "",
      kpiName: record?.kpiName ?? "",
      score: record ? String(record.score) : "85",
      evaluationDate: record?.evaluationDate?.slice(0, 10) ?? formatLocalDateInput(new Date()),
      notes: record?.notes ?? "",
    },
  })

  if (!isPermissionsPending && !canManage) {
    return <ForbiddenState backTo="/kpis" backLabel={t("title")} />
  }

  if (isEdit && kpiQuery.isFetched && !record) {
    return (
      <NotFoundState
        backTo="/kpis"
        backLabel={t("title")}
        description={t("form.not_found")}
      />
    )
  }

  return (
    <section className="flex min-h-full flex-1 flex-col gap-6">
      <FormPageHeader
        title={isEdit ? t("form.edit_title") : t("form.create_title")}
        subtitle={
          isEdit
            ? record?.kpiName || t("form.edit_subtitle")
            : t("form.create_subtitle")
        }
      />

      <form
        className={formStackClassName}
        onSubmit={handleSubmit(async (values) => {
          try {
            if (isEdit && id) {
              await updateMutation.mutateAsync({
                id,
                input: {
                  kpiName: values.kpiName.trim(),
                  score: Number(values.score),
                  evaluationDate: values.evaluationDate,
                  notes: values.notes?.trim() || null,
                },
              })
              toast.success(t("toast.updated"))
              void navigate(`/kpis/${id}`)
            } else {
              await createMutation.mutateAsync({
                employeeId: values.employeeId,
                kpiName: values.kpiName.trim(),
                score: Number(values.score),
                evaluationDate: values.evaluationDate,
                notes: values.notes?.trim() || null,
              })
              toast.success(t("toast.created"))
              finishCreate(() =>
                reset({
                  employeeId: "",
                  kpiName: "",
                  score: "85",
                  evaluationDate: formatLocalDateInput(new Date()),
                  notes: "",
                })
              )
            }
          } catch (error) {
            if (!applyApiFieldErrors(error, setError)) {
              notifyApiError(error)
            }
          }
        })}
      >
        <FormSection
          legend={t("form.section_legend")}
          description={t("form.section_description")}
          icon={<TargetIcon />}
        >
          {isLoading ? (
            <FormSkeleton fields={5} columns={2} />
          ) : (
            <FormFieldGrid>
              <FormSelectInput
                control={control}
                name="employeeId"
                required={!isEdit}
                label={t("columns.employee")}
                placeholder={t("form.select_employee")}
                options={employeeOptions}
                disabled={isEdit || isPending}
              />
              <FormTextInput
                control={control}
                name="kpiName"
                required
                maxLength={200}
                label={t("form.metric_label")}
                placeholder={t("form.metric_placeholder")}
                disabled={isPending}
              />
              <FormTextInput
                control={control}
                name="score"
                type="number"
                required
                label={t("columns.score")}
                placeholder="85"
                disabled={isPending}
              />
              <FormTextInput
                control={control}
                name="evaluationDate"
                type="date"
                required
                label={t("columns.evaluation_date")}
                disabled={isPending}
              />
              <FormTextareaInput
                control={control}
                name="notes"
                maxLength={2000}
                label={t("columns.notes")}
                placeholder={t("form.notes_placeholder")}
                className="lg:col-span-2"
                disabled={isPending}
              />
            </FormFieldGrid>
          )}
        </FormSection>

        <FormActions
          start={
            isEdit ? undefined : (
              <StayAfterCreateCheckbox
                checked={stayAfterCreate}
                onCheckedChange={setStayAfterCreate}
                disabled={isPending}
              />
            )
          }
        >
          <Button
            type="button"
            variant="outline"
            disabled={isPending}
            onClick={() => void navigate(isEdit && id ? `/kpis/${id}` : "/kpis")}
          >
            {tCommon("actions.cancel")}
          </Button>
          <Button type="submit" loading={isPending} disabled={isLoading}>
            {isEdit ? t("actions.save_changes") : t("actions.record")}
          </Button>
        </FormActions>
      </form>
    </section>
  )
}
