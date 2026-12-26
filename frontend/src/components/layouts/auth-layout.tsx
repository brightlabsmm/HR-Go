import { useTranslation } from "react-i18next"
import { Navigate, Outlet, useLocation } from "react-router"

import { Logo } from "@/assets/icons/logo"
import changePasswordBanner from "@/assets/images/change-password.svg"
import loginBanner from "@/assets/images/login.svg"
import { LanguageSwitcher } from "@/components/core/language-switcher"
import { useAuthStore } from "@/shared/stores/auth.store"

interface BrandPanelProps {
  pathname: string
}

function resolveBanner(pathname: string) {
  if (pathname === "/change-password") {
    return {
      src: changePasswordBanner,
      altKey: "brand.banner_change_password",
    } as const
  }

  return {
    src: loginBanner,
    altKey: "brand.banner_login",
  } as const
}

function BrandPanel({ pathname }: BrandPanelProps) {
  const { t } = useTranslation("common")
  const banner = resolveBanner(pathname)

  return (
    <aside className="relative hidden overflow-hidden bg-auth-banner lg:block">
      <img
        src={banner.src}
        alt={t(banner.altKey)}
        width={585}
        height={860}
        draggable={false}
        className="block h-full w-full object-cover object-center"
      />
    </aside>
  )
}

export function AuthLayout() {
  const location = useLocation()
  const accessToken = useAuthStore((state) => state.accessToken)
  const mustChangePassword = useAuthStore((state) => state.mustChangePassword)

  if (accessToken && location.pathname === "/login") {
    return <Navigate to={mustChangePassword ? "/change-password" : "/"} replace />
  }

  if (location.pathname === "/change-password") {
    if (!accessToken) {
      return <Navigate to="/login" replace />
    }
    if (!mustChangePassword) {
      return <Navigate to="/" replace />
    }
  }

  return (
    <div className="flex min-h-svh w-full items-center justify-center bg-background p-4 sm:p-6 lg:p-10">
      <div className="grid w-full max-w-[960px] overflow-hidden rounded-2xl border border-border/60 bg-surface shadow-md lg:grid-cols-2">
        <BrandPanel pathname={location.pathname} />
        <div className="flex flex-col px-6 py-7 sm:px-10 sm:py-8 lg:px-12 lg:py-9">
          <div className="flex items-center justify-between gap-4">
            <Logo className="h-8 w-auto lg:hidden" />
            <div className="ml-auto">
              <LanguageSwitcher appearance="plain" />
            </div>
          </div>
          <div className="mx-auto flex w-full max-w-[380px] flex-1 flex-col justify-center py-6 lg:py-8">
            <Outlet />
          </div>
        </div>
      </div>
    </div>
  )
}
