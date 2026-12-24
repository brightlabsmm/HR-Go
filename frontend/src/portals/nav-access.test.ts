import { describe, expect, it } from "vitest"

import { canAccessPath, visibleNavItems } from "@/portals/nav"
import { ORGANIZATION_NAV } from "@/portals/organization/nav"
import { PLATFORM_NAV } from "@/portals/platform/nav"
import { hasPermission } from "@/shared/hooks/use-permissions"

import type { PortalNavItem } from "@/portals/types"

// Permissions the backend migrations seed for the built-in roles.
const SUPPORT = [
  "org.branch.read",
  "org.department.read",
  "org.kpi.read",
  "org.position.read",
  "org.report.export",
  "org.report.read",
  "org.role.read",
  "org.user.read",
  "org.workflow.read",
]
const BRANCH_MANAGER = [
  "org.attendance.approve",
  "org.attendance.correct",
  "org.attendance.create",
  "org.attendance.read",
  "org.attendance.update",
  "org.branch.read",
  "org.branch.update",
  "org.department.read",
  "org.employee.read",
  "org.employee.update",
  "org.holiday.read",
  "org.kpi.read",
  "org.leave.approve",
  "org.leave.create",
  "org.leave.read",
  "org.mobile.access",
  "org.overtime.approve",
  "org.overtime.create",
  "org.overtime.read",
  "org.position.read",
  "org.report.export",
  "org.report.read",
  "org.shift.assign",
  "org.shift.read",
  "org.user.read",
  "org.workflow.read",
]
const DEPARTMENT_MANAGER = [
  "org.branch.read",
  "org.department.read",
  "org.department.update",
  "org.kpi.read",
  "org.position.read",
  "org.report.export",
  "org.report.read",
  "org.user.read",
  "org.workflow.read",
]
const EMPLOYEE = [
  "org.attendance.correct",
  "org.branch.read",
  "org.department.read",
  "org.holiday.read",
  "org.leave.create",
  "org.leave.read",
  "org.mobile.access",
  "org.overtime.create",
  "org.overtime.read",
  "org.position.read",
]
const PLATFORM_SUPPORT = [
  "platform.audit.read",
  "platform.organization.read",
  "platform.permission.read",
  "platform.report.export",
  "platform.report.read",
  "platform.role.read",
  "platform.setting.read",
  "platform.user.read",
]

function canWith(permissions: string[]) {
  return (code: string) => hasPermission(permissions, code)
}

function paths(items: PortalNavItem[], permissions: string[]) {
  return visibleNavItems(items, canWith(permissions), true).map(
    (item) => item.to
  )
}

describe("menu for built-in roles", () => {
  it("shows a branch manager every page the role can read", () => {
    expect(paths(ORGANIZATION_NAV, BRANCH_MANAGER)).toEqual([
      "/",
      "/branches",
      "/departments",
      "/positions",
      "/employees",
      "/kpis",
      "/attendance",
      "/attendance/imports",
      "/shifts",
      "/holidays",
      "/leave",
      "/leave-types",
      "/overtime",
      "/workflows",
      "/reports",
      "/account",
    ])
  })

  it("shows a department manager the readable pages", () => {
    expect(paths(ORGANIZATION_NAV, DEPARTMENT_MANAGER)).toEqual([
      "/",
      "/branches",
      "/departments",
      "/positions",
      "/kpis",
      "/workflows",
      "/reports",
      "/account",
    ])
  })

  it("shows support roles the readable pages", () => {
    expect(paths(ORGANIZATION_NAV, SUPPORT)).toEqual([
      "/",
      "/branches",
      "/departments",
      "/positions",
      "/kpis",
      "/workflows",
      "/reports",
      "/roles",
      "/account",
    ])
  })

  it("hides organization-wide leave and overtime requests from employees", () => {
    const visible = paths(ORGANIZATION_NAV, EMPLOYEE)

    expect(visible).not.toContain("/leave")
    expect(visible).not.toContain("/overtime")
    expect(visible).toContain("/holidays")
  })

  it("shows platform support every platform page", () => {
    expect(paths(PLATFORM_NAV, PLATFORM_SUPPORT)).toEqual(
      PLATFORM_NAV.map((item) => item.to)
    )
  })
})

describe("create and edit routes", () => {
  it("need their own permission, not just read", () => {
    const can = canWith(BRANCH_MANAGER)
    const allowed = (path: string) =>
      canAccessPath(ORGANIZATION_NAV, path, can, true)

    expect(allowed("/branches/branch-1")).toBe(true)
    expect(allowed("/branches/branch-1/edit")).toBe(true)
    expect(allowed("/branches/new")).toBe(false)
    expect(allowed("/employees/emp-1/edit")).toBe(true)
    expect(allowed("/employees/new")).toBe(false)
    expect(allowed("/departments/dep-1/edit")).toBe(false)
    expect(allowed("/positions/new")).toBe(false)
    expect(allowed("/shifts/shift-1/edit")).toBe(false)
    expect(allowed("/holidays/new")).toBe(false)
    expect(allowed("/kpis/new")).toBe(false)
  })

  it("are blocked for platform support", () => {
    const can = canWith(PLATFORM_SUPPORT)
    const allowed = (path: string) =>
      canAccessPath(PLATFORM_NAV, path, can, true)

    expect(allowed("/organizations/org-1")).toBe(true)
    expect(allowed("/organizations/new")).toBe(false)
    expect(allowed("/organizations/org-1/edit")).toBe(false)
    expect(allowed("/organizations/org-1/create-admin")).toBe(false)
    expect(allowed("/users/user-1")).toBe(true)
    expect(allowed("/users/new")).toBe(false)
    expect(allowed("/users/user-1/edit")).toBe(false)
  })

  it("are open to holders of the wildcard permission", () => {
    expect(
      canAccessPath(ORGANIZATION_NAV, "/branches/new", canWith(["org.all"]), true)
    ).toBe(true)
  })

  it("leaves paths without a menu item to the page itself", () => {
    expect(
      canAccessPath(ORGANIZATION_NAV, "/users/new", canWith([]), true)
    ).toBe(true)
  })
})
