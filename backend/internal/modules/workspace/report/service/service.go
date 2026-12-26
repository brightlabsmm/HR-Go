package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/report/models"
	"hrgo/backend/internal/modules/workspace/report/repository"
	"hrgo/backend/internal/modules/workspace/report/request"
	"hrgo/backend/internal/modules/workspace/report/response"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/internal/shared/reportutil"
)

type Service interface {
	ListDefinitions(ctx context.Context, orgID string, q request.ListReportDefinitionsQuery) ([]response.ReportDefinitionResponse, int64, *apperrors.Error)
	GetDefinitionByID(ctx context.Context, orgID, id string) (*response.ReportDefinitionResponse, *apperrors.Error)
	CreateDefinition(ctx context.Context, orgID string, req request.CreateReportDefinitionRequest) (*response.ReportDefinitionResponse, *apperrors.Error)
	UpdateDefinition(ctx context.Context, orgID, id string, req request.UpdateReportDefinitionRequest) (*response.ReportDefinitionResponse, *apperrors.Error)
	DeleteDefinition(ctx context.Context, orgID, id string) *apperrors.Error

	CreateForm(ctx context.Context, orgID, defID string, req request.CreateReportFormRequest) (*response.ReportFormResponse, *apperrors.Error)
	UpdateForm(ctx context.Context, orgID, formID string, req request.UpdateReportFormRequest) (*response.ReportFormResponse, *apperrors.Error)
	DeleteForm(ctx context.Context, orgID, formID string) *apperrors.Error

	GenerateBySource(ctx context.Context, orgID, actorID, sourceType string, f request.ReportFilterQuery, recordRun bool) (*response.GeneratedReportResponse, *apperrors.Error)
	ExecuteRun(ctx context.Context, orgID, actorID string, req request.ExecuteReportRunRequest) (*response.GeneratedReportResponse, *apperrors.Error)
	ListRuns(ctx context.Context, orgID string, q request.ListReportRunsQuery) ([]response.ReportRunResponse, int64, *apperrors.Error)
	ExportRun(ctx context.Context, orgID, runID string) (string, []string, [][]string, *apperrors.Error)

	MobileSummary(ctx context.Context, orgID, employeeID string, q request.MobileSummaryQuery) (*response.MobileReportSummaryResponse, *apperrors.Error)
	ToCSVData(rep *response.GeneratedReportResponse) ([]string, [][]string)
}

type svc struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &svc{repo: repo}
}

var allowedOrgSources = map[string]string{
	"EMPLOYEES":   "ORG_EMPLOYEE_REPORT",
	"ATTENDANCE":  "ORG_ATTENDANCE_REPORT",
	"OVERTIME":    "ORG_OVERTIME_REPORT",
	"LEAVE":       "ORG_LEAVE_REPORT",
	"SHIFTS":      "ORG_SHIFT_REPORT",
	"HOLIDAYS":    "ORG_HOLIDAY_REPORT",
	"BRANCHES":    "ORG_BRANCH_REPORT",
	"DEPARTMENTS": "ORG_DEPARTMENT_REPORT",
	"EXITS":       "ORG_EXIT_REPORT",
	"KPIS":        "ORG_KPI_REPORT",
}

func (s *svc) ListDefinitions(ctx context.Context, orgID string, q request.ListReportDefinitionsQuery) ([]response.ReportDefinitionResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListDefinitions(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.ReportDefinitionResponse, 0, len(rows))
	for _, d := range rows {
		out = append(out, toDefResp(d, nil))
	}
	return out, total, nil
}

func (s *svc) GetDefinitionByID(ctx context.Context, orgID, id string) (*response.ReportDefinitionResponse, *apperrors.Error) {
	def, err := s.repo.FindDefinitionByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Report definition not found.")
		}
		return nil, apperrors.Internal()
	}
	forms, err := s.loadForms(ctx, def.ID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	res := toDefResp(*def, forms)
	return &res, nil
}

func (s *svc) CreateDefinition(ctx context.Context, orgID string, req request.CreateReportDefinitionRequest) (*response.ReportDefinitionResponse, *apperrors.Error) {
	src := strings.ToUpper(strings.TrimSpace(req.SourceType))
	if _, ok := allowedOrgSources[src]; !ok {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "sourceType", Message: "sourceType must be EMPLOYEES, ATTENDANCE, OVERTIME, LEAVE, SHIFTS, HOLIDAYS, BRANCHES, DEPARTMENTS, EXITS, or KPIS."}})
	}
	now := time.Now().UTC()
	oid := orgID
	def := &models.ReportDefinition{
		OrganizationID:  &oid,
		ReportCode:      strings.ToUpper(strings.TrimSpace(req.ReportCode)),
		ReportName:      strings.TrimSpace(req.ReportName),
		ReportType:      "ORGANIZATION",
		SourceType:      src,
		IsSystemDefault: false,
		Status:          "ACTIVE",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateDefinition(ctx, def); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, apperrors.Conflict("A report definition with this code already exists.")
		}
		return nil, apperrors.Internal()
	}
	res := toDefResp(*def, []response.ReportFormResponse{})
	return &res, nil
}

func (s *svc) UpdateDefinition(ctx context.Context, orgID, id string, req request.UpdateReportDefinitionRequest) (*response.ReportDefinitionResponse, *apperrors.Error) {
	def, err := s.repo.FindDefinitionByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Report definition not found.")
		}
		return nil, apperrors.Internal()
	}
	if def.IsSystemDefault {
		return nil, apperrors.Conflict("System default report definitions cannot be modified.")
	}
	if req.ReportName != nil && strings.TrimSpace(*req.ReportName) != "" {
		def.ReportName = strings.TrimSpace(*req.ReportName)
	}
	if req.SourceType != nil && strings.TrimSpace(*req.SourceType) != "" {
		src := strings.ToUpper(strings.TrimSpace(*req.SourceType))
		if _, ok := allowedOrgSources[src]; !ok {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "sourceType", Message: "Invalid sourceType."}})
		}
		def.SourceType = src
	}
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		def.Status = strings.ToUpper(strings.TrimSpace(*req.Status))
	}
	def.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateDefinition(ctx, def); err != nil {
		return nil, apperrors.Internal()
	}
	forms, _ := s.loadForms(ctx, def.ID)
	res := toDefResp(*def, forms)
	return &res, nil
}

func (s *svc) DeleteDefinition(ctx context.Context, orgID, id string) *apperrors.Error {
	if err := s.repo.SoftDeleteDefinition(ctx, orgID, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("Custom report definition not found.")
		}
		return apperrors.Internal()
	}
	return nil
}

func (s *svc) CreateForm(ctx context.Context, orgID, defID string, req request.CreateReportFormRequest) (*response.ReportFormResponse, *apperrors.Error) {
	def, err := s.repo.FindDefinitionByID(ctx, orgID, defID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Report definition not found.")
		}
		return nil, apperrors.Internal()
	}
	if def.IsSystemDefault {
		return nil, apperrors.Conflict("Forms of system default report definitions cannot be modified.")
	}
	now := time.Now().UTC()
	form := &models.ReportForm{
		ReportDefinitionID: def.ID,
		FormName:           strings.TrimSpace(req.FormName),
		Status:             "ACTIVE",
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	fields := buildFieldModels(req.Fields, now)
	if err := s.repo.CreateFormWithFields(ctx, form, fields); err != nil {
		return nil, apperrors.Internal()
	}
	res := toFormResp(*form, fields)
	return &res, nil
}

func (s *svc) UpdateForm(ctx context.Context, orgID, formID string, req request.UpdateReportFormRequest) (*response.ReportFormResponse, *apperrors.Error) {
	form, def, err := s.repo.FindFormByID(ctx, orgID, formID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Report form not found.")
		}
		return nil, apperrors.Internal()
	}
	if def.IsSystemDefault {
		return nil, apperrors.Conflict("Forms of system default report definitions cannot be modified.")
	}
	now := time.Now().UTC()
	if req.FormName != nil && strings.TrimSpace(*req.FormName) != "" {
		form.FormName = strings.TrimSpace(*req.FormName)
	}
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		form.Status = strings.ToUpper(strings.TrimSpace(*req.Status))
	}
	form.UpdatedAt = now

	replaceFields := req.Fields != nil
	var fields []models.ReportFormField
	if replaceFields {
		fields = buildFieldModels(req.Fields, now)
	}
	if err := s.repo.UpdateFormWithFields(ctx, form, fields, replaceFields); err != nil {
		return nil, apperrors.Internal()
	}
	if !replaceFields {
		fields, _ = s.repo.ListFieldsByForm(ctx, form.ID)
	}
	res := toFormResp(*form, fields)
	return &res, nil
}

func (s *svc) DeleteForm(ctx context.Context, orgID, formID string) *apperrors.Error {
	_, def, err := s.repo.FindFormByID(ctx, orgID, formID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("Report form not found.")
		}
		return apperrors.Internal()
	}
	if def.IsSystemDefault {
		return apperrors.Conflict("Forms of system default report definitions cannot be modified.")
	}
	if err := s.repo.SoftDeleteForm(ctx, formID); err != nil {
		return apperrors.Internal()
	}
	return nil
}

func (s *svc) GenerateBySource(ctx context.Context, orgID, actorID, sourceType string, f request.ReportFilterQuery, recordRun bool) (*response.GeneratedReportResponse, *apperrors.Error) {
	src := strings.ToUpper(strings.TrimSpace(sourceType))
	defaultCode, ok := allowedOrgSources[src]
	if !ok {
		return nil, apperrors.BadRequest("Unsupported report source type.")
	}
	var def *models.ReportDefinition
	if d, err := s.repo.FindDefinitionByCode(ctx, orgID, defaultCode); err == nil {
		def = d
	}
	return s.generateReport(ctx, orgID, actorID, src, def, f, recordRun)
}

func (s *svc) ExecuteRun(ctx context.Context, orgID, actorID string, req request.ExecuteReportRunRequest) (*response.GeneratedReportResponse, *apperrors.Error) {
	var def *models.ReportDefinition
	var err error
	if strings.TrimSpace(req.ReportDefinitionID) != "" {
		def, err = s.repo.FindDefinitionByID(ctx, orgID, strings.TrimSpace(req.ReportDefinitionID))
	} else if strings.TrimSpace(req.ReportCode) != "" {
		def, err = s.repo.FindDefinitionByCode(ctx, orgID, strings.TrimSpace(req.ReportCode))
	} else {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "reportDefinitionId", Message: "reportDefinitionId or reportCode is required."}})
	}
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Report definition not found.")
		}
		return nil, apperrors.Internal()
	}
	return s.generateReport(ctx, orgID, actorID, def.SourceType, def, req.Filters, true)
}

func (s *svc) ListRuns(ctx context.Context, orgID string, q request.ListReportRunsQuery) ([]response.ReportRunResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListRuns(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.ReportRunResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, response.ReportRunResponse{
			ID:                 r.ID,
			OrganizationID:     r.OrganizationID,
			ReportDefinitionID: r.ReportDefinitionID,
			ReportCode:         r.ReportCode,
			ReportName:         r.ReportName,
			SourceType:         r.SourceType,
			RequestedByType:    r.RequestedByType,
			RequestedByID:      r.RequestedByID,
			GeneratedAt:        r.GeneratedAt,
			FilterJSON:         r.FilterJSON,
			FileReference:      r.FileReference,
			Status:             r.Status,
			RowCount:           r.RowCount,
			CreatedAt:          r.CreatedAt,
		})
	}
	return out, total, nil
}

func (s *svc) ExportRun(ctx context.Context, orgID, runID string) (string, []string, [][]string, *apperrors.Error) {
	run, err := s.repo.FindRunByID(ctx, orgID, runID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil, nil, apperrors.NotFound("Report run not found.")
		}
		return "", nil, nil, apperrors.Internal()
	}
	var f request.ReportFilterQuery
	if len(run.FilterJSON) > 0 {
		_ = json.Unmarshal(run.FilterJSON, &f)
	}
	def, _ := s.repo.FindDefinitionByID(ctx, orgID, run.ReportDefinitionID)
	rep, appErr := s.generateReport(ctx, orgID, run.RequestedByID, run.SourceType, def, f, false)
	if appErr != nil {
		return "", nil, nil, appErr
	}
	headers, rows := s.ToCSVData(rep)
	filename := fmt.Sprintf("%s_%s.csv", strings.ToLower(rep.ReportCode), run.GeneratedAt.Format("20060102_150405"))
	return filename, headers, rows, nil
}

func (s *svc) MobileSummary(ctx context.Context, orgID, employeeID string, q request.MobileSummaryQuery) (*response.MobileReportSummaryResponse, *apperrors.Error) {
	now := time.Now().UTC()
	year := q.Year
	if year <= 0 {
		year = now.Year()
	}
	from := strings.TrimSpace(q.From)
	to := strings.TrimSpace(q.To)
	if from == "" {
		from = time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	}
	if to == "" {
		to = time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	}

	att, err := s.repo.QueryMobileAttendanceTotals(ctx, orgID, employeeID, from, to)
	if err != nil {
		return nil, apperrors.Internal()
	}
	ot, err := s.repo.QueryMobileOvertimeTotals(ctx, orgID, employeeID, from, to)
	if err != nil {
		return nil, apperrors.Internal()
	}
	leaves, err := s.repo.QueryMobileLeaveSummary(ctx, orgID, employeeID, year)
	if err != nil {
		return nil, apperrors.Internal()
	}

	leaveOut := make([]map[string]any, 0, len(leaves))
	for _, l := range leaves {
		leaveOut = append(leaveOut, map[string]any{
			"leaveTypeCode": l.LeaveTypeCode,
			"leaveTypeName": l.LeaveTypeName,
			"allocatedDays": l.AllocatedDays,
			"usedDays":      l.UsedDays,
			"pendingDays":   l.PendingDays,
			"remainingDays": l.RemainingDays,
		})
	}

	return &response.MobileReportSummaryResponse{
		EmployeeID:  employeeID,
		Period:      response.ReportPeriod{From: from, To: to},
		Year:        year,
		GeneratedAt: now,
		Attendance: map[string]any{
			"totalDays":         att.TotalDays,
			"presentDays":       att.PresentDays,
			"lateDays":          att.LateDays,
			"absentDays":        att.AbsentDays,
			"workedMinutes":     att.WorkedMinutes,
			"lateMinutes":       att.LateMinutes,
			"earlyLeaveMinutes": att.EarlyLeaveMinutes,
		},
		Overtime: map[string]any{
			"totalRequests":   ot.TotalRequests,
			"approvedCount":   ot.ApprovedCount,
			"pendingCount":    ot.PendingCount,
			"rejectedCount":   ot.RejectedCount,
			"approvedMinutes": ot.ApprovedMinutes,
		},
		Leave: leaveOut,
	}, nil
}

func (s *svc) ToCSVData(rep *response.GeneratedReportResponse) ([]string, [][]string) {
	headers := make([]string, len(rep.Columns))
	for i, col := range rep.Columns {
		headers[i] = col.Label
	}
	rows := make([][]string, 0, len(rep.Rows))
	for _, r := range rep.Rows {
		line := make([]string, len(rep.Columns))
		for i, col := range rep.Columns {
			if val, ok := r[col.Key]; ok && val != nil {
				line[i] = fmt.Sprintf("%v", val)
			}
		}
		rows = append(rows, line)
	}
	return headers, rows
}

func (s *svc) generateReport(ctx context.Context, orgID, actorID, sourceType string, def *models.ReportDefinition, f request.ReportFilterQuery, recordRun bool) (*response.GeneratedReportResponse, *apperrors.Error) {
	src := strings.ToUpper(strings.TrimSpace(sourceType))
	now := time.Now().UTC()
	reportCode := allowedOrgSources[src]
	reportName := src + " Report"
	if def != nil {
		reportCode = def.ReportCode
		reportName = def.ReportName
	}

	var cols []response.ReportColumn
	var rows []map[string]any
	var summary map[string]any
	var err error

	switch src {
	case "EMPLOYEES":
		cols, rows, summary, err = s.buildEmployeeReport(ctx, orgID, f)
	case "ATTENDANCE":
		cols, rows, summary, err = s.buildAttendanceReport(ctx, orgID, f)
	case "OVERTIME":
		cols, rows, summary, err = s.buildOvertimeReport(ctx, orgID, f)
	case "LEAVE":
		cols, rows, summary, err = s.buildLeaveReport(ctx, orgID, f)
	case "SHIFTS":
		cols, rows, summary, err = s.buildShiftReport(ctx, orgID, f)
	case "HOLIDAYS":
		cols, rows, summary, err = s.buildHolidayReport(ctx, orgID, f)
	case "BRANCHES":
		cols, rows, summary, err = s.buildBranchReport(ctx, orgID, f)
	case "DEPARTMENTS":
		cols, rows, summary, err = s.buildDepartmentReport(ctx, orgID, f)
	case "EXITS":
		cols, rows, summary, err = s.buildExitReport(ctx, orgID, f)
	case "KPIS":
		cols, rows, summary, err = s.buildKPIReport(ctx, orgID, f)
	default:
		return nil, apperrors.BadRequest("Unsupported report source type.")
	}
	if err != nil {
		return nil, apperrors.Internal()
	}

	if formID := strings.TrimSpace(f.FormID); formID != "" {
		fields, fErr := s.repo.ListFieldsByVisibleForm(ctx, orgID, formID)
		if fErr == nil && len(fields) > 0 {
			rawCols := make([]reportutil.Column, 0, len(cols))
			for _, c := range cols {
				rawCols = append(rawCols, reportutil.Column{Key: c.Key, Label: c.Label})
			}
			projected := make([]reportutil.FormField, 0, len(fields))
			for _, fld := range fields {
				projected = append(projected, reportutil.FormField{
					FieldName:  fld.FieldName,
					FieldLabel: fld.FieldLabel,
				})
			}
			outCols, outRows := reportutil.ApplyFormProjection(rawCols, rows, projected)
			cols = make([]response.ReportColumn, 0, len(outCols))
			for _, c := range outCols {
				cols = append(cols, response.ReportColumn{Key: c.Key, Label: c.Label})
			}
			rows = outRows
		}
	}

	applied := buildAppliedFilters(f)
	res := &response.GeneratedReportResponse{
		ReportCode:     reportCode,
		ReportName:     reportName,
		SourceType:     src,
		Period:         response.ReportPeriod{From: f.From, To: f.To},
		AppliedFilters: applied,
		GeneratedAt:    now,
		Summary:        summary,
		Columns:        cols,
		Rows:           rows,
		TotalRows:      len(rows),
	}

	if recordRun && def != nil && actorID != "" {
		rawFilter, _ := json.Marshal(f)
		oid := orgID
		run := &models.ReportRun{
			OrganizationID:     &oid,
			ReportDefinitionID: def.ID,
			RequestedByType:    "ORG",
			RequestedByID:      actorID,
			GeneratedAt:        now,
			FilterJSON:         rawFilter,
			Status:             "COMPLETED",
			RowCount:           len(rows),
			CreatedAt:          now,
		}
		if rErr := s.repo.CreateRun(ctx, run); rErr == nil {
			res.RunID = run.ID
		}
	}

	return res, nil
}

func (s *svc) buildEmployeeReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryEmployeeReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "employeeCode", Label: "Employee Code"},
		{Key: "employeeName", Label: "Employee Name"},
		{Key: "email", Label: "Email"},
		{Key: "phone", Label: "Phone"},
		{Key: "branchName", Label: "Branch"},
		{Key: "departmentName", Label: "Department"},
		{Key: "positionName", Label: "Position"},
		{Key: "employmentStatus", Label: "Status"},
		{Key: "dateOfJoining", Label: "Date Of Joining"},
	}
	byStatus := map[string]int{}
	byBranch := map[string]int{}
	byDept := map[string]int{}
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		byStatus[r.EmploymentStatus]++
		if r.BranchName != "" {
			byBranch[r.BranchName]++
		}
		if r.DepartmentName != "" {
			byDept[r.DepartmentName]++
		}
		doj := ""
		if r.DateOfJoining != nil {
			doj = r.DateOfJoining.Format("2006-01-02")
		}
		rows = append(rows, map[string]any{
			"employeeId":       r.EmployeeID,
			"employeeCode":     r.EmployeeCode,
			"employeeName":     r.EmployeeName,
			"email":            r.Email,
			"phone":            r.Phone,
			"branchName":       r.BranchName,
			"departmentName":   r.DepartmentName,
			"positionName":     r.PositionName,
			"employmentStatus": r.EmploymentStatus,
			"dateOfJoining":    doj,
		})
	}
	summary := map[string]any{
		"totalEmployees": len(data),
		"byStatus":       byStatus,
		"byBranch":       byBranch,
		"byDepartment":   byDept,
	}
	return cols, rows, summary, nil
}

func (s *svc) buildAttendanceReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryAttendanceReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "attendanceDate", Label: "Date"},
		{Key: "employeeCode", Label: "Employee Code"},
		{Key: "employeeName", Label: "Employee Name"},
		{Key: "branchName", Label: "Branch"},
		{Key: "departmentName", Label: "Department"},
		{Key: "shiftName", Label: "Shift"},
		{Key: "checkIn", Label: "Check In"},
		{Key: "checkOut", Label: "Check Out"},
		{Key: "attendanceStatus", Label: "Status"},
		{Key: "lateMinutes", Label: "Late Minutes"},
		{Key: "earlyLeaveMinutes", Label: "Early Leave Minutes"},
		{Key: "workedMinutes", Label: "Worked Minutes"},
		{Key: "source", Label: "Source"},
	}
	byStatus := map[string]int{}
	totalWorked, totalLate, totalEarly := 0, 0, 0
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		byStatus[r.AttendanceStatus]++
		totalWorked += r.WorkedMinutes
		totalLate += r.LateMinutes
		totalEarly += r.EarlyLeaveMinutes
		ci, co := "", ""
		if r.CheckIn != nil {
			ci = r.CheckIn.Format(time.RFC3339)
		}
		if r.CheckOut != nil {
			co = r.CheckOut.Format(time.RFC3339)
		}
		rows = append(rows, map[string]any{
			"recordId":          r.RecordID,
			"employeeId":        r.EmployeeID,
			"attendanceDate":    r.AttendanceDate.Format("2006-01-02"),
			"employeeCode":      r.EmployeeCode,
			"employeeName":      r.EmployeeName,
			"branchName":        r.BranchName,
			"departmentName":    r.DepartmentName,
			"shiftName":         r.ShiftName,
			"checkIn":           ci,
			"checkOut":          co,
			"attendanceStatus":  r.AttendanceStatus,
			"lateMinutes":       r.LateMinutes,
			"earlyLeaveMinutes": r.EarlyLeaveMinutes,
			"workedMinutes":     r.WorkedMinutes,
			"source":            r.Source,
		})
	}
	summary := map[string]any{
		"totalRecords":           len(data),
		"byStatus":               byStatus,
		"totalWorkedMinutes":     totalWorked,
		"totalLateMinutes":       totalLate,
		"totalEarlyLeaveMinutes": totalEarly,
	}
	return cols, rows, summary, nil
}

func (s *svc) buildOvertimeReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryOvertimeReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "workDate", Label: "Work Date"},
		{Key: "employeeCode", Label: "Employee Code"},
		{Key: "employeeName", Label: "Employee Name"},
		{Key: "branchName", Label: "Branch"},
		{Key: "departmentName", Label: "Department"},
		{Key: "categoryName", Label: "Category"},
		{Key: "startTime", Label: "Start Time"},
		{Key: "endTime", Label: "End Time"},
		{Key: "requestedMinutes", Label: "Requested Minutes"},
		{Key: "approvedMinutes", Label: "Approved Minutes"},
		{Key: "multiplier", Label: "Rate Multiplier"},
		{Key: "requestStatus", Label: "Status"},
		{Key: "revisionCount", Label: "Revisions"},
	}
	byStatus := map[string]int{}
	totalRequested, totalApproved := 0, 0
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		byStatus[r.RequestStatus]++
		totalRequested += r.RequestedMinutes
		totalApproved += r.ApprovedMinutes
		rows = append(rows, map[string]any{
			"requestId":        r.RequestID,
			"employeeId":       r.EmployeeID,
			"workDate":         r.WorkDate.Format("2006-01-02"),
			"employeeCode":     r.EmployeeCode,
			"employeeName":     r.EmployeeName,
			"branchName":       r.BranchName,
			"departmentName":   r.DepartmentName,
			"categoryCode":     r.CategoryCode,
			"categoryName":     r.CategoryName,
			"startTime":        r.StartTime,
			"endTime":          r.EndTime,
			"requestedMinutes": r.RequestedMinutes,
			"approvedMinutes":  r.ApprovedMinutes,
			"multiplier":       r.Multiplier,
			"requestStatus":    r.RequestStatus,
			"revisionCount":    r.RevisionCount,
		})
	}
	summary := map[string]any{
		"totalRequests":         len(data),
		"byStatus":              byStatus,
		"totalRequestedMinutes": totalRequested,
		"totalApprovedMinutes":  totalApproved,
	}
	return cols, rows, summary, nil
}

func (s *svc) buildLeaveReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryLeaveReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "employeeCode", Label: "Employee Code"},
		{Key: "employeeName", Label: "Employee Name"},
		{Key: "branchName", Label: "Branch"},
		{Key: "departmentName", Label: "Department"},
		{Key: "leaveTypeName", Label: "Leave Type"},
		{Key: "startDate", Label: "Start Date"},
		{Key: "endDate", Label: "End Date"},
		{Key: "requestedDays", Label: "Days"},
		{Key: "isHalfDay", Label: "Half Day"},
		{Key: "requestStatus", Label: "Status"},
		{Key: "source", Label: "Source"},
		{Key: "revisionCount", Label: "Revisions"},
	}
	byStatus := map[string]int{}
	totalRequested, approvedDays := 0.0, 0.0
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		byStatus[r.RequestStatus]++
		totalRequested += r.RequestedDays
		if r.RequestStatus == "APPROVED" {
			approvedDays += r.RequestedDays
		}
		rows = append(rows, map[string]any{
			"requestId":      r.RequestID,
			"employeeId":     r.EmployeeID,
			"employeeCode":   r.EmployeeCode,
			"employeeName":   r.EmployeeName,
			"branchName":     r.BranchName,
			"departmentName": r.DepartmentName,
			"leaveTypeCode":  r.LeaveTypeCode,
			"leaveTypeName":  r.LeaveTypeName,
			"startDate":      r.StartDate.Format("2006-01-02"),
			"endDate":        r.EndDate.Format("2006-01-02"),
			"requestedDays":  r.RequestedDays,
			"isHalfDay":      r.IsHalfDay,
			"requestStatus":  r.RequestStatus,
			"source":         r.Source,
			"revisionCount":  r.RevisionCount,
		})
	}
	summary := map[string]any{
		"totalRequests":      len(data),
		"byStatus":           byStatus,
		"totalRequestedDays": totalRequested,
		"approvedDays":       approvedDays,
	}
	return cols, rows, summary, nil
}

func (s *svc) buildShiftReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryShiftReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "shiftName", Label: "Shift Name"},
		{Key: "branchName", Label: "Branch"},
		{Key: "startTime", Label: "Start Time"},
		{Key: "endTime", Label: "End Time"},
		{Key: "breakMinutes", Label: "Break Minutes"},
		{Key: "employeeCode", Label: "Employee Code"},
		{Key: "employeeName", Label: "Employee Name"},
		{Key: "effectiveFrom", Label: "Effective From"},
		{Key: "effectiveTo", Label: "Effective To"},
		{Key: "status", Label: "Status"},
	}
	byShift := map[string]int{}
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		byShift[r.ShiftName]++
		effTo := ""
		if r.EffectiveTo != nil {
			effTo = r.EffectiveTo.Format("2006-01-02")
		}
		rows = append(rows, map[string]any{
			"assignmentId":  r.AssignmentID,
			"shiftId":       r.ShiftID,
			"shiftName":     r.ShiftName,
			"branchName":    r.BranchName,
			"startTime":     r.StartTime,
			"endTime":       r.EndTime,
			"breakMinutes":  r.BreakMinutes,
			"employeeId":    r.EmployeeID,
			"employeeCode":  r.EmployeeCode,
			"employeeName":  r.EmployeeName,
			"effectiveFrom": r.EffectiveFrom.Format("2006-01-02"),
			"effectiveTo":   effTo,
			"status":        r.AssignmentStat,
		})
	}
	summary := map[string]any{
		"totalAssignments": len(data),
		"uniqueShifts":     len(byShift),
		"byShift":          byShift,
	}
	return cols, rows, summary, nil
}

func (s *svc) buildHolidayReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryHolidayReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "holidayName", Label: "Holiday Name"},
		{Key: "branchName", Label: "Branch"},
		{Key: "startDate", Label: "Start Date"},
		{Key: "endDate", Label: "End Date"},
		{Key: "daysCount", Label: "Days"},
		{Key: "holidayType", Label: "Type"},
		{Key: "isPaid", Label: "Is Paid"},
	}
	byType := map[string]int{}
	paidCount, totalDays := 0, 0
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		days := int(r.EndDate.Sub(r.StartDate).Hours()/24) + 1
		if days < 1 {
			days = 1
		}
		byType[r.HolidayType]++
		totalDays += days
		if r.IsPaid {
			paidCount++
		}
		rows = append(rows, map[string]any{
			"holidayId":   r.HolidayID,
			"holidayName": r.HolidayName,
			"branchName":  r.BranchName,
			"startDate":   r.StartDate.Format("2006-01-02"),
			"endDate":     r.EndDate.Format("2006-01-02"),
			"daysCount":   days,
			"holidayType": r.HolidayType,
			"isPaid":      r.IsPaid,
		})
	}
	summary := map[string]any{
		"totalHolidays":    len(data),
		"paidHolidays":     paidCount,
		"totalHolidayDays": totalDays,
		"byType":           byType,
	}
	return cols, rows, summary, nil
}

func (s *svc) buildBranchReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryBranchReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "branchCode", Label: "Branch Code"},
		{Key: "branchName", Label: "Branch Name"},
		{Key: "address", Label: "Address"},
		{Key: "status", Label: "Status"},
		{Key: "employeeCount", Label: "Employees"},
	}
	totalEmployees, active := 0, 0
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		totalEmployees += r.EmployeeCount
		if strings.EqualFold(r.Status, "ACTIVE") {
			active++
		}
		rows = append(rows, map[string]any{
			"branchId":      r.BranchID,
			"branchCode":    r.BranchCode,
			"branchName":    r.BranchName,
			"address":       r.Address,
			"status":        r.Status,
			"employeeCount": r.EmployeeCount,
		})
	}
	return cols, rows, map[string]any{
		"totalBranches":  len(data),
		"activeBranches": active,
		"totalEmployees": totalEmployees,
	}, nil
}

func (s *svc) buildDepartmentReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryDepartmentReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "departmentCode", Label: "Department Code"},
		{Key: "departmentName", Label: "Department Name"},
		{Key: "branchName", Label: "Branch"},
		{Key: "status", Label: "Status"},
		{Key: "employeeCount", Label: "Employees"},
	}
	totalEmployees, active := 0, 0
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		totalEmployees += r.EmployeeCount
		if strings.EqualFold(r.Status, "ACTIVE") {
			active++
		}
		rows = append(rows, map[string]any{
			"departmentId":   r.DepartmentID,
			"departmentCode": r.DepartmentCode,
			"departmentName": r.DepartmentName,
			"branchName":     r.BranchName,
			"status":         r.Status,
			"employeeCount":  r.EmployeeCount,
		})
	}
	return cols, rows, map[string]any{
		"totalDepartments":  len(data),
		"activeDepartments": active,
		"totalEmployees":    totalEmployees,
	}, nil
}

func (s *svc) buildExitReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryExitReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "employeeCode", Label: "Employee Code"},
		{Key: "employeeName", Label: "Employee Name"},
		{Key: "branchName", Label: "Branch"},
		{Key: "departmentName", Label: "Department"},
		{Key: "exitType", Label: "Exit Type"},
		{Key: "effectiveDate", Label: "Effective Date"},
		{Key: "decisionStatus", Label: "Decision Status"},
		{Key: "reason", Label: "Reason"},
	}
	byType := map[string]int{}
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		byType[r.ExitType]++
		rows = append(rows, map[string]any{
			"exitId":         r.ExitID,
			"employeeId":     r.EmployeeID,
			"employeeCode":   r.EmployeeCode,
			"employeeName":   r.EmployeeName,
			"branchName":     r.BranchName,
			"departmentName": r.DepartmentName,
			"exitType":       r.ExitType,
			"effectiveDate":  r.EffectiveDate.Format("2006-01-02"),
			"decisionStatus": r.DecisionStatus,
			"reason":         r.Reason,
		})
	}
	return cols, rows, map[string]any{
		"totalExits": len(data),
		"byExitType": byType,
	}, nil
}

func (s *svc) buildKPIReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]response.ReportColumn, []map[string]any, map[string]any, error) {
	data, err := s.repo.QueryKPIReport(ctx, orgID, f)
	if err != nil {
		return nil, nil, nil, err
	}
	cols := []response.ReportColumn{
		{Key: "evaluationDate", Label: "Evaluation Date"},
		{Key: "employeeCode", Label: "Employee Code"},
		{Key: "employeeName", Label: "Employee Name"},
		{Key: "branchName", Label: "Branch"},
		{Key: "departmentName", Label: "Department"},
		{Key: "kpiName", Label: "KPI Name"},
		{Key: "score", Label: "Score"},
		{Key: "notes", Label: "Notes"},
	}
	totalScore := 0.0
	rows := make([]map[string]any, 0, len(data))
	for _, r := range data {
		totalScore += r.Score
		rows = append(rows, map[string]any{
			"kpiId":          r.KPIID,
			"employeeId":     r.EmployeeID,
			"evaluationDate": r.EvaluationDate.Format("2006-01-02"),
			"employeeCode":   r.EmployeeCode,
			"employeeName":   r.EmployeeName,
			"branchName":     r.BranchName,
			"departmentName": r.DepartmentName,
			"kpiName":        r.KPIName,
			"score":          r.Score,
			"notes":          r.Notes,
		})
	}
	avg := 0.0
	if len(data) > 0 {
		avg = float64(int((totalScore/float64(len(data)))*100+0.5)) / 100
	}
	return cols, rows, map[string]any{
		"totalEvaluations": len(data),
		"averageScore":     avg,
	}, nil
}

func (s *svc) loadForms(ctx context.Context, defID string) ([]response.ReportFormResponse, error) {
	forms, err := s.repo.ListFormsByDefinition(ctx, defID)
	if err != nil {
		return nil, err
	}
	out := make([]response.ReportFormResponse, 0, len(forms))
	for _, form := range forms {
		fields, fErr := s.repo.ListFieldsByForm(ctx, form.ID)
		if fErr != nil {
			return nil, fErr
		}
		out = append(out, toFormResp(form, fields))
	}
	return out, nil
}

func buildFieldModels(inputs []request.ReportFormFieldInput, now time.Time) []models.ReportFormField {
	fields := make([]models.ReportFormField, 0, len(inputs))
	for i, in := range inputs {
		dt := strings.ToUpper(strings.TrimSpace(in.DataType))
		if dt == "" {
			dt = "STRING"
		}
		order := in.DisplayOrder
		if order == 0 {
			order = i + 1
		}
		fields = append(fields, models.ReportFormField{
			FieldName:    strings.TrimSpace(in.FieldName),
			FieldLabel:   strings.TrimSpace(in.FieldLabel),
			DataType:     dt,
			DisplayOrder: order,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
	}
	return fields
}

func buildAppliedFilters(f request.ReportFilterQuery) map[string]any {
	m := map[string]any{}
	if f.From != "" {
		m["from"] = f.From
	}
	if f.To != "" {
		m["to"] = f.To
	}
	if f.BranchID != "" {
		m["branchId"] = f.BranchID
	}
	if f.DepartmentID != "" {
		m["departmentId"] = f.DepartmentID
	}
	if f.PositionID != "" {
		m["positionId"] = f.PositionID
	}
	if f.EmployeeID != "" {
		m["employeeId"] = f.EmployeeID
	}
	if f.LeaveTypeID != "" {
		m["leaveTypeId"] = f.LeaveTypeID
	}
	if f.FormID != "" {
		m["formId"] = f.FormID
	}
	if f.Status != "" {
		m["status"] = f.Status
	}
	if f.Type != "" {
		m["type"] = f.Type
	}
	if f.Q != "" {
		m["q"] = f.Q
	}
	return m
}

func toDefResp(m models.ReportDefinition, forms []response.ReportFormResponse) response.ReportDefinitionResponse {
	return response.ReportDefinitionResponse{
		ID:              m.ID,
		OrganizationID:  m.OrganizationID,
		ReportCode:      m.ReportCode,
		ReportName:      m.ReportName,
		ReportType:      m.ReportType,
		SourceType:      m.SourceType,
		IsSystemDefault: m.IsSystemDefault,
		Status:          m.Status,
		Forms:           forms,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

func toFormResp(f models.ReportForm, fields []models.ReportFormField) response.ReportFormResponse {
	outFields := make([]response.ReportFormFieldResponse, 0, len(fields))
	for _, fld := range fields {
		outFields = append(outFields, response.ReportFormFieldResponse{
			ID:           fld.ID,
			FieldName:    fld.FieldName,
			FieldLabel:   fld.FieldLabel,
			DataType:     fld.DataType,
			DisplayOrder: fld.DisplayOrder,
		})
	}
	return response.ReportFormResponse{
		ID:                 f.ID,
		ReportDefinitionID: f.ReportDefinitionID,
		FormName:           f.FormName,
		Version:            f.Version,
		Status:             f.Status,
		Fields:             outFields,
		CreatedAt:          f.CreatedAt,
		UpdatedAt:          f.UpdatedAt,
	}
}
