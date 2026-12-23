import { cn } from "@/lib/utils"
import { CircleCheckIcon, CircleIcon } from "lucide-react"
import { useTranslation } from "react-i18next"

import { isCommonPassword } from "@/util/password"

interface PasswordRuleHintsProps {
  password: string
}

const PASSWORD_RULES = [
  { key: "min_length", test: (value: string) => value.length >= 8 },
  { key: "uppercase", test: (value: string) => /[A-Z]/.test(value) },
  { key: "lowercase", test: (value: string) => /[a-z]/.test(value) },
  { key: "digit", test: (value: string) => /\d/.test(value) },
  {
    key: "not_common",
    test: (value: string) => value.length > 0 && !isCommonPassword(value),
  },
] as const

export function PasswordRuleHints({ password }: PasswordRuleHintsProps) {
  const { t } = useTranslation("account")

  return (
    <ul
      aria-label={t("change_password.rules.label")}
      className="flex flex-wrap gap-x-4 gap-y-1.5"
    >
      {PASSWORD_RULES.map((rule) => {
        const isMet = rule.test(password)
        const Icon = isMet ? CircleCheckIcon : CircleIcon

        return (
          <li
            key={rule.key}
            className={cn(
              "inline-flex items-center gap-1.5 text-small-2",
              isMet ? "text-success" : "text-muted-foreground"
            )}
          >
            <Icon className="size-3.5" aria-hidden />
            {t(`change_password.rules.${rule.key}`)}
          </li>
        )
      })}
    </ul>
  )
}
