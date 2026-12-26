# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

HRGo is a multi-tenant HR/payroll platform for Myanmar organizations. Monorepo: `backend/` (Go, Gin, GORM, PostgreSQL), `frontend/` (React 19, Vite, TypeScript, Tailwind 4, shadcn) and `mobile/` (Expo 58, expo-router, the employee self-service app). The root README's module lists and "Current Status" section are stale (they say mobile, module tests and frontend CI do not exist); trust the code.

The default branch is `dev`. Pushes to `dev`, `staging` and `prod` that touch `backend/` or the workflows deploy the backend. Task-specific checklists are in `.claude/skills/` (`add-backend-module`, `add-frontend-feature`, `add-migration`, `add-translation`, `api-contract-sync`, `pre-pr-check`).

## Commands

Backend (run from `backend/`):

```bash
go build ./...
go vet ./...
gofmt -l .                                   # CI fails if this prints anything
go test -race ./test/unit/...                # what CI runs
go test ./test/unit/config -run TestName     # single package / single test
go test ./internal/shared/...                # a few older colocated tests that CI does not run
go run ./cmd/server                          # needs DATABASE_URL (see .env.example); without it, starts with NO /api/v1 routes
go run ./cmd/migrate                         # applies new migrations/*.sql in filename order; never edit an applied file, add the next NNN_
go run ./cmd/seed                            # seeds ORG-001 demo data; also resets the admin@example.com password
```

Frontend (run from `frontend/`, Yarn):

```bash
yarn dev              # organization portal (alias dev:org); yarn dev:platform for the platform portal
yarn build:org        # or build:platform; runs tsc -b first
yarn lint
yarn typecheck
yarn test             # vitest run
yarn vitest run src/util/phone.test.ts   # single test file
```

Frontend CI runs lint, typecheck, test and both portal builds. Vitest runs in a `node` environment and only picks up `src/**/*.test.ts`, so there are no component tests.

Local ports do not line up by default. The committed `.env.organization` / `.env.platform` set ports 5144 / 5145, which override `.env`; use `.env.organization.local` / `.env.platform.local` to change them. The backend's `CORS_ALLOWED_ORIGINS` example only allows `http://localhost:5173`. `frontend/.env.example` points the API at port 8091, while the backend defaults to 8080.

Mobile (run from `mobile/`, Yarn; no lint, test or CI is set up):

```bash
yarn start            # expo start; also yarn ios, yarn android, yarn web
yarn tsc --noEmit     # typecheck
```

## Backend architecture

Layered monolith. Dependencies are wired by hand in `internal/bootstrap/app.go` (`NewEngine`), with no DI framework. Flow: `routes -> handler -> service -> repository -> GORM`.

- Modules live in `internal/modules/{control,workspace}/<name>/` with fixed sub-packages: `handler, mapper, models, repository, request, response, routes, service`. Keep the names exactly (`models`, not `model`; no combined `dto/`).
- Two tenancy realms:
  - `control/` is the platform-admin side, routed under `/api/v1/control` and guarded by `RequirePlatform()`.
  - `workspace/` is per-organization, routed under `/api/v1/workspace` and guarded by `RequireWorkspace()`. The employee app uses `/workspace/mobile/*`, which is split between the `mobile` module (login, profile, attendance, offline punch sync) and `mobilehub` (dashboard, unified requests, exits), and requires `org.mobile.access`.
- Auth is HS256 JWT (`internal/shared/security`). Claims carry `ctx` (PLATFORM or WORKSPACE), `org_id`, and a `perms` list, all fixed at login (24h, or 30 days for mobile logins), so permission changes only apply at the next login. Workspace requests also hit the database each time: the organization must be `ACTIVE` and the token's `sid` must be a live `workspace_sessions` row. Any code that issues a workspace token must also create that row. Routes add `RequirePermission("org.branch.read")` etc. `platform.all` and `org.all` act as wildcards.
- Tenant isolation is by convention. Workspace services take `orgID` from the token claims and every repository query must filter on `organization_id`. A new workspace repository method without that filter is a cross-tenant leak.
- Services return `*apperrors.Error` (`internal/shared/errors`), and handlers render it via `internal/shared/responses`. Services and repositories must not import Gin.
- Every successful workspace mutation is written to `audit_logs` by `audit.WorkspaceMutationMiddleware`. A handler that records its own richer entry through `audit.Recorder` must call `audit.MarkRecorded(c)`, or the change is logged twice.
- Leave and overtime approvals go through the organization's configurable approval workflows. `internal/shared/workflowcheck` checks that the actor holds the current step's role; with no active step it falls back to the route's permission check.
- `bootstrap.StartSchedulers` runs a background loop in the server process that applies scheduled organization suspensions (`ORG_SUSPEND_CHECK_INTERVAL`, default 30s).
- Paginated lists accept `pageSize` 1–100, reset anything outside that to the default (usually 20), and whitelist sort columns.
- Branch and department codes are generated server-side: the repository `Create` runs in a transaction, reads `branch_code_format` / `department_code_format` from `organization_settings` (defaults `BR-{0000}`, `DEPT-{0000}`, from `internal/shared/codeformat`), and takes the next free sequence number. The create requests carry no code. Positions still take `positionCode` from the client. Organization creation seeds the default settings.
- Migrations are `backend/migrations/NNN_*.sql`, applied in order by `cmd/migrate`. `organization_settings` is defined in both `001` (fresh installs) and `002` (existing databases), so both must stay idempotent and agree.
- The API contract is `docs/api/openapi.yaml`, and `backend/internal/apidocs/openapi.yaml` is an identical copy served by the app. Update both together.
- Tests live under `test/unit/`, mirroring the `internal/` path (`internal/modules/workspace/leave/service` -> `test/unit/modules/workspace/leave/service`), as external `_test` packages that need no database. Do not add new `*_test.go` files under `internal/` or `cmd/`.

Config (`internal/config`) falls back to a dev JWT secret and default superadmin credentials when env vars are unset. The superadmin is also upserted on every server boot.

## Frontend architecture

- One codebase builds two portals, chosen by `VITE_PORTAL` (`.env.organization` / `.env.platform`) through Vite `--mode`. Portal-specific nav and routes live in `src/portals/{platform,organization}`, and `src/routes/router.tsx` plus `src/app/portal.ts` select between them.
- Data flow: `app/api` (axios instance) -> `shared/services/*.service.ts` (raw calls) -> `shared/queries/*.query.ts` (TanStack Query hooks) -> pages. Components call queries, never services directly.
- `features/<name>/{components,hooks,pages}` holds feature code. Anything used by 2+ features moves to `components/common` or `shared/`. `components/ui` is shadcn primitives (add with `yarn shadcn add <component>`).
- Global state is Zustand (`shared/stores`). The auth store persists to browser storage under a per-portal key. A 401 on any request other than login clears it.
- `src/app/query-client.ts` shows toasts for every query error, mutation error and mutation success message. Opt out with `meta: { skipErrorToast, skipSuccessToast }` instead of adding another toast in the component.
- Page components are lazy-loaded through `src/constants/lazyload.tsx`. Nav items list `permissions` that must all be held; gate actions with `usePermissions().can(code)`, using the same codes as the backend.
- Colors come only from the semantic theme tokens (`bg-primary`, `text-muted-foreground`…), never raw hex or palette classes. Forms use react-hook-form with zod.
- File names are kebab-case with PascalCase component exports. Do not add normalizer or mapper layers for API responses unless the shape really needs it.

## Mobile architecture

Screens are expo-router files in `mobile/src/app`. `AuthContext` holds the session and `services/api/client.ts` is a small `fetch` wrapper (no axios or TanStack Query). The API URL is `EXPO_PUBLIC_API_URL`, or else port 8080 on the Expo host. Punches made offline are queued in AsyncStorage by `services/offline/offlineQueue.ts` and sent to `/workspace/mobile/attendance/sync`. UI strings are `en` and `my` only and live in `context/LocaleContext.tsx`, separate from the web locale files.

## Conventions from `.claude/rules/`

`.cursor/rules/*.mdc` and `docs/rules/*.mdc` hold copies of most of these rules.


- Backend: do not invent business rules, DB fields or API contracts. Keep handlers thin, never bind request DTOs straight into persistence models, and never expose password hashes or tokens in responses.
- i18n: locales are `en`, `my`, `th` and `zh` under `frontend/src/locales/<lang>/`, and a new key goes in all four, even though the language switcher only offers `en` and `my`. A new namespace must also be registered in `src/app/i18n.ts`. In `my`, write mostly Burmese. Keep only these loanwords in English: platform, account, admin, email, password, user, role, permission, profile, portal, tenant. Buttons and nav labels (Save, Cancel, Settings, Sign in…) must be translated. `en` stays fully English.
- API testing: when you add or fix an endpoint, run it (success and error paths) and record the result in that phase's `docs/phase_<n>/api-test.md`.
- Docs: when editing a file matched by `.claude/rules/documentation.md` (README.md, `docs/**/*.md`, the backend and frontend READMEs, the backend rule files), add a row at the top of its `## Changed Logs` table at the end of the file. Use the date, time, `git config user.name` as author, and a one-sentence change. Never edit `docs/phase_0/**`.

## Application patch versions

`application_patch_versions` stores each application patch version. `patch_version` is exactly `00.00.00` (two digits, a dot, two digits, a dot, two digits). `patch_date_time` is the PatchDateTime. `is_current` is the current-version flag, and only one row may be current.

Every `git push` reads the current row, bumps `patch_version`, and inserts one new row. Increment the last segment by 1. When a segment would pass `99`, set it to `00` and add 1 to the segment on its left (`01.00.99` becomes `01.01.00`, `01.99.99` becomes `02.00.00`). Do not bump past `99.99.99`. The new row's `patch_date_time` is the current time, its `is_current` is true, and the previous current row is set to false in the same database transaction.

The hook script is `.githooks/pre-push`. It runs `go run ./cmd/bumpversion` in `backend/`. The program is named bumpversion because Windows treats an executable whose name contains patch as an installer and will not start it from the hook. That command reads `DATABASE_URL` from the environment or from `backend/.env` and inserts the row. It does not print the database URL. Git itself has no database client, so the hook's command is the write path. Copy `.githooks/pre-push` to `.git/hooks/pre-push` and mark it executable, or set `git config core.hooksPath .githooks`. If that database cannot be reached or rejects authentication, the hook exits non-zero and inserts nothing. It does not fall back to another database. Do not pass `--no-verify`: that skips the insert. Git has no client hook after a successful push, and this repository's GitHub Actions do not connect to the application database. Apply migrations before the first bump so the seeded current row `01.00.01` exists.
