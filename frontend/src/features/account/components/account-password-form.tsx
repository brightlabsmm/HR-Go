import { useEffect, useMemo, useState } from "react"
import { zodResolver } from "@hookform/resolvers/zod"
import { useForm, useWatch } from "react-hook-form"
import { useTranslation } from "react-i18next"
import { z } from "zod"

import { FormFieldGrid } from "@/components/common/form-field-grid"
import { FormPasswordInput } from "@/components/common/form/form-password-input"
import { PASSWORD_PATTERN } from "@/constants/timezones"
import { PasswordRuleHints } from "@/features/account/components/password-rule-hints"
import { getAuthErrorAlert } from "@/features/auth/auth-error-alert"
import { AuthAlert } from "@/features/auth/components/auth-alert"
import { useChangePasswordMutation } from "@/shared/queries/auth.query"
import { toast } from "@/shared/stores/toast.store"
import { isCommonPassword } from "@/util/password"

interface AccountPasswordFormProps {
  formId: string
  onPendingChange?: (isPending: boolean) => void
  onDirtyChange?: (isDirty: boolean) => void
  onSuccess?: () => void
}

export function AccountPasswordForm({
  formId,
  onPendingChange,
  onDirtyChange,
  onSuccess,
}: AccountPasswordFormProps) {
  const { t } = useTranslation("account")
  const { t: tAuth } = useTranslation("auth")
  const changePasswordMutation = useChangePasswordMutation()

  const [authError, setAuthError] = useState<{
    title: string
    description?: string
  } | null>(null)

  const schema = useMemo(
    () =>
      z
        .object({
          currentPassword: z
            .string()
            .min(1, t("change_password.current_password_required")),
          newPassword: z
            .string()
            .min(8, t("change_password.new_password_min"))
            .regex(
              PASSWORD_PATTERN,
              t("change_password.new_password_complexity")
            )
            .refine((val) => !isCommonPassword(val), {
              message: t("change_password.password_common"),
            }),
          confirmPassword: z
            .string()
            .min(1, t("change_password.confirm_password_required")),
        })
        .refine((data) => data.newPassword === data.confirmPassword, {
          message: t("change_password.passwords_must_match"),
          path: ["confirmPassword"],
        })
        .refine((data) => data.currentPassword !== data.newPassword, {
          message: t("change_password.password_must_differ"),
          path: ["newPassword"],
        }),
    [t]
  )

  type FormValues = z.infer<typeof schema>

  const { control, handleSubmit, reset, formState } = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: {
      currentPassword: "",
      newPassword: "",
      confirmPassword: "",
    },
  })

  const newPassword = useWatch({ control, name: "newPassword" })

  useEffect(() => {
    onPendingChange?.(changePasswordMutation.isPending)
  }, [changePasswordMutation.isPending, onPendingChange])

  useEffect(() => {
    onDirtyChange?.(formState.isDirty)
  }, [formState.isDirty, onDirtyChange])

  const onSubmit = async (values: FormValues) => {
    setAuthError(null)
    try {
      await changePasswordMutation.mutateAsync({
        currentPassword: values.currentPassword,
        newPassword: values.newPassword,
        confirmPassword: values.confirmPassword,
      })
      toast.success(t("change_password.success"))
      reset({
        currentPassword: "",
        newPassword: "",
        confirmPassword: "",
      })
      onSuccess?.()
    } catch (error) {
      setAuthError(getAuthErrorAlert(error, tAuth))
    }
  }

  return (
    <form
      id={formId}
      onSubmit={handleSubmit(onSubmit)}
      className="flex flex-col gap-5"
    >
      {authError ? (
        <AuthAlert
          title={authError.title}
          description={authError.description}
        />
      ) : null}
      <FormFieldGrid>
        <FormPasswordInput
          control={control}
          name="currentPassword"
          label={t("change_password.current_password")}
          placeholder={t("change_password.current_password_placeholder", "Enter current password")}
          className="lg:col-span-2"
          required
          autoComplete="current-password"
          disabled={changePasswordMutation.isPending}
        />
        <FormPasswordInput
          control={control}
          name="newPassword"
          label={t("change_password.new_password")}
          placeholder={t("change_password.new_password_placeholder", "Enter new password")}
          required
          autoComplete="new-password"
          disabled={changePasswordMutation.isPending}
        />
        <FormPasswordInput
          control={control}
          name="confirmPassword"
          label={t("change_password.confirm_password")}
          placeholder={t("change_password.confirm_password_placeholder", "Enter new password")}
          required
          autoComplete="new-password"
          disabled={changePasswordMutation.isPending}
        />
      </FormFieldGrid>
      <PasswordRuleHints password={newPassword} />
    </form>
  )
}
