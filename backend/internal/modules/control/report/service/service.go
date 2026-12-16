package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/control/report/models"
	"hrgo/backend/internal/modules/control/report/repository"
	"hrgo/backend/internal/modules/control/report/request"
	"hrgo/backend/internal/modules/control/report/response"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/internal/shared/reportutil"
)

type Service interface {
	ListDefinitions(ctx context.Context, q request.ListPlatformReportDefinitionsQuery) ([]response.PlatformReportDefinitionResponse, int64, *apperrors.Error)
	GetDefinitionByID(ctx context.Context, id string) (*response.PlatformReportDefinitionResponse, *apperrors.Error)
	CreateDefinition(ctx context.Context, req request.CreatePlatformReportDefinitionRequest) (*response.PlatformReportDefinitionResponse, *apperrors.Error)
	UpdateDefinition(ctx context.Context, id string, req request.UpdatePlatformReportDefinitionRequest) (*response.PlatformReportDefinitionResponse, *apperrors.Error)
	DeleteDefinition(ctx context.Context, id string) *apperrors.Error

	CreateForm(ctx context.Context, defID string, req request.CreatePlatformReportFormRequest) (*response.ReportFormResponse, *apperrors.Error)
	UpdateForm(ctx context.Context, formID string, req request.UpdatePlatformReportFormRequest) (*response.ReportFormResponse, *apperrors.Error)
	DeleteForm(ctx context.Context, formID string) *apperrors.Error

	OrganizationOverview(ctx context.Context, actorID string, f request.OrganizationOverviewFilter, recordRun bool) (*response.PlatformGeneratedReportResponse, *apperrors.Error)
	PlatformEmployees(ctx context.Context, actorID string, f request.OrganizationOverviewFilter, recordRun bool) (*response.PlatformGeneratedReportResponse, *apperrors.Error)
	ExecuteRun(ctx context.Context, actorID string, req request.ExecutePlatformReportRunRequest) (*response.PlatformGeneratedReportResponse, *apperrors.Error)
	ListRuns(ctx context.Context, q request.ListPlatformReportRunsQuery) ([]response.PlatformReportRunResponse, int64, *apperrors.Error)
	ExportRun(ctx context.Context, runID string) (string, []string, [][]string, *apperrors.Error)
	ToCSVData(rep *response.PlatformGeneratedReportResponse) ([]string, [][]string)
}

type svc struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &svc{repo: repo}
}

func (s *svc) ListDefinitions(ctx context.Context, q request.ListPlatformReportDefinitionsQuery) ([]response.PlatformReportDefinitionResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListDefinitions(ctx, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.PlatformReportDefinitionResponse, 0, len(rows))
	for _, d := range rows {
		out = append(out, toDefResp(d, nil))
	}
	return out, total, nil
}

func (s *svc) GetDefinitionByID(ctx context.Context, id string) (*response.PlatformReportDefinitionResponse, *apperrors.Error) {
	def, err := s.repo.FindDefinitionByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Platform report definition not found.")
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

func (s *svc) CreateDefinition(ctx context.Context, req request.CreatePlatformReportDefinitionRequest) (*response.PlatformReportDefinitionResponse, *apperrors.Error) {
	now := time.Now().UTC()
	def := &models.ReportDefinition{
		ReportCode:      strings.ToUpper(strings.TrimSpace(req.ReportCode)),
		ReportName:      strings.TrimSpace(req.ReportName),
		ReportType:      "PLATFORM",
		SourceType:      strings.ToUpper(strings.TrimSpace(req.SourceType)),
		IsSystemDefault: false,
		Status:          "ACTIVE",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateDefinition(ctx, def); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, apperrors.Conflict("A platform report definition with this code already exists.")
		}
		return nil, apperrors.Internal()
	}
	res := toDefResp(*def, []response.ReportFormResponse{})
	return &res, nil
}

func (s *svc) UpdateDefinition(ctx context.Context, id string, req request.UpdatePlatformReportDefinitionRequest) (*response.PlatformReportDefinitionResponse, *apperrors.Error) {
	def, err := s.repo.FindDefinitionByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Platform report definition not found.")
		}
		return nil, apperrors.Internal()
	}
	if def.IsSystemDefault {
		return nil, apperrors.Conflict("System default platform report definitions cannot be modified.")
	}
	if req.ReportName != nil && strings.TrimSpace(*req.ReportName) != "" {
		def.ReportName = strings.TrimSpace(*req.ReportName)
	}
	if req.SourceType != nil && strings.TrimSpace(*req.SourceType) != "" {
		def.SourceType = strings.ToUpper(strings.TrimSpace(*req.SourceType))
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

func (s *svc) DeleteDefinition(ctx context.Context, id string) *apperrors.Error {
	if err := s.repo.SoftDeleteDefinition(ctx, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("Custom platform report definition not found.")
		}
		return apperrors.Internal()
	}
	return nil
}

func (s *svc) CreateForm(ctx context.Context, defID string, req request.CreatePlatformReportFormRequest) (*response.ReportFormResponse, *apperrors.Error) {
	def, err := s.repo.FindDefinitionByID(ctx, defID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Platform report definition not found.")
		}
		return nil, apperrors.Internal()
	}
	now := time.Now().UTC()
	form := &models.ReportForm{
		ReportDefinitionID: def.ID,
		FormName:           strings.TrimSpace(req.FormName),
		Status:             "ACTIVE",
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	fields := buildFields(req.Fields, now)
	if err := s.repo.CreateFormWithFields(ctx, form, fields); err != nil {
		return nil, apperrors.Internal()
	}
	res := toFormResp(*form, fields)
	return &res, nil
}

func (s *svc) UpdateForm(ctx context.Context, formID string, req request.UpdatePlatformReportFormRequest) (*response.ReportFormResponse, *apperrors.Error) {
	form, _, err := s.repo.FindFormByID(ctx, formID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Platform report form not found.")
		}
		return nil, apperrors.Internal()
	}
	now := time.Now().UTC()
	if req.FormName != nil && strings.TrimSpace(*req.FormName) != "" {
		form.FormName = strings.TrimSpace(*req.FormName)
	}
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		form.Status = strings.ToUpper(strings.TrimSpace(*req.Status))
	}
	form.UpdatedAt = now
	replace := req.Fields != nil
	var fields []models.ReportFormField
	if replace {
		fields = buildFields(req.Fields, now)
	}
	if err := s.repo.UpdateFormWithFields(ctx, form, fields, replace); err != nil {
		return nil, apperrors.Internal()
	}
	if !replace {
		fields, _ = s.repo.ListFieldsByForm(ctx, form.ID)
	}
	res := toFormResp(*form, fields)
	return &res, nil
}

func (s *svc) DeleteForm(ctx context.Context, formID string) *apperrors.Error {
	if _, _, err := s.repo.FindFormByID(ctx, formID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("Platform report form not found.")
		}
		return apperrors.Internal()
	}
	if err := s.repo.SoftDeleteForm(ctx, formID); err != nil {
		return apperrors.Internal()
	}
	return nil
}

func (s *svc) OrganizationOverview(ctx context.Context, actorID string, f request.OrganizationOverviewFilter, recordRun bool) (*response.PlatformGeneratedReportResponse, *apperrors.Error) {
	def, _ := s.repo.FindDefinitionByCode(ctx, "PLATFORM_ORG_OVERVIEW")
	return s.generateReport(ctx, actorID, "ORGANIZATIONS", def, f, recordRun)
}

func (s *svc) PlatformEmployees(ctx context.Context, actorID string, f request.OrganizationOverviewFilter, recordRun bool) (*response.PlatformGeneratedReportResponse, *apperrors.Error) {
	def, _ := s.repo.FindDefinitionByCode(ctx, "PLATFORM_EMPLOYEE_REPORT")
	return s.generateReport(ctx, actorID, "EMPLOYEES", def, f, recordRun)
}

func (s *svc) ExecuteRun(ctx context.Context, actorID string, req request.ExecutePlatformReportRunRequest) (*response.PlatformGeneratedReportResponse, *apperrors.Error) {
	var def *models.ReportDefinition
	var err error
	if strings.TrimSpace(req.ReportDefinitionID) != "" {
		def, err = s.repo.FindDefinitionByID(ctx, strings.TrimSpace(req.ReportDefinitionID))
	} else if strings.TrimSpace(req.ReportCode) != "" {
		def, err = s.repo.FindDefinitionByCode(ctx, strings.TrimSpace(req.ReportCode))
	} else {
		def, err = s.repo.FindDefinitionByCode(ctx, "PLATFORM_ORG_OVERVIEW")
	}
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Platform report definition not found.")
		}
		return nil, apperrors.Internal()
	}
	return s.generateReport(ctx, actorID, def.SourceType, def, req.Filters, true)
}

func (s *svc) ListRuns(ctx context.Context, q request.ListPlatformReportRunsQuery) ([]response.PlatformReportRunResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListRuns(ctx, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.PlatformReportRunResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, response.PlatformReportRunResponse{
			ID:                 r.ID,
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

func (s *svc) ExportRun(ctx context.Context, runID string) (string, []string, [][]string, *apperrors.Error) {
	run, err := s.repo.FindRunByID(ctx, runID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil, nil, apperrors.NotFound("Platform report run not found.")
		}
		return "", nil, nil, apperrors.Internal()
	}
	var f request.OrganizationOverviewFilter
	if len(run.FilterJSON) > 0 {
		_ = json.Unmarshal(run.FilterJSON, &f)
	}
	def, _ := s.repo.FindDefinitionByID(ctx, run.ReportDefinitionID)
	src := "ORGANIZATIONS"
	if def != nil && strings.TrimSpace(def.SourceType) != "" {
		src = def.SourceType
	}
	rep, appErr := s.generateReport(ctx, run.RequestedByID, src, def, f, false)
	if appErr != nil {
		return "", nil, nil, appErr
	}
	headers, rows := s.ToCSVData(rep)
	filename := fmt.Sprintf("%s_%s.csv", strings.ToLower(rep.ReportCode), run.GeneratedAt.Format("20060102_150405"))
	return filename, headers, rows, nil
}

func (s *svc) ToCSVData(rep *response.PlatformGeneratedReportResponse) ([]string, [][]string) {
	headers := make([]string, len(rep.Columns))
	for i, c := range rep.Columns {
		headers[i] = c.Label
	}
	rows := make([][]string, 0, len(rep.Rows))
	for _, r := range rep.Rows {
		line := make([]string, len(rep.Columns))
		for i, c := range rep.Columns {
			if v, ok := r[c.Key]; ok && v != nil {
				line[i] = fmt.Sprintf("%v", v)
			}
		}
		rows = append(rows, line)
	}
	return headers, rows
}

func (s *svc) generateReport(ctx context.Context, actorID, sourceType string, def *models.ReportDefinition, f request.OrganizationOverviewFilter, recordRun bool) (*response.PlatformGeneratedReportResponse, *apperrors.Error) {
	src := strings.ToUpper(strings.TrimSpace(sourceType))
	if src == "" {
		src = "ORGANIZATIONS"
	}

	now := time.Now().UTC()
	reportCode := "PLATFORM_ORG_OVERVIEW"
	reportName := "Organization Overview Report"
	if src == "EMPLOYEES" {
		reportCode = "PLATFORM_EMPLOYEE_REPORT"
		reportName = "Platform Employee Directory Report"
	}
	if def != nil {
		reportCode = def.ReportCode
		reportName = def.ReportName
		if strings.TrimSpace(def.SourceType) != "" {
			src = strings.ToUpper(strings.TrimSpace(def.SourceType))
		}
	}

	var rawCols []reportutil.Column
	var rows []map[string]any
	var summary map[string]any

	switch src {
	case "EMPLOYEES":
		data, err := s.repo.QueryPlatformEmployees(ctx, f)
		if err != nil {
			return nil, apperrors.Internal()
		}
		rawCols = []reportutil.Column{
			{Key: "organizationCode", Label: "Org Code"},
			{Key: "organizationName", Label: "Organization"},
			{Key: "employeeCode", Label: "Employee Code"},
			{Key: "employeeName", Label: "Employee Name"},
			{Key: "email", Label: "Email"},
			{Key: "branchName", Label: "Branch"},
			{Key: "departmentName", Label: "Department"},
			{Key: "positionName", Label: "Position"},
			{Key: "employmentStatus", Label: "Status"},
			{Key: "dateOfJoining", Label: "Date Of Joining"},
		}
		byStatus := map[string]int{}
		byOrg := map[string]int{}
		rows = make([]map[string]any, 0, len(data))
		for _, r := range data {
			byStatus[r.EmploymentStatus]++
			byOrg[r.OrganizationCode]++
			doj := ""
			if r.DateOfJoining != nil {
				doj = r.DateOfJoining.Format("2006-01-02")
			}
			rows = append(rows, map[string]any{
				"employeeId":       r.EmployeeID,
				"organizationId":   r.OrganizationID,
				"organizationCode": r.OrganizationCode,
				"organizationName": r.OrganizationName,
				"employeeCode":     r.EmployeeCode,
				"employeeName":     r.EmployeeName,
				"email":            r.Email,
				"branchName":       r.BranchName,
				"departmentName":   r.DepartmentName,
				"positionName":     r.PositionName,
				"employmentStatus": r.EmploymentStatus,
				"dateOfJoining":    doj,
			})
		}
		summary = map[string]any{
			"totalEmployees": len(data),
			"organizations":  len(byOrg),
			"byStatus":       byStatus,
		}
	default:
		data, err := s.repo.QueryOrganizationOverview(ctx, f)
		if err != nil {
			return nil, apperrors.Internal()
		}
		rawCols = []reportutil.Column{
			{Key: "code", Label: "Organization Code"},
			{Key: "displayName", Label: "Display Name"},
			{Key: "legalName", Label: "Legal Name"},
			{Key: "country", Label: "Country"},
			{Key: "status", Label: "Lifecycle Status"},
			{Key: "employeeCount", Label: "Employees"},
			{Key: "activeAccountCount", Label: "Active Accounts"},
			{Key: "createdAt", Label: "Created At"},
		}
		byStatus := map[string]int{}
		totalEmployees := 0
		totalActiveAccounts := 0
		rows = make([]map[string]any, 0, len(data))
		for _, r := range data {
			byStatus[r.Status]++
			totalEmployees += r.EmployeeCount
			totalActiveAccounts += r.ActiveAccountCount
			rows = append(rows, map[string]any{
				"organizationId":     r.OrganizationID,
				"code":               r.Code,
				"displayName":        r.DisplayName,
				"legalName":          r.LegalName,
				"country":            r.Country,
				"status":             r.Status,
				"employeeCount":      r.EmployeeCount,
				"activeAccountCount": r.ActiveAccountCount,
				"createdAt":          r.CreatedAt.Format(time.RFC3339),
			})
		}
		summary = map[string]any{
			"totalOrganizations":     len(data),
			"activeOrganizations":    byStatus["ACTIVE"],
			"pendingOrganizations":   byStatus["PENDING"],
			"suspendedOrganizations": byStatus["SUSPENDED"],
			"inactiveOrganizations":  byStatus["INACTIVE"],
			"byStatus":               byStatus,
			"totalEmployees":         totalEmployees,
			"totalActiveAccounts":    totalActiveAccounts,
		}
	}

	if formID := strings.TrimSpace(f.FormID); formID != "" {
		fields, fErr := s.repo.ListFieldsByForm(ctx, formID)
		if fErr == nil && len(fields) > 0 {
			projected := make([]reportutil.FormField, 0, len(fields))
			for _, fld := range fields {
				projected = append(projected, reportutil.FormField{
					FieldName:  fld.FieldName,
					FieldLabel: fld.FieldLabel,
				})
			}
			rawCols, rows = reportutil.ApplyFormProjection(rawCols, rows, projected)
		}
	}

	cols := make([]response.ReportColumn, 0, len(rawCols))
	for _, c := range rawCols {
		cols = append(cols, response.ReportColumn{Key: c.Key, Label: c.Label})
	}

	applied := map[string]any{}
	if f.OrganizationID != "" {
		applied["organizationId"] = f.OrganizationID
	}
	if f.From != "" {
		applied["from"] = f.From
	}
	if f.To != "" {
		applied["to"] = f.To
	}
	if f.Status != "" {
		applied["status"] = f.Status
	}
	if f.Country != "" {
		applied["country"] = f.Country
	}
	if f.FormID != "" {
		applied["formId"] = f.FormID
	}
	if f.Q != "" {
		applied["q"] = f.Q
	}

	res := &response.PlatformGeneratedReportResponse{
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
		run := &models.ReportRun{
			ReportDefinitionID: def.ID,
			RequestedByType:    "PLATFORM",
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

func buildFields(inputs []request.ReportFormFieldInput, now time.Time) []models.ReportFormField {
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

func toDefResp(m models.ReportDefinition, forms []response.ReportFormResponse) response.PlatformReportDefinitionResponse {
	return response.PlatformReportDefinitionResponse{
		ID:              m.ID,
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
	out := make([]response.ReportFormFieldResponse, 0, len(fields))
	for _, fld := range fields {
		out = append(out, response.ReportFormFieldResponse{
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
		Fields:             out,
		CreatedAt:          f.CreatedAt,
		UpdatedAt:          f.UpdatedAt,
	}
}
