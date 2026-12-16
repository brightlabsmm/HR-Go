-- 016_phase3_reporting_completion.sql
-- Seed additional Phase 3 system report definitions for Platform Employee view
-- and Organization Branch, Department, Exit, and KPI reporting.

INSERT INTO report_definitions (organization_id, report_code, report_name, report_type, source_type, is_system_default, status)
SELECT NULL, v.report_code, v.report_name, v.report_type, v.source_type, TRUE, 'ACTIVE'
FROM (VALUES
    ('PLATFORM_EMPLOYEE_REPORT', 'Platform Employee Directory Report', 'PLATFORM', 'EMPLOYEES'),
    ('ORG_BRANCH_REPORT', 'Branch Workforce Report', 'ORGANIZATION', 'BRANCHES'),
    ('ORG_DEPARTMENT_REPORT', 'Department Workforce Report', 'ORGANIZATION', 'DEPARTMENTS'),
    ('ORG_EXIT_REPORT', 'Employee Exit & Attrition Report', 'ORGANIZATION', 'EXITS'),
    ('ORG_KPI_REPORT', 'Employee KPI Performance Report', 'ORGANIZATION', 'KPIS')
) AS v(report_code, report_name, report_type, source_type)
WHERE NOT EXISTS (
    SELECT 1 FROM report_definitions rd
    WHERE rd.organization_id IS NULL
      AND LOWER(rd.report_code) = LOWER(v.report_code)
      AND rd.deleted_at IS NULL
);
