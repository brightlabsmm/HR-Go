import { motion } from "framer-motion"
import {
  Building2Icon,
  CameraIcon,
  IdCardIcon,
  MailIcon,
  ShieldCheckIcon,
  type LucideIcon,
} from "lucide-react"
import { useTranslation } from "react-i18next"

import { AccountHeroIllustration } from "@/assets/icons/account-hero-illustration"
import { StatusBadge } from "@/components/common/status-badge"
import { ToneBadge } from "@/components/common/tone-badge"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { Skeleton } from "@/components/ui/skeleton"
import { useMotionVariants } from "@/shared/hooks/use-motion-variants"
import { toast } from "@/shared/stores/toast.store"
import { getInitials } from "@/util/initials"

import type { AuthProfile } from "@/shared/services/auth.service"

interface AccountIdentityCardProps {
  user?: AuthProfile
  isLoading?: boolean
  isPlatform?: boolean
}

interface IdentityMetaItem {
  key: string
  icon: LucideIcon
  text: string
}

function getMetaItems(user: AuthProfile | undefined, isPlatform: boolean) {
  const items: IdentityMetaItem[] = isPlatform
    ? [{ key: "email", icon: MailIcon, text: user?.email ?? "" }]
    : [
        { key: "code", icon: IdCardIcon, text: user?.employeeCode ?? "" },
        { key: "org", icon: Building2Icon, text: user?.organizationName ?? "" },
      ]

  return items.filter((item) => item.text !== "")
}

function AccountIdentitySkeleton() {
  return (
    <div className="flex items-center gap-5" role="status" aria-busy="true">
      <Skeleton className="size-16 rounded-2xl sm:size-20" />
      <div className="flex flex-col gap-2">
        <Skeleton className="h-6 w-44" />
        <Skeleton className="h-4 w-32" />
        <Skeleton className="h-5 w-40" />
      </div>
    </div>
  )
}

export function AccountIdentityCard({
  user,
  isLoading = false,
  isPlatform = false,
}: AccountIdentityCardProps) {
  const { t } = useTranslation("account")
  const { staggerItem } = useMotionVariants()
  const fullName = user?.fullName ?? ""
  const metaItems = getMetaItems(user, isPlatform)
  const photoHint = t("avatar_placeholder_hint")

  const metaLine =
    metaItems.length > 0 ? (
      <p className="flex flex-wrap items-center gap-x-2 gap-y-1 text-small-1 text-muted-foreground">
        {metaItems.map((item, index) => (
          <span key={item.key} className="inline-flex items-center gap-1.5">
            {index > 0 ? <span aria-hidden>·</span> : null}
            <item.icon className="size-4" aria-hidden />
            {item.text}
          </span>
        ))}
      </p>
    ) : null

  const identity = (
    <div className="flex min-w-0 items-center gap-4 sm:gap-5">
      <div className="relative shrink-0">
        <Avatar className="size-16 rounded-2xl after:rounded-2xl sm:size-20">
          <AvatarFallback className="rounded-2xl bg-secondary text-subtitle-2 font-semibold text-secondary-foreground sm:text-subtitle-1">
            {getInitials(...fullName.split(" "))}
          </AvatarFallback>
        </Avatar>
        <button
          type="button"
          title={photoHint}
          aria-label={photoHint}
          onClick={() => toast.info(photoHint)}
          className="absolute -right-1.5 -bottom-1.5 flex size-7 cursor-pointer items-center justify-center rounded-full border border-border bg-surface text-primary shadow-xs transition-colors hover:bg-accent"
        >
          <CameraIcon className="size-3.5" />
        </button>
      </div>
      <div className="flex min-w-0 flex-col gap-1.5">
        <h2 className="text-subtitle-2 font-semibold break-words text-secondary">
          {fullName || "—"}
        </h2>
        {metaLine}
        <div className="flex flex-wrap gap-1.5">
          {user?.status ? <StatusBadge status={user.status} /> : null}
          {user?.roles.map((role) => (
            <ToneBadge key={`${role.roleCode}-${role.branchId ?? ""}`} tone="brand">
              <ShieldCheckIcon className="size-3.5" aria-hidden />
              {role.roleName}
            </ToneBadge>
          ))}
        </div>
      </div>
    </div>
  )

  return (
    <motion.section
      variants={staggerItem}
      className="flex items-center justify-between gap-6 overflow-hidden rounded-xl border border-border bg-surface p-5 shadow-xs md:p-6"
    >
      {isLoading ? <AccountIdentitySkeleton /> : identity}
      <AccountHeroIllustration className="hidden h-28 w-auto shrink-0 sm:block lg:h-32" />
    </motion.section>
  )
}
