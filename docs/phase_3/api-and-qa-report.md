# Phase 3 Reporting Completion, Localization & Live QA Report

## 1. Scope Closed in This Iteration

1. **Platform & Organization Reporting Completion (`PLT-FR-030`–`044`, `ORG-FR-100`–`117`):**
   - Added SQL migration `016_phase3_reporting_completion.sql` seeding `PLATFORM_EMPLOYEE_REPORT`, `ORG_BRANCH_REPORT`, `ORG_DEPARTMENT_REPORT`, `ORG_EXIT_REPORT`, and `ORG_KPI_REPORT`.
   - Added shared dynamic column/form projection utility (`backend/internal/shared/reportutil/projection.go`) supporting `formId` projection across JSON, CSV, and Excel (`.xlsx`) exports on both Platform (`control/report`) and Organization (`workspace/report`) report modules.
   - Added cross-tenant Platform Employee report endpoint (`GET /api/v1/control/reports/employees`) with `organizationId`, `status`, `from`, `to`, `q`, and `formId` filters, plus run dispatch for `EMPLOYEES` definitions.
   - Added dedicated Organization report endpoints (`GET /api/v1/workspace/reports/{branches,departments,exits,kpis}`) alongside `employees`, `attendance`, `overtime`, `leave`, `shifts`, and `holidays`.
   - Note: Payroll and salary report forms mentioned in `PLT-FR-044` remain outside active Phase 3 scope per SRS Sections `2.4` and `9.1` (`Separate scope`).

2. **Localization (`NFR-009` Web `en`/`my`/`th`/`zh` & Mobile `en`/`my`):**
   - Localized Web Phase 3 pages (`kpis`, `platform_settings`, `reports`, `overtime`) with matching `en`, `my`, `th`, and `zh` dictionaries registered in `frontend/src/app/i18n.ts` and light-mix Burmese copy in `my/*.json`.
   - Extended `mobile/src/context/LocaleContext.tsx` and wired `useLocale()` across all remaining mobile screens (`sign-in`, `calendar`, `attendance`, `attendance-detail`, `correction-request`, `my-requests`, `leave`, `new-leave`, `overtime`, `new-overtime`, `offline-sync`, `change-password`).

3. **OpenAPI Documentation Sync:**
   - Updated `docs/api/openapi.yaml` and `backend/internal/apidocs/openapi.yaml` (verified identical SHA-256) with attendance punch/lock/recalculation routes, leave starter seeding & rules/balances/adjustments routes, overtime CRUD/manual entries routes, mobile leave/overtime detail routes, `formId` query parameters, and new platform/organization report endpoints.

---

## 2. Live PostgreSQL Migration & E2E HTTP Verification

Executed against local PostgreSQL with `001`–`016` migrations applied cleanly (`go run ./cmd/migrate`, `go run ./cmd/seed`) and a compiled backend binary listening on `http://127.0.0.1:18080`:

| Check / Endpoint | Status | Observed Output Summary |
|---|---|---|
| `GET /health`, `GET /ready` | `200` | Server healthy and DB-ready |
| `POST /api/v1/control/auth/login` | `200` | Platform superadmin Bearer token issued |
| `GET /api/v1/control/settings` | `200` | Settings list returned (`count=1`) |
| `GET /api/v1/control/reports/definitions` | `200` | Confirmed `PLATFORM_EMPLOYEE_REPORT` seeded (`hasPlatformEmployeeDef=True`) |
| `GET /api/v1/control/reports/organizations/overview` | `200` | Returned `rows=4` |
| `GET /api/v1/control/reports/employees` (`json`, `xlsx`, `csv`) | `200` | JSON `rows=24, cols=10`; XLSX `4266` bytes (`zipSig=PK`); CSV `3809` bytes |
| `GET /api/v1/control/reports/employees?formId=...` | `200` | Projected columns `employeeCode,organizationCode`, then cleaned up test form/definition |
| `POST /api/v1/workspace/auth/login` | `200` | Workspace `ORG-001` / `EMP-001` Bearer token issued |
| `GET /api/v1/workspace/attendance/{punches,locks}` | `200` | 4-table queries responded cleanly |
| `POST /api/v1/workspace/attendance/locks` & `/{id}/release` | `200` | Safe `2020-01-01`..`2020-01-02` lock created and released |
| `POST /api/v1/workspace/attendance/recalculate` | `200` | Unlocked range recalculation succeeded |
| `GET /api/v1/workspace/attendance/export?format={xlsx,csv}` | `200` | XLSX `8611` bytes; CSV `15714` bytes |
| `POST /api/v1/workspace/leave/types/seed-defaults` | `200` | Idempotent starter seeding (`created=1`) |
| `GET /api/v1/workspace/approval-workflows`, `/workspace/kpis` | `200` | Responded cleanly |
| `GET /api/v1/workspace/reports/{employees,branches,departments,attendance,overtime,leave,shifts,holidays,exits,kpis}` | `200` | All 10 organization report endpoints returned structured JSON (`branches?format=xlsx` = `2572` bytes) |
| `GET /api/v1/workspace/reports/departments?formId=...` | `200` | Projected columns `departmentCode,departmentName`, then cleaned up test form/definition |
| `POST /api/v1/workspace/mobile/auth/login` | `200` | Mobile employee session token issued |
| `GET /api/v1/workspace/mobile/{dashboard,exits,reports/summary?year=2026}` | `200` | Overtime summary fields confirmed (`approvedCount,approvedMinutes,pendingCount,rejectedCount,totalRequests`) |

---

## 3. Automated Checks Summary

- **Backend (`backend/`):** `go vet ./...` passed; `go test ./test/unit/...` passed (`47` test packages, `0` failures); `go build -o NUL ./cmd/server` passed.
- **Frontend (`frontend/`):** `yarn typecheck` passed; `yarn lint` passed; `yarn test --run` passed (`27` test files, `103` tests, `0` failures); `yarn build:org` and `yarn build:platform` passed.
- **Mobile (`mobile/`):** `npx tsc --noEmit` (after clearing stale `.expo/types/router.d.ts`) passed with `0` errors.

## 4. Report Form Ownership and Mobile Summary Verification (2026-12-24)

Run against a local PostgreSQL 17 database and a local API server.

| Endpoint (under `/api/v1/workspace`) | Case | Result |
|---|---|---|
| `POST /reports/definitions/{id}/forms` | Shared system definition / own definition | `409` / `201` |
| `GET /reports/employees?formId=` | Own form / form of another organization | Custom columns / default columns |
| `DELETE /reports/forms/{formId}` | Form of another organization | `404` |
| `GET /mobile/reports/summary` | Fields read by the mobile My Reports screen | All present in the response |

## Changed Logs

| Date | Time | Author | Change |
|---|---|---|---|
| 2026-12-24 | 10:45 | thanthtooaung-coding | Recorded live results for report form ownership and the mobile report summary fields. |
| 2026-12-16 | 21:35 | Win Naing Soe | Documented Phase 3 reporting completion, NFR-009 localization, OpenAPI sync, live PostgreSQL E2E smoke results, and build/test verification. |
