# Multi-Tenant Org Policies, Starter Defaults & Onboarding Rules

## 1. Current Multi-Tenant Scoping

All organization HR policies and schedules in HR-Go are isolated per tenant using `organization_id`:

| Policy Domain | Table(s) | Scoping & Behavior |
|---|---|---|
| Leave Types & Rules | `leave_types`, `leave_rules`, `leave_balances`, `leave_adjustments` | Strictly `organization_id NOT NULL`. Unique leave codes per `(organization_id, code)`. Each org configures its own allowances, paid/unpaid flags, notice days, consecutive caps, half-day toggle, carry-over limit, accrual type, and optional `approval_workflow_id`. |
| Holidays | `holidays` | `organization_id NOT NULL`, with nullable `branch_id` supporting both company-wide holidays (`branch_id IS NULL`) and branch-specific holidays. |
| Overtime Categories & Rules | `overtime_categories`, `overtime_rules` | Strictly `organization_id NOT NULL`. Each org defines rate multipliers, min minutes, daily caps, pre-approval requirement, and workflow routing. |
| Shifts & Assignments | `shifts`, `employee_shift_assignments` | `organization_id NOT NULL`, optional `branch_id`, and `is_default` fallback shift per org. |
| Company Settings | `organization_settings` | Per-org `(organization_id, setting_key, setting_value)` map. Attendance & mobile services read `timezone`, `attendance_grace_period_minutes` / `grace_period_minutes`, and `work_days`, falling back to the country's `default_timezone` (or `Asia/Yangon`), `15` minutes grace, and `MONDAY`–`FRIDAY`. |
| Attendance Periods & Workflows | `attendance_locks`, `approval_workflows`, `approval_workflow_steps` | Scoped per `organization_id` (plus optional `branch_id` on `attendance_locks`). |

---

## 2. Current Onboarding Gap for New Organizations

In `backend/internal/modules/control/organization/repository/repository.go`, `Create` only seeds two rows into `organization_settings`:

- `branch_code_format` = `BR-{0000}`
- `department_code_format` = `DEPT-{0000}`

New organizations currently start with **no** default `leave_types`, `leave_rules`, `holidays`, `shifts`, `overtime_categories`, `approval_workflows`, or explicit attendance policy keys (`timezone`, `attendance_grace_period_minutes`, `work_days`). An admin must create every item manually after onboarding.

---

## 3. Recommended Phase 3 Design (Starter Templates + Org-Level Customization)

Keeping runtime tables strictly per `organization_id` ensures edits or deletions in one organization never impact another. To make new organization onboarding seamless while preserving full per-org customization:

### A. Template-Cloning on Organization Creation
Provide platform/system starter templates (or idempotent seed helpers invoked inside `control/organization` `Create` + an optional **"Apply Starter Defaults"** workspace action):

1. **Company Settings Defaults (`organization_settings`)**:
   - `timezone`: derived from `countries.default_timezone` matching `organizations.country`.
   - `attendance_grace_period_minutes`: default `15`.
   - `work_days`: default weekday schedule (e.g. `MONDAY,TUESDAY,WEDNESDAY,THURSDAY,FRIDAY`).
2. **Starter Shift (`shifts`)**:
   - Seed one active default shift (e.g., `Day Shift`, `09:00–18:00`, `break_minutes = 60`, `is_default = true`).
3. **Starter Leave Types + Rules (`leave_types`, `leave_rules`)**:
   - `ANNUAL` — Paid, tracks balance, default allowance (e.g., `10`–`14` days), half-day allowed.
   - `SICK` — Paid, tracks balance, default allowance (e.g., `6`–`30` days).
   - `CASUAL` — Paid, tracks balance, default allowance (e.g., `6` days).
   - `UNPAID` — Unpaid, `requires_balance = false`.
4. **Starter Overtime Categories + Rules (`overtime_categories`, `overtime_rules`)**:
   - `WEEKDAY_OT` (`1.50x`), `WEEKEND_OT` (`2.00x`), `HOLIDAY_OT` (`2.00x`).
5. **Country Public Holiday Templates (`holidays`)**:
   - Platform-maintained public holiday presets keyed by `(country_code, year)` copied into an org's `holidays` table on creation or via a **"Load Public Holidays"** import button so each org can customize observed dates without mutating shared templates.

### B. Company HR Rules Settings UI
Extend workspace organization settings (`GET/PUT /workspace/organization` and `OrganizationSettingsPage`) with an **Attendance & HR Rules** section so each Org Admin can view and customize:
- Timezone (`timezone`)
- Late grace period (`attendance_grace_period_minutes`)
- Standard working days (`work_days`)
- Leave & attendance behavior flags as needed (e.g., half-day threshold, carry-over policies, active/inactive status controls).
