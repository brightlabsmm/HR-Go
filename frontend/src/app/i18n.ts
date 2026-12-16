import i18n from "i18next"
import { initReactI18next } from "react-i18next"

import { DEFAULT_LOCALE, SUPPORTED_LOCALES } from "@/constants/locales"
import { useLocaleStore } from "@/shared/stores/locale.store"

import enAccount from "@/locales/en/account.json"
import enAuth from "@/locales/en/auth.json"
import enBranches from "@/locales/en/branches.json"
import enCommon from "@/locales/en/common.json"
import enDepartments from "@/locales/en/departments.json"
import enHome from "@/locales/en/home.json"
import enOrganizations from "@/locales/en/organizations.json"
import enOrganizationSettings from "@/locales/en/organization-settings.json"
import enPositions from "@/locales/en/positions.json"
import enRoles from "@/locales/en/roles.json"
import enUsers from "@/locales/en/users.json"
import enEmployees from "@/locales/en/employees.json"
import enShifts from "@/locales/en/shifts.json"
import enHolidays from "@/locales/en/holidays.json"
import enAttendance from "@/locales/en/attendance.json"
import enLeave from "@/locales/en/leave.json"
import enWorkflows from "@/locales/en/workflows.json"
import enKpis from "@/locales/en/kpis.json"
import enOvertime from "@/locales/en/overtime.json"
import enPlatformSettings from "@/locales/en/platform-settings.json"
import enReports from "@/locales/en/reports.json"
import myAccount from "@/locales/my/account.json"
import myAttendance from "@/locales/my/attendance.json"
import myAuth from "@/locales/my/auth.json"
import myBranches from "@/locales/my/branches.json"
import myCommon from "@/locales/my/common.json"
import myDepartments from "@/locales/my/departments.json"
import myEmployees from "@/locales/my/employees.json"
import myHolidays from "@/locales/my/holidays.json"
import myHome from "@/locales/my/home.json"
import myLeave from "@/locales/my/leave.json"
import myOrganizations from "@/locales/my/organizations.json"
import myOrganizationSettings from "@/locales/my/organization-settings.json"
import myPositions from "@/locales/my/positions.json"
import myRoles from "@/locales/my/roles.json"
import myShifts from "@/locales/my/shifts.json"
import myUsers from "@/locales/my/users.json"
import myWorkflows from "@/locales/my/workflows.json"
import myKpis from "@/locales/my/kpis.json"
import myOvertime from "@/locales/my/overtime.json"
import myPlatformSettings from "@/locales/my/platform-settings.json"
import myReports from "@/locales/my/reports.json"
import thAccount from "@/locales/th/account.json"
import thAttendance from "@/locales/th/attendance.json"
import thAuth from "@/locales/th/auth.json"
import thBranches from "@/locales/th/branches.json"
import thCommon from "@/locales/th/common.json"
import thDepartments from "@/locales/th/departments.json"
import thEmployees from "@/locales/th/employees.json"
import thHolidays from "@/locales/th/holidays.json"
import thHome from "@/locales/th/home.json"
import thLeave from "@/locales/th/leave.json"
import thOrganizations from "@/locales/th/organizations.json"
import thOrganizationSettings from "@/locales/th/organization-settings.json"
import thPositions from "@/locales/th/positions.json"
import thRoles from "@/locales/th/roles.json"
import thShifts from "@/locales/th/shifts.json"
import thUsers from "@/locales/th/users.json"
import thWorkflows from "@/locales/th/workflows.json"
import thKpis from "@/locales/th/kpis.json"
import thOvertime from "@/locales/th/overtime.json"
import thPlatformSettings from "@/locales/th/platform-settings.json"
import thReports from "@/locales/th/reports.json"
import zhAccount from "@/locales/zh/account.json"
import zhAttendance from "@/locales/zh/attendance.json"
import zhAuth from "@/locales/zh/auth.json"
import zhBranches from "@/locales/zh/branches.json"
import zhCommon from "@/locales/zh/common.json"
import zhDepartments from "@/locales/zh/departments.json"
import zhEmployees from "@/locales/zh/employees.json"
import zhHolidays from "@/locales/zh/holidays.json"
import zhHome from "@/locales/zh/home.json"
import zhLeave from "@/locales/zh/leave.json"
import zhOrganizations from "@/locales/zh/organizations.json"
import zhOrganizationSettings from "@/locales/zh/organization-settings.json"
import zhPositions from "@/locales/zh/positions.json"
import zhRoles from "@/locales/zh/roles.json"
import zhShifts from "@/locales/zh/shifts.json"
import zhUsers from "@/locales/zh/users.json"
import zhWorkflows from "@/locales/zh/workflows.json"
import zhKpis from "@/locales/zh/kpis.json"
import zhOvertime from "@/locales/zh/overtime.json"
import zhPlatformSettings from "@/locales/zh/platform-settings.json"
import zhReports from "@/locales/zh/reports.json"

const resources = {
  en: {
    common: enCommon,
    auth: enAuth,
    home: enHome,
    branches: enBranches,
    organizations: enOrganizations,
    organization_settings: enOrganizationSettings,
    departments: enDepartments,
    positions: enPositions,
    users: enUsers,
    roles: enRoles,
    account: enAccount,
    employees: enEmployees,
    shifts: enShifts,
    holidays: enHolidays,
    attendance: enAttendance,
    leave: enLeave,
    overtime: enOvertime,
    workflows: enWorkflows,
    kpis: enKpis,
    platform_settings: enPlatformSettings,
    reports: enReports,
  },
  th: {
    common: thCommon,
    auth: thAuth,
    home: thHome,
    branches: thBranches,
    organizations: thOrganizations,
    organization_settings: thOrganizationSettings,
    departments: thDepartments,
    positions: thPositions,
    users: thUsers,
    roles: thRoles,
    account: thAccount,
    employees: thEmployees,
    shifts: thShifts,
    holidays: thHolidays,
    attendance: thAttendance,
    leave: thLeave,
    overtime: thOvertime,
    workflows: thWorkflows,
    kpis: thKpis,
    platform_settings: thPlatformSettings,
    reports: thReports,
  },
  zh: {
    common: zhCommon,
    auth: zhAuth,
    home: zhHome,
    branches: zhBranches,
    organizations: zhOrganizations,
    organization_settings: zhOrganizationSettings,
    departments: zhDepartments,
    positions: zhPositions,
    users: zhUsers,
    roles: zhRoles,
    account: zhAccount,
    employees: zhEmployees,
    shifts: zhShifts,
    holidays: zhHolidays,
    attendance: zhAttendance,
    leave: zhLeave,
    overtime: zhOvertime,
    workflows: zhWorkflows,
    kpis: zhKpis,
    platform_settings: zhPlatformSettings,
    reports: zhReports,
  },
  my: {
    common: myCommon,
    auth: myAuth,
    home: myHome,
    branches: myBranches,
    organizations: myOrganizations,
    organization_settings: myOrganizationSettings,
    departments: myDepartments,
    positions: myPositions,
    users: myUsers,
    roles: myRoles,
    account: myAccount,
    employees: myEmployees,
    shifts: myShifts,
    holidays: myHolidays,
    attendance: myAttendance,
    leave: myLeave,
    overtime: myOvertime,
    workflows: myWorkflows,
    kpis: myKpis,
    platform_settings: myPlatformSettings,
    reports: myReports,
  },
}

const setDocumentLanguage = (locale: string) => {
  if (typeof document !== "undefined") {
    document.documentElement.lang = locale
  }
}

void i18n.use(initReactI18next).init({
  resources,
  lng: useLocaleStore.getState().locale,
  fallbackLng: DEFAULT_LOCALE,
  supportedLngs: [...SUPPORTED_LOCALES],
  ns: [
    "common",
    "auth",
    "home",
    "branches",
    "organizations",
    "departments",
    "positions",
    "users",
    "roles",
    "account",
    "employees",
    "shifts",
    "holidays",
    "attendance",
    "leave",
    "overtime",
    "workflows",
    "kpis",
    "platform_settings",
    "reports",
  ],
  defaultNS: "common",
  interpolation: {
    escapeValue: false,
  },
})

setDocumentLanguage(i18n.language)
i18n.on("languageChanged", setDocumentLanguage)

useLocaleStore.subscribe((state) => {
  if (i18n.language !== state.locale) {
    void i18n.changeLanguage(state.locale)
  }
})

const syncLocale = (locale: string) => {
  if (i18n.language !== locale) {
    void i18n.changeLanguage(locale)
  }
}

if (useLocaleStore.persist?.hasHydrated?.()) {
  syncLocale(useLocaleStore.getState().locale)
} else if (useLocaleStore.persist?.onFinishHydration) {
  useLocaleStore.persist.onFinishHydration((state) => {
    syncLocale(state.locale)
  })
}

export { i18n }
