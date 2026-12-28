package service

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/overtime/models"
	"hrgo/backend/internal/modules/workspace/overtime/repository"
	"hrgo/backend/internal/modules/workspace/overtime/request"
	"hrgo/backend/internal/modules/workspace/overtime/response"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/internal/shared/workflowcheck"
)

var hhmmRegex = regexp.MustCompile(`^([01]\d|2[0-3]):([0-5]\d)$`)

type Service interface {
	ListCategories(ctx context.Context, orgID string, q request.ListOvertimeCategoriesQuery, activeOnly bool) ([]response.OvertimeCategoryResponse, int64, *apperrors.Error)
	CreateCategory(ctx context.Context, orgID string, req request.CreateOvertimeCategoryRequest) (*response.OvertimeCategoryResponse, *apperrors.Error)
	UpdateCategory(ctx context.Context, orgID, id string, req request.UpdateOvertimeCategoryRequest) (*response.OvertimeCategoryResponse, *apperrors.Error)
	DeleteCategory(ctx context.Context, orgID, id string) *apperrors.Error

	ListRules(ctx context.Context, orgID string, q request.ListOvertimeRulesQuery) ([]response.OvertimeRuleResponse, int64, *apperrors.Error)
	UpdateRule(ctx context.Context, orgID, categoryID string, req request.UpdateOvertimeRuleRequest) (*response.OvertimeRuleResponse, *apperrors.Error)

	ListRequests(ctx context.Context, orgID string, q request.ListOvertimeRequestsQuery) ([]response.OvertimeRequestResponse, int64, *apperrors.Error)
	GetRequestByID(ctx context.Context, orgID, id, restrictEmployeeID string) (*response.OvertimeRequestResponse, *apperrors.Error)
	CreateRequest(ctx context.Context, orgID, actorEmployeeID string, req request.CreateOvertimeRequest) (*response.OvertimeRequestResponse, *apperrors.Error)
	EditRejectedRequest(ctx context.Context, orgID, id, restrictEmployeeID string, req request.EditOvertimeRequest) (*response.OvertimeRequestResponse, *apperrors.Error)
	CancelOwnRequest(ctx context.Context, orgID, id, employeeID string) (*response.OvertimeRequestResponse, *apperrors.Error)
	ReviewRequest(ctx context.Context, orgID, id, actorAccountID string, req request.ReviewOvertimeRequest) (*response.OvertimeRequestResponse, *apperrors.Error)

	ListEntries(ctx context.Context, orgID string, q request.ListOvertimeEntriesQuery) ([]response.OvertimeEntryResponse, int64, *apperrors.Error)
	CreateManualEntry(ctx context.Context, orgID string, req request.CreateManualOvertimeEntryRequest) (*response.OvertimeEntryResponse, *apperrors.Error)
}

type svc struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &svc{repo: repo}
}

func (s *svc) ListCategories(ctx context.Context, orgID string, q request.ListOvertimeCategoriesQuery, activeOnly bool) ([]response.OvertimeCategoryResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListCategories(ctx, orgID, q, activeOnly)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.OvertimeCategoryResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toCategoryResp(r))
	}
	return out, total, nil
}

func (s *svc) CreateCategory(ctx context.Context, orgID string, req request.CreateOvertimeCategoryRequest) (*response.OvertimeCategoryResponse, *apperrors.Error) {
	if req.MinMinutes > req.MaxDailyMinutes {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "minMinutes", Message: "minMinutes cannot exceed maxDailyMinutes."}})
	}
	if req.ApprovalWorkflowID != nil && strings.TrimSpace(*req.ApprovalWorkflowID) != "" {
		ok, err := s.repo.ValidateWorkflow(ctx, orgID, strings.TrimSpace(*req.ApprovalWorkflowID))
		if err != nil {
			return nil, apperrors.Internal()
		}
		if !ok {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "approvalWorkflowId", Message: "Approval workflow not found for OVERTIME module."}})
		}
	}

	preApp := true
	if req.RequiresPreApproval != nil {
		preApp = *req.RequiresPreApproval
	}
	calcType := "HOURLY_MULTIPLIER"
	if req.CalculationType != nil && strings.TrimSpace(*req.CalculationType) != "" {
		calcType = strings.ToUpper(strings.TrimSpace(*req.CalculationType))
	}
	ruleCfg := req.RuleConfig
	if len(ruleCfg) == 0 {
		ruleCfg = json.RawMessage(`{}`)
	}

	now := time.Now().UTC()
	cat := &models.OvertimeCategory{
		OrganizationID: orgID,
		Code:           strings.ToUpper(strings.TrimSpace(req.Code)),
		Name:           strings.TrimSpace(req.Name),
		Description:    req.Description,
		RateMultiplier: req.RateMultiplier,
		Status:         "ACTIVE",
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	rule := &models.OvertimeRule{
		ApprovalWorkflowID:  req.ApprovalWorkflowID,
		RuleName:            req.RuleName,
		CalculationType:     calcType,
		RuleConfig:          ruleCfg,
		IsActive:            true,
		MinMinutes:          req.MinMinutes,
		MaxDailyMinutes:     req.MaxDailyMinutes,
		RequiresPreApproval: preApp,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.repo.CreateCategoryWithRule(ctx, cat, rule); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, apperrors.Conflict("An overtime category with this code already exists.")
		}
		return nil, apperrors.Internal()
	}
	res := toCategoryResp(repository.CategoryWithRule{
		OvertimeCategory:    *cat,
		MinMinutes:          rule.MinMinutes,
		MaxDailyMinutes:     rule.MaxDailyMinutes,
		RequiresPreApproval: rule.RequiresPreApproval,
		ApprovalWorkflowID:  rule.ApprovalWorkflowID,
		RuleName:            rule.RuleName,
		CalculationType:     rule.CalculationType,
		RuleConfig:          rule.RuleConfig,
	})
	return &res, nil
}

func (s *svc) UpdateCategory(ctx context.Context, orgID, id string, req request.UpdateOvertimeCategoryRequest) (*response.OvertimeCategoryResponse, *apperrors.Error) {
	cat, err := s.repo.FindCategoryByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Overtime category not found.")
		}
		return nil, apperrors.Internal()
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		cat.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		cat.Description = req.Description
	}
	if req.RateMultiplier != nil {
		cat.RateMultiplier = *req.RateMultiplier
	}
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		cat.Status = strings.ToUpper(strings.TrimSpace(*req.Status))
	}
	cat.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateCategory(ctx, &cat.OvertimeCategory); err != nil {
		return nil, apperrors.Internal()
	}
	res := toCategoryResp(*cat)
	return &res, nil
}

func (s *svc) DeleteCategory(ctx context.Context, orgID, id string) *apperrors.Error {
	if _, err := s.repo.FindCategoryByID(ctx, orgID, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("Overtime category not found.")
		}
		return apperrors.Internal()
	}
	if err := s.repo.SoftDeleteCategory(ctx, orgID, id); err != nil {
		return apperrors.Internal()
	}
	return nil
}

func (s *svc) ListRules(ctx context.Context, orgID string, q request.ListOvertimeRulesQuery) ([]response.OvertimeRuleResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListRules(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.OvertimeRuleResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toRuleResp(r))
	}
	return out, total, nil
}

func (s *svc) UpdateRule(ctx context.Context, orgID, categoryID string, req request.UpdateOvertimeRuleRequest) (*response.OvertimeRuleResponse, *apperrors.Error) {
	cat, err := s.repo.FindCategoryByID(ctx, orgID, categoryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Overtime category not found.")
		}
		return nil, apperrors.Internal()
	}
	if req.ApprovalWorkflowID != nil && strings.TrimSpace(*req.ApprovalWorkflowID) != "" {
		ok, vErr := s.repo.ValidateWorkflow(ctx, orgID, strings.TrimSpace(*req.ApprovalWorkflowID))
		if vErr != nil {
			return nil, apperrors.Internal()
		}
		if !ok {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "approvalWorkflowId", Message: "Approval workflow not found for OVERTIME module."}})
		}
	}

	rule, err := s.repo.FindRuleByCategory(ctx, orgID, categoryID)
	now := time.Now().UTC()
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return nil, apperrors.Internal()
		}
		rule = &models.OvertimeRule{
			OrganizationID:      orgID,
			OvertimeCategoryID:  categoryID,
			CalculationType:     "HOURLY_MULTIPLIER",
			RuleConfig:          json.RawMessage(`{}`),
			IsActive:            true,
			MinMinutes:          30,
			MaxDailyMinutes:     480,
			RequiresPreApproval: true,
			CreatedAt:           now,
		}
	}

	if req.ApprovalWorkflowID != nil {
		trimmed := strings.TrimSpace(*req.ApprovalWorkflowID)
		if trimmed == "" {
			rule.ApprovalWorkflowID = nil
		} else {
			rule.ApprovalWorkflowID = &trimmed
		}
	}
	if req.RuleName != nil {
		rule.RuleName = req.RuleName
	}
	if req.CalculationType != nil && strings.TrimSpace(*req.CalculationType) != "" {
		rule.CalculationType = strings.ToUpper(strings.TrimSpace(*req.CalculationType))
	}
	if req.MinMinutes != nil {
		rule.MinMinutes = *req.MinMinutes
	}
	if req.MaxDailyMinutes != nil {
		rule.MaxDailyMinutes = *req.MaxDailyMinutes
	}
	if rule.MinMinutes > rule.MaxDailyMinutes {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "minMinutes", Message: "minMinutes cannot exceed maxDailyMinutes."}})
	}
	if req.RequiresPreApproval != nil {
		rule.RequiresPreApproval = *req.RequiresPreApproval
	}
	if len(req.RuleConfig) > 0 {
		rule.RuleConfig = req.RuleConfig
	}
	if req.IsActive != nil {
		rule.IsActive = *req.IsActive
	}
	rule.UpdatedAt = now

	if err := s.repo.UpsertRule(ctx, rule); err != nil {
		return nil, apperrors.Internal()
	}
	rule.CategoryCode = cat.Code
	rule.CategoryName = cat.Name
	res := toRuleResp(*rule)
	return &res, nil
}

func (s *svc) ListRequests(ctx context.Context, orgID string, q request.ListOvertimeRequestsQuery) ([]response.OvertimeRequestResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListRequests(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.OvertimeRequestResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toReqResp(r))
	}
	return out, total, nil
}

func (s *svc) GetRequestByID(ctx context.Context, orgID, id, restrictEmployeeID string) (*response.OvertimeRequestResponse, *apperrors.Error) {
	ot, err := s.repo.FindRequestByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Overtime request not found.")
		}
		return nil, apperrors.Internal()
	}
	if restrictEmployeeID != "" && ot.EmployeeID != restrictEmployeeID {
		return nil, apperrors.Forbidden("You can only view your own overtime requests.")
	}
	res := toReqResp(*ot)
	approvals, err := s.repo.ListApprovalsByRequest(ctx, orgID, ot.ID)
	if err == nil {
		res.Approvals = toApprovalResps(approvals)
	}
	return &res, nil
}

func (s *svc) CreateRequest(ctx context.Context, orgID, actorEmployeeID string, req request.CreateOvertimeRequest) (*response.OvertimeRequestResponse, *apperrors.Error) {
	employeeID := strings.TrimSpace(req.EmployeeID)
	if employeeID == "" {
		employeeID = actorEmployeeID
	}
	if employeeID == "" {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "employeeId", Message: "employeeId is required."}})
	}

	ok, err := s.repo.ValidateEmployee(ctx, orgID, employeeID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if !ok {
		return nil, apperrors.NotFound("Employee not found in organization.")
	}

	cat, err := s.repo.FindCategoryByID(ctx, orgID, req.OvertimeCategoryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Overtime category not found.")
		}
		return nil, apperrors.Internal()
	}
	if cat.Status != "" && cat.Status != "ACTIVE" {
		return nil, apperrors.BadRequest("This overtime category is inactive.")
	}

	workDate, duration, appErr := validateOvertimeWindow(req.WorkDate, req.StartTime, req.EndTime, cat.MinMinutes, cat.MaxDailyMinutes)
	if appErr != nil {
		return nil, appErr
	}

	now := time.Now().UTC()
	ot := &models.OvertimeRequest{
		OrganizationID:     orgID,
		EmployeeID:         employeeID,
		OvertimeCategoryID: cat.ID,
		WorkDate:           workDate,
		StartTime:          strings.TrimSpace(req.StartTime),
		EndTime:            strings.TrimSpace(req.EndTime),
		RequestedMinutes:   duration,
		Reason:             strings.TrimSpace(req.Reason),
		RequestStatus:      "PENDING",
		RevisionCount:      0,
		CurrentStepOrder:   1,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if err := s.repo.CreateRequest(ctx, ot); err != nil {
		return nil, apperrors.Internal()
	}

	created, findErr := s.repo.FindRequestByID(ctx, orgID, ot.ID)
	if findErr != nil {
		res := toReqResp(*ot)
		res.CategoryCode = cat.Code
		res.CategoryName = cat.Name
		res.Multiplier = cat.RateMultiplier
		return &res, nil
	}
	res := toReqResp(*created)
	return &res, nil
}

// EditRejectedRequest enforces SRS ORG-FR-086 / EMP-FR-032 / AT-008:
// an overtime request can ONLY be edited and resubmitted when its status is REJECTED.
func (s *svc) EditRejectedRequest(ctx context.Context, orgID, id, restrictEmployeeID string, req request.EditOvertimeRequest) (*response.OvertimeRequestResponse, *apperrors.Error) {
	ot, err := s.repo.FindRequestByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Overtime request not found.")
		}
		return nil, apperrors.Internal()
	}
	if restrictEmployeeID != "" && ot.EmployeeID != restrictEmployeeID {
		return nil, apperrors.Forbidden("You can only edit your own overtime requests.")
	}
	if ot.RequestStatus != "REJECTED" {
		return nil, apperrors.Conflict("Only REJECTED overtime requests can be edited and resubmitted.")
	}

	categoryID := ot.OvertimeCategoryID
	if req.OvertimeCategoryID != nil && strings.TrimSpace(*req.OvertimeCategoryID) != "" {
		categoryID = strings.TrimSpace(*req.OvertimeCategoryID)
	}
	cat, err := s.repo.FindCategoryByID(ctx, orgID, categoryID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Overtime category not found.")
		}
		return nil, apperrors.Internal()
	}

	workDateStr := ot.WorkDate.Format("2006-01-02")
	if req.WorkDate != nil && strings.TrimSpace(*req.WorkDate) != "" {
		workDateStr = strings.TrimSpace(*req.WorkDate)
	}
	startStr := ot.StartTime
	if req.StartTime != nil && strings.TrimSpace(*req.StartTime) != "" {
		startStr = strings.TrimSpace(*req.StartTime)
	}
	endStr := ot.EndTime
	if req.EndTime != nil && strings.TrimSpace(*req.EndTime) != "" {
		endStr = strings.TrimSpace(*req.EndTime)
	}
	reason := ot.Reason
	if req.Reason != nil && strings.TrimSpace(*req.Reason) != "" {
		reason = strings.TrimSpace(*req.Reason)
	}

	workDate, duration, appErr := validateOvertimeWindow(workDateStr, startStr, endStr, cat.MinMinutes, cat.MaxDailyMinutes)
	if appErr != nil {
		return nil, appErr
	}

	ot.OvertimeCategoryID = cat.ID
	ot.WorkDate = workDate
	ot.StartTime = startStr
	ot.EndTime = endStr
	ot.RequestedMinutes = duration
	ot.Reason = reason
	ot.RequestStatus = "PENDING"
	ot.RevisionCount++
	ot.CurrentStepOrder = 1
	ot.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateRequest(ctx, ot); err != nil {
		if errors.Is(err, workflowcheck.ErrStateChanged) {
			return nil, apperrors.Conflict("Only REJECTED overtime requests can be edited and resubmitted.")
		}
		return nil, apperrors.Internal()
	}
	updated, err := s.repo.FindRequestByID(ctx, orgID, ot.ID)
	if err != nil {
		res := toReqResp(*ot)
		return &res, nil
	}
	res := toReqResp(*updated)
	return &res, nil
}

func (s *svc) CancelOwnRequest(ctx context.Context, orgID, id, employeeID string) (*response.OvertimeRequestResponse, *apperrors.Error) {
	ot, err := s.repo.FindRequestByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Overtime request not found.")
		}
		return nil, apperrors.Internal()
	}
	if ot.EmployeeID != employeeID {
		return nil, apperrors.Forbidden("You can only cancel your own overtime requests.")
	}
	if ot.RequestStatus != "PENDING" {
		return nil, apperrors.Conflict("Only PENDING overtime requests can be cancelled.")
	}
	if err := s.repo.CancelRequest(ctx, orgID, ot.ID); err != nil {
		if errors.Is(err, workflowcheck.ErrStateChanged) {
			return nil, apperrors.Conflict("Only PENDING overtime requests can be cancelled.")
		}
		return nil, apperrors.Internal()
	}
	ot.RequestStatus = "CANCELLED"
	res := toReqResp(*ot)
	return &res, nil
}

func (s *svc) ReviewRequest(ctx context.Context, orgID, id, actorAccountID string, req request.ReviewOvertimeRequest) (*response.OvertimeRequestResponse, *apperrors.Error) {
	decision := strings.ToUpper(strings.TrimSpace(req.Decision))
	if decision != "APPROVED" && decision != "REJECTED" {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "decision", Message: "decision must be APPROVED or REJECTED."}})
	}

	ot, err := s.repo.FindRequestByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Overtime request not found.")
		}
		return nil, apperrors.Internal()
	}
	if ot.RequestStatus != "PENDING" {
		return nil, apperrors.Conflict("Only PENDING overtime requests can be reviewed.")
	}

	totalSteps := 1
	var workflowID string
	if cat, catErr := s.repo.FindCategoryByID(ctx, orgID, ot.OvertimeCategoryID); catErr == nil && cat != nil && cat.ApprovalWorkflowID != nil && *cat.ApprovalWorkflowID != "" {
		workflowID = *cat.ApprovalWorkflowID
		if steps, sErr := s.repo.GetWorkflowStepCount(ctx, orgID, workflowID); sErr == nil && steps > 0 {
			totalSteps = steps
		}
	}

	currentStep := ot.CurrentStepOrder
	if currentStep <= 0 {
		currentStep = 1
	}

	if workflowID != "" {
		allowed, requiredRole, stepErr := s.repo.CanActorApproveStep(ctx, orgID, workflowID, actorAccountID, currentStep)
		if stepErr != nil {
			return nil, apperrors.Internal()
		}
		if !allowed {
			return nil, workflowcheck.ForbiddenStepError(currentStep, requiredRole)
		}
	}

	var actorPtr *string
	if actorAccountID != "" {
		actorPtr = &actorAccountID
	}
	now := time.Now().UTC()
	approval := &models.OvertimeApproval{
		OrganizationID:    orgID,
		OvertimeRequestID: ot.ID,
		ApproverAccountID: actorPtr,
		ApprovalLevel:     currentStep,
		Decision:          decision,
		Remarks:           req.Remarks,
		DecidedAt:         now,
	}

	var entry *models.OvertimeEntry
	if decision == "APPROVED" {
		if currentStep < totalSteps {
			// Advance to next approval step; keep PENDING until final step approves.
			ot.CurrentStepOrder = currentStep + 1
			ot.RequestStatus = "PENDING"
		} else {
			ot.RequestStatus = "APPROVED"
			mult := ot.Multiplier
			if mult <= 0 {
				mult = 1.5
			}
			reqID := ot.ID
			entry = &models.OvertimeEntry{
				OrganizationID:     orgID,
				OvertimeRequestID:  &reqID,
				EmployeeID:         ot.EmployeeID,
				OvertimeCategoryID: ot.OvertimeCategoryID,
				WorkDate:           ot.WorkDate,
				ApprovedMinutes:    ot.RequestedMinutes,
				Multiplier:         mult,
				Source:             "REQUEST",
				Remarks:            req.Remarks,
				CreatedAt:          now,
			}
		}
	} else {
		ot.RequestStatus = "REJECTED"
	}

	if err := s.repo.ReviewRequestTx(ctx, orgID, ot, approval, entry); err != nil {
		if errors.Is(err, workflowcheck.ErrStateChanged) {
			return nil, apperrors.Conflict("This overtime request was changed by someone else. Reload it and try again.")
		}
		return nil, apperrors.Internal()
	}
	res := toReqResp(*ot)
	res.DecisionNotes = req.Remarks
	if approvals, aErr := s.repo.ListApprovalsByRequest(ctx, orgID, ot.ID); aErr == nil {
		res.Approvals = toApprovalResps(approvals)
	}
	return &res, nil
}

func (s *svc) ListEntries(ctx context.Context, orgID string, q request.ListOvertimeEntriesQuery) ([]response.OvertimeEntryResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListEntries(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.OvertimeEntryResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toEntryResp(r))
	}
	return out, total, nil
}

// CreateManualEntry supports SRS ORG-FR-084 (HR manual overtime record entry).
func (s *svc) CreateManualEntry(ctx context.Context, orgID string, req request.CreateManualOvertimeEntryRequest) (*response.OvertimeEntryResponse, *apperrors.Error) {
	ok, err := s.repo.ValidateEmployee(ctx, orgID, strings.TrimSpace(req.EmployeeID))
	if err != nil {
		return nil, apperrors.Internal()
	}
	if !ok {
		return nil, apperrors.NotFound("Employee not found in organization.")
	}
	cat, err := s.repo.FindCategoryByID(ctx, orgID, strings.TrimSpace(req.OvertimeCategoryID))
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Overtime category not found.")
		}
		return nil, apperrors.Internal()
	}
	workDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.WorkDate))
	if err != nil {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "workDate", Message: "workDate must be YYYY-MM-DD."}})
	}
	mult := cat.RateMultiplier
	if req.Multiplier != nil {
		mult = *req.Multiplier
	}
	if mult <= 0 {
		mult = 1.5
	}
	entry := &models.OvertimeEntry{
		OrganizationID:     orgID,
		OvertimeRequestID:  nil,
		EmployeeID:         strings.TrimSpace(req.EmployeeID),
		OvertimeCategoryID: cat.ID,
		WorkDate:           workDate,
		ApprovedMinutes:    req.ApprovedMinutes,
		Multiplier:         mult,
		Source:             "MANUAL",
		Remarks:            req.Remarks,
		CreatedAt:          time.Now().UTC(),
		CategoryCode:       cat.Code,
		CategoryName:       cat.Name,
	}
	if err := s.repo.CreateEntry(ctx, entry); err != nil {
		return nil, apperrors.Internal()
	}
	res := toEntryResp(*entry)
	return &res, nil
}

func validateOvertimeWindow(workDateStr, startTime, endTime string, minMinutes, maxDailyMinutes int) (time.Time, int, *apperrors.Error) {
	workDate, err := time.Parse("2006-01-02", strings.TrimSpace(workDateStr))
	if err != nil {
		return time.Time{}, 0, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "workDate", Message: "workDate must be YYYY-MM-DD."}})
	}
	startMins, okStart := parseClockMinutes(startTime)
	endMins, okEnd := parseClockMinutes(endTime)
	if !okStart || !okEnd {
		return time.Time{}, 0, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "startTime", Message: "startTime and endTime must use HH:MM format."}})
	}
	duration := endMins - startMins
	if duration <= 0 {
		duration += 24 * 60
	}
	if duration < minMinutes {
		return time.Time{}, 0, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "endTime", Message: "Overtime duration is below the category minimum."}})
	}
	if maxDailyMinutes > 0 && duration > maxDailyMinutes {
		return time.Time{}, 0, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "endTime", Message: "Overtime duration exceeds the daily category maximum."}})
	}
	return workDate, duration, nil
}

func parseClockMinutes(s string) (int, bool) {
	m := hhmmRegex.FindStringSubmatch(strings.TrimSpace(s))
	if len(m) != 3 {
		return 0, false
	}
	hh, _ := strconv.Atoi(m[1])
	mm, _ := strconv.Atoi(m[2])
	return hh*60 + mm, true
}

func toCategoryResp(m repository.CategoryWithRule) response.OvertimeCategoryResponse {
	return response.OvertimeCategoryResponse{
		ID:                  m.ID,
		OrganizationID:      m.OrganizationID,
		Code:                m.Code,
		Name:                m.Name,
		Description:         m.Description,
		RateMultiplier:      m.RateMultiplier,
		MinMinutes:          m.MinMinutes,
		MaxDailyMinutes:     m.MaxDailyMinutes,
		RequiresPreApproval: m.RequiresPreApproval,
		ApprovalWorkflowID:  m.ApprovalWorkflowID,
		RuleName:            m.RuleName,
		CalculationType:     m.CalculationType,
		RuleConfig:          m.RuleConfig,
		Status:              m.Status,
		CreatedAt:           m.CreatedAt,
	}
}

func toRuleResp(m models.OvertimeRule) response.OvertimeRuleResponse {
	return response.OvertimeRuleResponse{
		ID:                  m.ID,
		OrganizationID:      m.OrganizationID,
		OvertimeCategoryID:  m.OvertimeCategoryID,
		CategoryCode:        m.CategoryCode,
		CategoryName:        m.CategoryName,
		ApprovalWorkflowID:  m.ApprovalWorkflowID,
		RuleName:            m.RuleName,
		CalculationType:     m.CalculationType,
		RuleConfig:          m.RuleConfig,
		IsActive:            m.IsActive,
		MinMinutes:          m.MinMinutes,
		MaxDailyMinutes:     m.MaxDailyMinutes,
		RequiresPreApproval: m.RequiresPreApproval,
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt,
	}
}

func toApprovalResps(items []models.OvertimeApproval) []response.OvertimeApprovalResponse {
	out := make([]response.OvertimeApprovalResponse, 0, len(items))
	for _, a := range items {
		out = append(out, response.OvertimeApprovalResponse{
			ID:                a.ID,
			ApproverAccountID: a.ApproverAccountID,
			ApproverName:      a.ApproverName,
			ApprovalLevel:     a.ApprovalLevel,
			Decision:          a.Decision,
			Remarks:           a.Remarks,
			DecidedAt:         a.DecidedAt,
		})
	}
	return out
}

func toReqResp(m models.OvertimeRequest) response.OvertimeRequestResponse {
	step := m.CurrentStepOrder
	if step <= 0 {
		step = 1
	}
	return response.OvertimeRequestResponse{
		ID:                 m.ID,
		OrganizationID:     m.OrganizationID,
		EmployeeID:         m.EmployeeID,
		EmployeeCode:       m.EmployeeCode,
		EmployeeName:       m.EmployeeName,
		OvertimeCategoryID: m.OvertimeCategoryID,
		CategoryCode:       m.CategoryCode,
		CategoryName:       m.CategoryName,
		Multiplier:         m.Multiplier,
		WorkDate:           m.WorkDate.Format("2006-01-02"),
		StartTime:          m.StartTime,
		EndTime:            m.EndTime,
		RequestedMinutes:   m.RequestedMinutes,
		Reason:             m.Reason,
		RequestStatus:      m.RequestStatus,
		RevisionCount:      m.RevisionCount,
		CurrentStepOrder:   step,
		DecisionNotes:      m.DecisionNotes,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}
}

func toEntryResp(r models.OvertimeEntry) response.OvertimeEntryResponse {
	src := r.Source
	if src == "" {
		src = "REQUEST"
	}
	return response.OvertimeEntryResponse{
		ID:                 r.ID,
		OvertimeRequestID:  r.OvertimeRequestID,
		EmployeeID:         r.EmployeeID,
		EmployeeCode:       r.EmployeeCode,
		EmployeeName:       r.EmployeeName,
		OvertimeCategoryID: r.OvertimeCategoryID,
		CategoryCode:       r.CategoryCode,
		CategoryName:       r.CategoryName,
		WorkDate:           r.WorkDate.Format("2006-01-02"),
		ApprovedMinutes:    r.ApprovedMinutes,
		Hours:              math.Round((float64(r.ApprovedMinutes)/60.0)*100) / 100,
		Multiplier:         r.Multiplier,
		Source:             src,
		Remarks:            r.Remarks,
		CreatedAt:          r.CreatedAt,
	}
}
