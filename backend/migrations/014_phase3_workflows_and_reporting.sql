-- 014_phase3_workflows_and_reporting.sql
-- Phase 3: HR Workflows, Reporting & System Integration (ERD v3.0 & SRS v3.0 aligned)

-- 1. Platform Settings
CREATE TABLE IF NOT EXISTS platform_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    setting_key VARCHAR(100) NOT NULL,
    setting_value TEXT NOT NULL DEFAULT '',
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_platform_settings_key UNIQUE (setting_key)
);

-- 2. Approval Workflows & Steps
CREATE TABLE IF NOT EXISTS approval_workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    workflow_name VARCHAR(150) NOT NULL,
    module_type VARCHAR(50) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_approval_workflows_module CHECK (module_type IN ('OVERTIME', 'LEAVE', 'ATTENDANCE_CORRECTION'))
);
CREATE INDEX IF NOT EXISTS idx_approval_workflows_org ON approval_workflows (organization_id, module_type, is_active) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS approval_workflow_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL REFERENCES approval_workflows (id) ON DELETE CASCADE,
    step_order INT NOT NULL,
    approver_role_id UUID NOT NULL REFERENCES org_roles (id) ON DELETE RESTRICT,
    approval_type VARCHAR(30) NOT NULL DEFAULT 'ANY',
    is_required BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_workflow_step_order UNIQUE (workflow_id, step_order)
);
CREATE INDEX IF NOT EXISTS idx_workflow_steps_wf ON approval_workflow_steps (workflow_id, step_order);

-- 3. KPI Records
CREATE TABLE IF NOT EXISTS kpi_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    employee_id UUID NOT NULL REFERENCES employee_identities (id) ON DELETE CASCADE,
    kpi_name VARCHAR(150) NOT NULL,
    score NUMERIC(6, 2) NOT NULL DEFAULT 0,
    evaluation_date DATE NOT NULL,
    evaluated_by_account_id UUID REFERENCES organization_accounts (id) ON DELETE SET NULL,
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_kpi_records_emp ON kpi_records (organization_id, employee_id, evaluation_date DESC) WHERE deleted_at IS NULL;

-- 4. Report Definitions, Forms, Fields & Runs
CREATE TABLE IF NOT EXISTS report_definitions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations (id) ON DELETE CASCADE,
    report_code VARCHAR(80) NOT NULL,
    report_name VARCHAR(150) NOT NULL,
    report_type VARCHAR(50) NOT NULL,
    source_type VARCHAR(50) NOT NULL,
    is_system_default BOOLEAN NOT NULL DEFAULT FALSE,
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_report_definitions_scope_code
    ON report_definitions (COALESCE(organization_id, '00000000-0000-0000-0000-000000000000'::uuid), LOWER(report_code))
    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_report_definitions_org ON report_definitions (organization_id, status) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS report_forms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_definition_id UUID NOT NULL REFERENCES report_definitions (id) ON DELETE CASCADE,
    form_name VARCHAR(150) NOT NULL,
    version INT NOT NULL DEFAULT 1,
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_report_forms_def ON report_forms (report_definition_id, version DESC) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS report_form_fields (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    report_form_id UUID NOT NULL REFERENCES report_forms (id) ON DELETE CASCADE,
    field_name VARCHAR(100) NOT NULL,
    field_label VARCHAR(150) NOT NULL,
    data_type VARCHAR(40) NOT NULL DEFAULT 'STRING',
    display_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_report_form_fields_form ON report_form_fields (report_form_id, display_order ASC);

CREATE TABLE IF NOT EXISTS report_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES organizations (id) ON DELETE CASCADE,
    report_definition_id UUID NOT NULL REFERENCES report_definitions (id) ON DELETE CASCADE,
    requested_by_type VARCHAR(30) NOT NULL DEFAULT 'ORG',
    requested_by_id UUID NOT NULL,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    filter_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    file_reference TEXT,
    status VARCHAR(30) NOT NULL DEFAULT 'COMPLETED',
    row_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_report_runs_org ON report_runs (organization_id, generated_at DESC);
CREATE INDEX IF NOT EXISTS idx_report_runs_def ON report_runs (report_definition_id, generated_at DESC);

-- 5. Extend Leave & Overtime tables for Phase 3 Workflows, Rules, Revisions & Manual Entries
ALTER TABLE overtime_rules
    ADD COLUMN IF NOT EXISTS approval_workflow_id UUID REFERENCES approval_workflows (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS rule_name VARCHAR(150),
    ADD COLUMN IF NOT EXISTS calculation_type VARCHAR(50) NOT NULL DEFAULT 'HOURLY_MULTIPLIER',
    ADD COLUMN IF NOT EXISTS rule_config JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE leave_rules
    ADD COLUMN IF NOT EXISTS approval_workflow_id UUID REFERENCES approval_workflows (id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS rule_name VARCHAR(150),
    ADD COLUMN IF NOT EXISTS entitlement NUMERIC(6, 2),
    ADD COLUMN IF NOT EXISTS accrual_type VARCHAR(50) NOT NULL DEFAULT 'ANNUAL_UPFRONT',
    ADD COLUMN IF NOT EXISTS rule_config JSONB NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE overtime_requests
    ADD COLUMN IF NOT EXISTS revision_count INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS current_step_order INT NOT NULL DEFAULT 1;

ALTER TABLE leave_requests
    ADD COLUMN IF NOT EXISTS revision_count INT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS current_step_order INT NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS source VARCHAR(30) NOT NULL DEFAULT 'SELF_SERVICE';

ALTER TABLE overtime_approvals
    ADD COLUMN IF NOT EXISTS approval_level INT NOT NULL DEFAULT 1;

ALTER TABLE leave_approvals
    ADD COLUMN IF NOT EXISTS approval_level INT NOT NULL DEFAULT 1;

ALTER TABLE overtime_entries
    ALTER COLUMN overtime_request_id DROP NOT NULL;

ALTER TABLE overtime_entries
    ADD COLUMN IF NOT EXISTS source VARCHAR(30) NOT NULL DEFAULT 'REQUEST',
    ADD COLUMN IF NOT EXISTS remarks TEXT;

-- 6. Seed Default System Report Definitions (Platform + Organization)
INSERT INTO report_definitions (organization_id, report_code, report_name, report_type, source_type, is_system_default, status)
SELECT NULL, v.report_code, v.report_name, v.report_type, v.source_type, TRUE, 'ACTIVE'
FROM (VALUES
    ('PLATFORM_ORG_OVERVIEW', 'Organization Overview Report', 'PLATFORM', 'ORGANIZATIONS'),
    ('ORG_EMPLOYEE_REPORT', 'Employee Directory & Workforce Report', 'ORGANIZATION', 'EMPLOYEES'),
    ('ORG_ATTENDANCE_REPORT', 'Attendance Report', 'ORGANIZATION', 'ATTENDANCE'),
    ('ORG_OVERTIME_REPORT', 'Overtime Report', 'ORGANIZATION', 'OVERTIME'),
    ('ORG_LEAVE_REPORT', 'Leave Report', 'ORGANIZATION', 'LEAVE'),
    ('ORG_SHIFT_REPORT', 'Shift & Assignment Report', 'ORGANIZATION', 'SHIFTS'),
    ('ORG_HOLIDAY_REPORT', 'Holiday Schedule Report', 'ORGANIZATION', 'HOLIDAYS')
) AS v(report_code, report_name, report_type, source_type)
WHERE NOT EXISTS (
    SELECT 1 FROM report_definitions rd
    WHERE rd.organization_id IS NULL AND LOWER(rd.report_code) = LOWER(v.report_code) AND rd.deleted_at IS NULL
);

-- 7. Seed Phase 3 Permissions (Platform + Organization)
INSERT INTO permissions (code, scope, grouping, resource, action, description)
VALUES
    -- Platform Settings, Audit & Reporting
    ('platform.setting.read', 'PLATFORM', 'settings', 'platform_setting', 'read', 'View platform-level configuration settings'),
    ('platform.setting.update', 'PLATFORM', 'settings', 'platform_setting', 'update', 'Update platform-level configuration settings'),
    ('platform.audit.read', 'PLATFORM', 'audit', 'audit_log', 'read', 'View platform-wide audit history'),
    ('platform.report.read', 'PLATFORM', 'reporting', 'report', 'read', 'View platform reports and report definitions'),
    ('platform.report.manage', 'PLATFORM', 'reporting', 'report', 'manage', 'Create, update, and delete report definitions and custom forms'),
    ('platform.report.export', 'PLATFORM', 'reporting', 'report', 'export', 'Export platform reports to CSV'),

    -- Organization Workflows, KPI & Reporting
    ('org.workflow.read', 'ORG', 'workflows', 'approval_workflow', 'read', 'View configured approval workflows'),
    ('org.workflow.manage', 'ORG', 'workflows', 'approval_workflow', 'manage', 'Create, update, and delete approval workflows'),
    ('org.kpi.read', 'ORG', 'workforce', 'kpi_record', 'read', 'View employee KPI evaluation records'),
    ('org.kpi.manage', 'ORG', 'workforce', 'kpi_record', 'manage', 'Create, update, and delete employee KPI records'),
    ('org.report.read', 'ORG', 'reporting', 'report', 'read', 'View organization reports (employee, attendance, overtime, leave, shift, holiday)'),
    ('org.report.manage', 'ORG', 'reporting', 'report', 'manage', 'Configure custom organization report definitions and forms'),
    ('org.report.export', 'ORG', 'reporting', 'report', 'export', 'Export organization reports to CSV')
ON CONFLICT (code) DO NOTHING;

-- Grant Platform permissions to SUPERADMIN
INSERT INTO platform_role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM platform_roles r
CROSS JOIN permissions p
WHERE r.code = 'SUPERADMIN' AND p.scope = 'PLATFORM'
ON CONFLICT DO NOTHING;

-- Grant read/export Platform permissions to PLATFORM_SUPPORT
INSERT INTO platform_role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM platform_roles r
JOIN permissions p ON p.code IN ('platform.setting.read', 'platform.audit.read', 'platform.report.read', 'platform.report.export')
WHERE r.code = 'PLATFORM_SUPPORT'
ON CONFLICT DO NOTHING;

-- Grant all ORG permissions to ORG_ADMIN
INSERT INTO org_role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM org_roles r
CROSS JOIN permissions p
WHERE r.code = 'ORG_ADMIN' AND r.organization_id IS NULL AND p.scope = 'ORG'
ON CONFLICT DO NOTHING;

-- Grant HR_MANAGER Phase 3 permissions
INSERT INTO org_role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM org_roles r
JOIN permissions p ON p.code IN (
    'org.workflow.read', 'org.workflow.manage',
    'org.kpi.read', 'org.kpi.manage',
    'org.report.read', 'org.report.manage', 'org.report.export'
)
WHERE r.code = 'HR_MANAGER' AND r.organization_id IS NULL
ON CONFLICT DO NOTHING;

-- Grant HR_SUPPORT, BRANCH_MANAGER, DEPARTMENT_MANAGER, ORG_SUPPORT read/export report & KPI permissions
INSERT INTO org_role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM org_roles r
JOIN permissions p ON p.code IN (
    'org.workflow.read',
    'org.kpi.read',
    'org.report.read', 'org.report.export'
)
WHERE r.code IN ('HR_SUPPORT', 'BRANCH_MANAGER', 'DEPARTMENT_MANAGER', 'ORG_SUPPORT') AND r.organization_id IS NULL
ON CONFLICT DO NOTHING;
