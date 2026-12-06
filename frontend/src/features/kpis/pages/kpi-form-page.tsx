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

function todayISO() {
  return new Date().toISOString().slice(0, 10)
}

export function KPIFormPage() {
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
          : z.string().trim().min(1, "Employee is required."),
        kpiName: z
          .string()
          .trim()
          .min(1, "KPI metric name is required.")
          .max(200, "KPI metric name must not exceed 200 characters."),
        score: z
          .string()
          .trim()
          .min(1, "Score is required.")
          .refine(
            (val) => {
              const num = Number(val)
              return !Number.isNaN(num) && num >= 0 && num <= 1000
            },
            { message: "Score must be between 0 and 1000." }
          ),
        evaluationDate: z
          .string()
          .trim()
          .min(1, "Evaluation date is required."),
        notes: z
          .string()
          .max(2000, "Notes must not exceed 2000 characters.")
          .optional(),
      }),
    [isEdit]
  )

  type FormValues = z.infer<typeof schema>

  const { control, handleSubmit, setError, reset } = useForm<FormValues>({
    resolver: zodResolver(schema),
    values: {
      employeeId: record?.employeeId ?? "",
      kpiName: record?.kpiName ?? "",
      score: record ? String(record.score) : "85",
      evaluationDate: record?.evaluationDate?.slice(0, 10) ?? todayISO(),
      notes: record?.notes ?? "",
    },
  })

  if (!isPermissionsPending && !canManage) {
    return <ForbiddenState backTo="/kpis" backLabel="KPI Evaluations" />
  }

  if (isEdit && kpiQuery.isFetched && !record) {
    return (
      <NotFoundState
        backTo="/kpis"
        backLabel="KPI Evaluations"
        description="KPI evaluation record not found."
      />
    )
  }

  return (
    <section className="flex min-h-full flex-1 flex-col gap-6">
      <FormPageHeader
        title={isEdit ? "Edit KPI Evaluation" : "Record KPI Evaluation"}
        subtitle={
          isEdit
            ? record?.kpiName || "Update the employee's KPI evaluation details."
            : "Enter the evaluation score, date, and remarks for the employee."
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
              toast.success("KPI evaluation updated.")
              void navigate(`/kpis/${id}`)
            } else {
              await createMutation.mutateAsync({
                employeeId: values.employeeId,
                kpiName: values.kpiName.trim(),
                score: Number(values.score),
                evaluationDate: values.evaluationDate,
                notes: values.notes?.trim() || null,
              })
              toast.success("KPI evaluation recorded.")
              finishCreate(() =>
                reset({
                  employeeId: "",
                  kpiName: "",
                  score: "85",
                  evaluationDate: todayISO(),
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
          legend="KPI Evaluation Information"
          description="Select the employee and enter their KPI metric, score, and evaluation date."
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
                label="Employee"
                placeholder="Select employee"
                options={employeeOptions}
                disabled={isEdit || isPending}
              />
              <FormTextInput
                control={control}
                name="kpiName"
                required
                maxLength={200}
                label="KPI Metric Name"
                placeholder="Q4 Delivery Quality"
                disabled={isPending}
              />
              <FormTextInput
                control={control}
                name="score"
                type="number"
                required
                label="Score"
                placeholder="85"
                disabled={isPending}
              />
              <FormTextInput
                control={control}
                name="evaluationDate"
                type="date"
                required
                label="Evaluation Date"
                disabled={isPending}
              />
              <FormTextareaInput
                control={control}
                name="notes"
                maxLength={2000}
                label="Notes"
                placeholder="Performance review notes..."
                className="md:col-span-2"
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
            {isEdit ? "Save Changes" : "Record KPI"}
          </Button>
        </FormActions>
      </form>
    </section>
  )
}
