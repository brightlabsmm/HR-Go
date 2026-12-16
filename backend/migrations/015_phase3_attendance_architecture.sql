-- Phase 3: 4-Table Attendance Architecture + approval_requests
-- 1. attendance_days (one daily summary row per employee per work_date)
-- 2. attendance_punches (raw check-in / check-out events)
-- 3. approval_requests (workflow instances for correction / leave / overtime approvals)
-- 4. attendance_corrections (employee correction requests routed via approval_requests)
-- 5. attendance_locks (organization/branch locked date ranges)

CREATE TABLE IF NOT EXISTS attendance_days (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id     UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    employee_id         UUID NOT NULL REFERENCES employee_identities (id) ON DELETE CASCADE,
    shift_id            UUID REFERENCES shifts (id) ON DELETE SET NULL,
    work_date           DATE NOT NULL,
    check_in            TIMESTAMPTZ,
    check_out           TIMESTAMPTZ,
    status              VARCHAR(30) NOT NULL DEFAULT 'PRESENT',
    scheduled_minutes   INTEGER NOT NULL DEFAULT 0,
    worked_minutes      INTEGER NOT NULL DEFAULT 0,
    late_minutes        INTEGER NOT NULL DEFAULT 0,
    early_leave_minutes INTEGER NOT NULL DEFAULT 0,
    overtime_minutes    INTEGER NOT NULL DEFAULT 0,
    source              VARCHAR(30) NOT NULL DEFAULT 'WEB',
    is_locked           BOOLEAN NOT NULL DEFAULT FALSE,
    remarks             TEXT,
    last_calculated_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_attendance_days_emp_date UNIQUE (organization_id, employee_id, work_date)
);

CREATE INDEX IF NOT EXISTS idx_attendance_days_query
    ON attendance_days (organization_id, work_date, status);

CREATE INDEX IF NOT EXISTS idx_attendance_days_emp
    ON attendance_days (employee_id, work_date DESC);

CREATE TABLE IF NOT EXISTS attendance_punches (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    employee_id       UUID NOT NULL REFERENCES employee_identities (id) ON DELETE CASCADE,
    attendance_day_id UUID REFERENCES attendance_days (id) ON DELETE SET NULL,
    punch_type        VARCHAR(20) NOT NULL CHECK (punch_type IN ('CHECK_IN', 'CHECK_OUT')),
    punch_time        TIMESTAMPTZ NOT NULL,
    work_date         DATE NOT NULL,
    source            VARCHAR(30) NOT NULL DEFAULT 'WEB',
    device_id         UUID REFERENCES mobile_devices (id) ON DELETE SET NULL,
    latitude          DOUBLE PRECISION,
    longitude         DOUBLE PRECISION,
    location_name     VARCHAR(255),
    is_offline        BOOLEAN NOT NULL DEFAULT FALSE,
    notes             TEXT,
    created_by        UUID REFERENCES organization_accounts (id) ON DELETE SET NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_attendance_punches_emp_date
    ON attendance_punches (organization_id, employee_id, work_date, punch_time);

CREATE INDEX IF NOT EXISTS idx_attendance_punches_day
    ON attendance_punches (attendance_day_id, punch_time);

CREATE TABLE IF NOT EXISTS approval_requests (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id     UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    workflow_id         UUID REFERENCES approval_workflows (id) ON DELETE SET NULL,
    module_type         VARCHAR(50) NOT NULL,
    entity_id           UUID NOT NULL,
    requester_id        UUID REFERENCES employee_identities (id) ON DELETE SET NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    current_step_order  INTEGER NOT NULL DEFAULT 1,
    total_steps         INTEGER NOT NULL DEFAULT 1,
    current_approver_id UUID REFERENCES employee_identities (id) ON DELETE SET NULL,
    decided_by          UUID REFERENCES organization_accounts (id) ON DELETE SET NULL,
    decided_at          TIMESTAMPTZ,
    decision_notes      TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_approval_requests_entity
    ON approval_requests (organization_id, module_type, entity_id);

CREATE INDEX IF NOT EXISTS idx_approval_requests_status
    ON approval_requests (organization_id, status, module_type);

CREATE TABLE IF NOT EXISTS attendance_corrections (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id        UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    attendance_day_id      UUID REFERENCES attendance_days (id) ON DELETE SET NULL,
    approval_request_id    UUID REFERENCES approval_requests (id) ON DELETE SET NULL,
    employee_id            UUID NOT NULL REFERENCES employee_identities (id) ON DELETE CASCADE,
    work_date              DATE NOT NULL,
    original_check_in      TIMESTAMPTZ,
    original_check_out     TIMESTAMPTZ,
    requested_check_in     TIMESTAMPTZ,
    requested_check_out    TIMESTAMPTZ,
    requested_status       VARCHAR(30),
    reason                 TEXT NOT NULL,
    status                 VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    reviewed_by_account_id UUID REFERENCES organization_accounts (id) ON DELETE SET NULL,
    reviewed_at            TIMESTAMPTZ,
    review_notes           TEXT,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_attendance_corrections_status
    ON attendance_corrections (organization_id, status, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_attendance_corrections_emp
    ON attendance_corrections (employee_id, work_date DESC);

CREATE TABLE IF NOT EXISTS attendance_locks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    branch_id       UUID REFERENCES branches (id) ON DELETE CASCADE,
    from_date       DATE NOT NULL,
    to_date         DATE NOT NULL,
    reason          TEXT,
    status          VARCHAR(20) NOT NULL DEFAULT 'LOCKED' CHECK (status IN ('LOCKED', 'RELEASED')),
    locked_by       UUID REFERENCES organization_accounts (id) ON DELETE SET NULL,
    locked_at       TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    released_by     UUID REFERENCES organization_accounts (id) ON DELETE SET NULL,
    released_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT chk_attendance_locks_dates CHECK (to_date >= from_date)
);

CREATE INDEX IF NOT EXISTS idx_attendance_locks_active
    ON attendance_locks (organization_id, status, from_date, to_date);

-- Permission for managing attendance period locks
INSERT INTO permissions (code, scope, grouping, resource, action, description)
VALUES ('org.attendance.lock', 'ORG', 'attendance', 'attendance_lock', 'manage', 'Lock and unlock attendance date ranges')
ON CONFLICT (code) DO NOTHING;

INSERT INTO org_role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM org_roles r
JOIN permissions p ON p.code = 'org.attendance.lock'
WHERE r.code IN ('ORG_ADMIN', 'HR_MANAGER') AND r.organization_id IS NULL
ON CONFLICT DO NOTHING;

-- Backfill existing attendance_records -> attendance_days + attendance_punches
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'attendance_records') THEN
        INSERT INTO attendance_days (
            id, organization_id, employee_id, shift_id, work_date,
            check_in, check_out, status, scheduled_minutes, worked_minutes,
            late_minutes, early_leave_minutes, overtime_minutes, source,
            is_locked, remarks, last_calculated_at, created_at, updated_at
        )
        SELECT
            ar.id,
            ar.organization_id,
            ar.employee_id,
            ar.shift_id,
            ar.attendance_date,
            ar.check_in,
            ar.check_out,
            UPPER(COALESCE(NULLIF(ar.attendance_status, ''), 'PRESENT')),
            CASE
                WHEN s.id IS NOT NULL AND s.start_time ~ '^\d{2}:\d{2}' AND s.end_time ~ '^\d{2}:\d{2}' THEN
                    GREATEST(
                        0,
                        (CASE
                            WHEN s.end_time::time >= s.start_time::time THEN EXTRACT(EPOCH FROM (s.end_time::time - s.start_time::time)) / 60
                            ELSE (EXTRACT(EPOCH FROM (s.end_time::time - s.start_time::time)) / 60) + 1440
                        END)::INT - COALESCE(s.break_minutes, 0)
                    )
                ELSE 0
            END,
            GREATEST(0, COALESCE(ar.worked_minutes, 0)),
            GREATEST(0, COALESCE(ar.late_minutes, 0)),
            GREATEST(0, COALESCE(ar.early_leave_minutes, 0)),
            0,
            UPPER(COALESCE(NULLIF(ar.source, ''), 'WEB')),
            FALSE,
            ar.remarks,
            COALESCE(ar.updated_at, ar.created_at, CURRENT_TIMESTAMP),
            ar.created_at,
            ar.updated_at
        FROM attendance_records ar
        LEFT JOIN shifts s ON s.id = ar.shift_id
        ON CONFLICT (organization_id, employee_id, work_date) DO NOTHING;

        INSERT INTO attendance_punches (
            organization_id, employee_id, attendance_day_id, punch_type,
            punch_time, work_date, source, notes, created_at
        )
        SELECT
            ar.organization_id,
            ar.employee_id,
            ad.id,
            'CHECK_IN',
            ar.check_in,
            ar.attendance_date,
            UPPER(COALESCE(NULLIF(ar.source, ''), 'WEB')),
            ar.remarks,
            COALESCE(ar.created_at, ar.check_in)
        FROM attendance_records ar
        JOIN attendance_days ad
          ON ad.organization_id = ar.organization_id
         AND ad.employee_id = ar.employee_id
         AND ad.work_date = ar.attendance_date
        WHERE ar.check_in IS NOT NULL
          AND NOT EXISTS (
              SELECT 1 FROM attendance_punches ap
              WHERE ap.attendance_day_id = ad.id
                AND ap.punch_type = 'CHECK_IN'
                AND ap.punch_time = ar.check_in
          );

        INSERT INTO attendance_punches (
            organization_id, employee_id, attendance_day_id, punch_type,
            punch_time, work_date, source, notes, created_at
        )
        SELECT
            ar.organization_id,
            ar.employee_id,
            ad.id,
            'CHECK_OUT',
            ar.check_out,
            ar.attendance_date,
            UPPER(COALESCE(NULLIF(ar.source, ''), 'WEB')),
            ar.remarks,
            COALESCE(ar.updated_at, ar.check_out)
        FROM attendance_records ar
        JOIN attendance_days ad
          ON ad.organization_id = ar.organization_id
         AND ad.employee_id = ar.employee_id
         AND ad.work_date = ar.attendance_date
        WHERE ar.check_out IS NOT NULL
          AND NOT EXISTS (
              SELECT 1 FROM attendance_punches ap
              WHERE ap.attendance_day_id = ad.id
                AND ap.punch_type = 'CHECK_OUT'
                AND ap.punch_time = ar.check_out
          );
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'attendance_correction_requests') THEN
        INSERT INTO attendance_corrections (
            id, organization_id, attendance_day_id, employee_id, work_date,
            original_check_in, original_check_out,
            requested_check_in, requested_check_out,
            reason, status, reviewed_by_account_id, reviewed_at, review_notes,
            created_at, updated_at
        )
        SELECT
            cr.id,
            cr.organization_id,
            COALESCE(cr.attendance_id, ad.id),
            cr.employee_id,
            cr.attendance_date,
            ad.check_in,
            ad.check_out,
            cr.requested_check_in,
            cr.requested_check_out,
            cr.reason,
            UPPER(COALESCE(NULLIF(cr.request_status, ''), 'PENDING')),
            cr.reviewed_by_account_id,
            cr.reviewed_at,
            cr.rejection_reason,
            cr.created_at,
            cr.updated_at
        FROM attendance_correction_requests cr
        LEFT JOIN attendance_days ad
          ON ad.organization_id = cr.organization_id
         AND ad.employee_id = cr.employee_id
         AND ad.work_date = cr.attendance_date
        ON CONFLICT (id) DO NOTHING;

        INSERT INTO approval_requests (
            organization_id, module_type, entity_id, requester_id,
            status, current_step_order, total_steps,
            decided_by, decided_at, decision_notes, created_at, updated_at
        )
        SELECT
            ac.organization_id,
            'ATTENDANCE_CORRECTION',
            ac.id,
            ac.employee_id,
            ac.status,
            1,
            1,
            ac.reviewed_by_account_id,
            ac.reviewed_at,
            ac.review_notes,
            ac.created_at,
            ac.updated_at
        FROM attendance_corrections ac
        WHERE ac.approval_request_id IS NULL
          AND NOT EXISTS (
              SELECT 1 FROM approval_requests req
              WHERE req.module_type = 'ATTENDANCE_CORRECTION'
                AND req.entity_id = ac.id
          );

        UPDATE attendance_corrections ac
        SET approval_request_id = req.id
        FROM approval_requests req
        WHERE req.module_type = 'ATTENDANCE_CORRECTION'
          AND req.entity_id = ac.id
          AND ac.approval_request_id IS NULL;
    END IF;
END $$;

DROP TABLE IF EXISTS attendance_correction_requests;
DROP TABLE IF EXISTS attendance_records;
