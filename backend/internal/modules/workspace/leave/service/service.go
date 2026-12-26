package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/leave/models"
	"hrgo/backend/internal/modules/workspace/leave/repository"
	"hrgo/backend/internal/modules/workspace/leave/request"
	"hrgo/backend/internal/modules/workspace/leave/response"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/internal/shared/workflowcheck"
)

type Service interface {
	ListTypes(ctx context.Context, orgID string, q request.ListLeaveTypesQuery, activeOnly bool) ([]response.LeaveTypeResponse, int64, *apperrors.Error)
	CreateType(ctx context.Context, orgID string, req request.CreateLeaveTypeRequest) (*response.LeaveTypeResponse, *apperrors.Error)
	SeedDefaultTypes(ctx context.Context, orgID string) (*response.SeedLeaveTypesResponse, *apperrors.Error)
	UpdateType(ctx context.Context, orgID, id string, req request.UpdateLeaveTypeRequest) (*response.LeaveTypeResponse, *apperrors.Error)
	DeleteType(ctx context.Context, orgID, id string) *apperrors.Error

	ListRules(ctx context.Context, orgID string, q request.ListLeaveRulesQuery) ([]response.LeaveRuleResponse, int64, *apperrors.Error)
	UpdateRule(ctx context.Context, orgID, leaveTypeID string, req request.UpdateLeaveRuleRequest) (*response.LeaveRuleResponse, *apperrors.Error)

	ListBalances(ctx context.Context, orgID string, q request.ListLeaveBalancesQuery, ensureSelf bool) ([]response.LeaveBalanceResponse, int64, *apperrors.Error)
	AllocateBalances(ctx context.Context, orgID string, req request.AllocateLeaveBalancesRequest) (*response.AllocateBalancesResponse, *apperrors.Error)
	AdjustBalance(ctx context.Context, orgID, actorAccountID string, req request.AdjustLeaveBalanceRequest) (*response.LeaveBalanceResponse, *apperrors.Error)
	ListAdjustments(ctx context.Context, orgID string, q request.ListLeaveAdjustmentsQuery) ([]response.LeaveAdjustmentResponse, int64, *apperrors.Error)

	ListRequests(ctx context.Context, orgID string, q request.ListLeaveRequestsQuery) ([]response.LeaveRequestResponse, int64, *apperrors.Error)
	GetRequestByID(ctx context.Context, orgID, id string) (*response.LeaveRequestResponse, *apperrors.Error)
	GetOwnRequestByID(ctx context.Context, orgID, id, employeeID string) (*response.LeaveRequestResponse, *apperrors.Error)
	CreateRequest(ctx context.Context, orgID, actorEmployeeID string, req request.CreateLeaveRequest) (*response.LeaveRequestResponse, *apperrors.Error)
	CreateManualRequest(ctx context.Context, orgID, actorAccountID string, req request.CreateManualLeaveRequest) (*response.LeaveRequestResponse, *apperrors.Error)
	EditRejectedRequest(ctx context.Context, orgID, id, actorEmployeeID string, enforceOwner bool, req request.EditLeaveRequest) (*response.LeaveRequestResponse, *apperrors.Error)
	ReviewRequest(ctx context.Context, orgID, id, actorAccountID string, req request.ReviewLeaveRequest) (*response.LeaveRequestResponse, *apperrors.Error)
	CancelOwnRequest(ctx context.Context, orgID, id, employeeID string) (*response.LeaveRequestResponse, *apperrors.Error)
}

type svc struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &svc{repo: repo}
}

func (s *svc) ListTypes(ctx context.Context, orgID string, q request.ListLeaveTypesQuery, activeOnly bool) ([]response.LeaveTypeResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListLeaveTypes(ctx, orgID, q, activeOnly)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.LeaveTypeResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toTypeResp(r))
	}
	return out, total, nil
}

func (s *svc) CreateType(ctx context.Context, orgID string, req request.CreateLeaveTypeRequest) (*response.LeaveTypeResponse, *apperrors.Error) {
	if req.ApprovalWorkflowID != nil && strings.TrimSpace(*req.ApprovalWorkflowID) != "" {
		ok, err := s.repo.ValidateWorkflow(ctx, orgID, strings.TrimSpace(*req.ApprovalWorkflowID))
		if err != nil {
			return nil, apperrors.Internal()
		}
		if !ok {
			return nil, apperrors.NotFound("Approval workflow not found in organization.")
		}
	}

	isPaid := true
	if req.IsPaid != nil {
		isPaid = *req.IsPaid
	}
	requiresBalance := true
	if req.RequiresBalance != nil {
		requiresBalance = *req.RequiresBalance
	}
	allowHalfDay := true
	if req.AllowHalfDay != nil {
		allowHalfDay = *req.AllowHalfDay
	}
	accrualType := strings.ToUpper(strings.TrimSpace(req.AccrualType))
	if accrualType == "" {
		accrualType = "ANNUAL_UPFRONT"
	}
	ruleConfig := json.RawMessage(`{}`)
	if req.RuleConfig != nil && len(*req.RuleConfig) > 0 {
		ruleConfig = *req.RuleConfig
	}

	entitlement := req.AnnualAllowance
	now := time.Now().UTC()
	lt := &models.LeaveType{
		OrganizationID:  orgID,
		Code:            strings.ToUpper(strings.TrimSpace(req.Code)),
		Name:            strings.TrimSpace(req.Name),
		Description:     req.Description,
		IsPaid:          isPaid,
		RequiresBalance: requiresBalance,
		AnnualAllowance: req.AnnualAllowance,
		Status:          "ACTIVE",
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	rule := &models.LeaveRule{
		ApprovalWorkflowID: req.ApprovalWorkflowID,
		RuleName:           req.RuleName,
		Entitlement:        &entitlement,
		AccrualType:        accrualType,
		RuleConfig:         ruleConfig,
		MinNoticeDays:      req.MinNoticeDays,
		MaxConsecutiveDays: req.MaxConsecutiveDays,
		AllowHalfDay:       allowHalfDay,
		CarryOverLimit:     req.CarryOverLimit,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if err := s.repo.CreateLeaveTypeWithRule(ctx, lt, rule); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, apperrors.Conflict("A leave type with this code already exists.")
		}
		return nil, apperrors.Internal()
	}

	res := toTypeResp(*lt)
	return &res, nil
}

func (s *svc) UpdateType(ctx context.Context, orgID, id string, req request.UpdateLeaveTypeRequest) (*response.LeaveTypeResponse, *apperrors.Error) {
	lt, err := s.repo.FindLeaveTypeByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave type not found.")
		}
		return nil, apperrors.Internal()
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		lt.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		lt.Description = req.Description
	}
	if req.IsPaid != nil {
		lt.IsPaid = *req.IsPaid
	}
	if req.RequiresBalance != nil {
		lt.RequiresBalance = *req.RequiresBalance
	}
	if req.AnnualAllowance != nil && *req.AnnualAllowance >= 0 {
		lt.AnnualAllowance = *req.AnnualAllowance
	}
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		nextStatus := strings.ToUpper(strings.TrimSpace(*req.Status))
		if nextStatus != "ACTIVE" && nextStatus != "INACTIVE" {
			return nil, apperrors.BadRequest("Status must be ACTIVE or INACTIVE.")
		}
		lt.Status = nextStatus
	}
	lt.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateLeaveType(ctx, lt); err != nil {
		return nil, apperrors.Internal()
	}
	res := toTypeResp(*lt)
	return &res, nil
}

func (s *svc) SeedDefaultTypes(ctx context.Context, orgID string) (*response.SeedLeaveTypesResponse, *apperrors.Error) {
	created, err := s.repo.SeedDefaultLeaveTypes(ctx, orgID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	return &response.SeedLeaveTypesResponse{CreatedCount: created}, nil
}

func (s *svc) DeleteType(ctx context.Context, orgID, id string) *apperrors.Error {
	if err := s.repo.SoftDeleteLeaveType(ctx, orgID, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("Leave type not found.")
		}
		return apperrors.Internal()
	}
	return nil
}

func (s *svc) ListRules(ctx context.Context, orgID string, q request.ListLeaveRulesQuery) ([]response.LeaveRuleResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListLeaveRules(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.LeaveRuleResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toRuleResp(r))
	}
	return out, total, nil
}

func (s *svc) UpdateRule(ctx context.Context, orgID, leaveTypeID string, req request.UpdateLeaveRuleRequest) (*response.LeaveRuleResponse, *apperrors.Error) {
	lt, err := s.repo.FindLeaveTypeByID(ctx, orgID, leaveTypeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave type not found.")
		}
		return nil, apperrors.Internal()
	}
	if req.ApprovalWorkflowID != nil && strings.TrimSpace(*req.ApprovalWorkflowID) != "" {
		ok, wfErr := s.repo.ValidateWorkflow(ctx, orgID, strings.TrimSpace(*req.ApprovalWorkflowID))
		if wfErr != nil {
			return nil, apperrors.Internal()
		}
		if !ok {
			return nil, apperrors.NotFound("Approval workflow not found in organization.")
		}
	}

	now := time.Now().UTC()
	rule, err := s.repo.FindLeaveRuleByType(ctx, lt.ID)
	if err != nil {
		if err != gorm.ErrRecordNotFound {
			return nil, apperrors.Internal()
		}
		ent := lt.AnnualAllowance
		rule = &models.LeaveRule{
			OrganizationID: orgID,
			LeaveTypeID:    lt.ID,
			Entitlement:    &ent,
			AccrualType:    "ANNUAL_UPFRONT",
			RuleConfig:     json.RawMessage(`{}`),
			AllowHalfDay:   true,
			CreatedAt:      now,
			UpdatedAt:      now,
			LeaveTypeCode:  lt.Code,
			LeaveTypeName:  lt.Name,
		}
	}

	if req.ApprovalWorkflowID != nil {
		if strings.TrimSpace(*req.ApprovalWorkflowID) == "" {
			rule.ApprovalWorkflowID = nil
		} else {
			v := strings.TrimSpace(*req.ApprovalWorkflowID)
			rule.ApprovalWorkflowID = &v
		}
	}
	if req.RuleName != nil {
		rule.RuleName = req.RuleName
	}
	if req.Entitlement != nil && *req.Entitlement >= 0 {
		rule.Entitlement = req.Entitlement
	}
	if req.AccrualType != nil && strings.TrimSpace(*req.AccrualType) != "" {
		rule.AccrualType = strings.ToUpper(strings.TrimSpace(*req.AccrualType))
	}
	if req.RuleConfig != nil && len(*req.RuleConfig) > 0 {
		rule.RuleConfig = *req.RuleConfig
	}
	if req.MinNoticeDays != nil && *req.MinNoticeDays >= 0 {
		rule.MinNoticeDays = *req.MinNoticeDays
	}
	if req.MaxConsecutiveDays != nil {
		rule.MaxConsecutiveDays = req.MaxConsecutiveDays
	}
	if req.AllowHalfDay != nil {
		rule.AllowHalfDay = *req.AllowHalfDay
	}
	if req.CarryOverLimit != nil && *req.CarryOverLimit >= 0 {
		rule.CarryOverLimit = *req.CarryOverLimit
	}
	rule.UpdatedAt = now

	if err := s.repo.UpsertLeaveRule(ctx, rule); err != nil {
		return nil, apperrors.Internal()
	}
	rule.LeaveTypeCode = lt.Code
	rule.LeaveTypeName = lt.Name
	res := toRuleResp(*rule)
	return &res, nil
}

func (s *svc) ListBalances(ctx context.Context, orgID string, q request.ListLeaveBalancesQuery, ensureSelf bool) ([]response.LeaveBalanceResponse, int64, *apperrors.Error) {
	if q.Year <= 0 {
		q.Year = time.Now().UTC().Year()
	}
	if ensureSelf && q.EmployeeID != "" {
		ok, err := s.repo.ValidateEmployee(ctx, orgID, q.EmployeeID)
		if err != nil {
			return nil, 0, apperrors.Internal()
		}
		if !ok {
			return nil, 0, apperrors.NotFound("Employee not found in organization.")
		}
		if err := s.repo.EnsureEmployeeBalancesForYear(ctx, orgID, q.EmployeeID, q.Year); err != nil {
			return nil, 0, apperrors.Internal()
		}
	}
	rows, total, err := s.repo.ListBalances(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.LeaveBalanceResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toBalanceResp(r))
	}
	return out, total, nil
}

func (s *svc) AllocateBalances(ctx context.Context, orgID string, req request.AllocateLeaveBalancesRequest) (*response.AllocateBalancesResponse, *apperrors.Error) {
	if req.EmployeeID != nil && strings.TrimSpace(*req.EmployeeID) != "" {
		ok, err := s.repo.ValidateEmployee(ctx, orgID, strings.TrimSpace(*req.EmployeeID))
		if err != nil {
			return nil, apperrors.Internal()
		}
		if !ok {
			return nil, apperrors.NotFound("Employee not found in organization.")
		}
	}
	if req.LeaveTypeID != nil && strings.TrimSpace(*req.LeaveTypeID) != "" {
		if _, err := s.repo.FindLeaveTypeByID(ctx, orgID, strings.TrimSpace(*req.LeaveTypeID)); err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, apperrors.NotFound("Leave type not found in organization.")
			}
			return nil, apperrors.Internal()
		}
	}
	if req.AllocatedDays != nil && *req.AllocatedDays < 0 {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "allocatedDays", Message: "allocatedDays cannot be negative."}})
	}

	processed, affected, err := s.repo.AllocateBalancesForYear(ctx, orgID, req.BalanceYear, req.EmployeeID, req.LeaveTypeID, req.AllocatedDays)
	if err != nil {
		return nil, apperrors.Internal()
	}
	return &response.AllocateBalancesResponse{
		BalanceYear:        req.BalanceYear,
		ProcessedEmployees: processed,
		RecordsAffected:    affected,
	}, nil
}

func (s *svc) AdjustBalance(ctx context.Context, orgID, actorAccountID string, req request.AdjustLeaveBalanceRequest) (*response.LeaveBalanceResponse, *apperrors.Error) {
	ok, err := s.repo.ValidateEmployee(ctx, orgID, req.EmployeeID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if !ok {
		return nil, apperrors.NotFound("Employee not found in organization.")
	}
	if _, err := s.repo.FindLeaveTypeByID(ctx, orgID, req.LeaveTypeID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave type not found in organization.")
		}
		return nil, apperrors.Internal()
	}
	var actorPtr *string
	if actorAccountID != "" {
		actorPtr = &actorAccountID
	}
	bal, err := s.repo.ApplyBalanceAdjustment(ctx, orgID, req.EmployeeID, req.LeaveTypeID, req.BalanceYear, req.AdjustmentDays, strings.TrimSpace(req.Reason), actorPtr)
	if err != nil {
		return nil, apperrors.Internal()
	}
	res := toBalanceResp(*bal)
	return &res, nil
}

func (s *svc) ListAdjustments(ctx context.Context, orgID string, q request.ListLeaveAdjustmentsQuery) ([]response.LeaveAdjustmentResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListAdjustments(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.LeaveAdjustmentResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toAdjustmentResp(r))
	}
	return out, total, nil
}

func (s *svc) ListRequests(ctx context.Context, orgID string, q request.ListLeaveRequestsQuery) ([]response.LeaveRequestResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListRequests(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.LeaveRequestResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toReqResp(r))
	}
	return out, total, nil
}

func (s *svc) GetRequestByID(ctx context.Context, orgID, id string) (*response.LeaveRequestResponse, *apperrors.Error) {
	lr, err := s.repo.FindRequestByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave request not found.")
		}
		return nil, apperrors.Internal()
	}
	approvals, err := s.repo.ListRequestApprovals(ctx, orgID, lr.ID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	res := toReqResp(*lr)
	res.Approvals = toApprovalResps(approvals)
	return &res, nil
}

func (s *svc) GetOwnRequestByID(ctx context.Context, orgID, id, employeeID string) (*response.LeaveRequestResponse, *apperrors.Error) {
	res, appErr := s.GetRequestByID(ctx, orgID, id)
	if appErr != nil {
		return nil, appErr
	}
	if res.EmployeeID != employeeID {
		return nil, apperrors.Forbidden("You can only view your own leave requests.")
	}
	return res, nil
}

func (s *svc) CreateRequest(ctx context.Context, orgID, actorEmployeeID string, req request.CreateLeaveRequest) (*response.LeaveRequestResponse, *apperrors.Error) {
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

	lt, err := s.repo.FindLeaveTypeByID(ctx, orgID, req.LeaveTypeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave type not found.")
		}
		return nil, apperrors.Internal()
	}
	if lt.Status != "ACTIVE" {
		return nil, apperrors.BadRequest("This leave type is inactive.")
	}

	startDate, endDate, totalDays, appErr := s.validateDatesAndRules(ctx, lt.ID, req.StartDate, req.EndDate, req.IsHalfDay)
	if appErr != nil {
		return nil, appErr
	}

	var reserveBalanceID *string
	if lt.RequiresBalance {
		if err := s.repo.EnsureEmployeeBalancesForYear(ctx, orgID, employeeID, startDate.Year()); err != nil {
			return nil, apperrors.Internal()
		}
		bal, bErr := s.repo.FindBalance(ctx, orgID, employeeID, lt.ID, startDate.Year())
		if bErr != nil {
			return nil, apperrors.Internal()
		}
		if bal.RemainingDays < totalDays {
			return nil, apperrors.Conflict("Insufficient remaining leave balance for this request.")
		}
		reserveBalanceID = &bal.ID
	}

	now := time.Now().UTC()
	lr := &models.LeaveRequest{
		OrganizationID:   orgID,
		EmployeeID:       employeeID,
		LeaveTypeID:      lt.ID,
		StartDate:        startDate,
		EndDate:          endDate,
		IsHalfDay:        req.IsHalfDay,
		RequestedDays:    totalDays,
		Reason:           strings.TrimSpace(req.Reason),
		RequestStatus:    "PENDING",
		RevisionCount:    0,
		CurrentStepOrder: 1,
		Source:           "SELF_SERVICE",
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.repo.CreateRequestWithReserve(ctx, lr, reserveBalanceID); err != nil {
		return nil, apperrors.Internal()
	}
	created, err := s.repo.FindRequestByID(ctx, orgID, lr.ID)
	if err != nil {
		res := toReqResp(*lr)
		res.LeaveTypeName = lt.Name
		res.LeaveTypeCode = lt.Code
		return &res, nil
	}
	res := toReqResp(*created)
	return &res, nil
}

// CreateManualRequest supports ORG-FR-092: HR creates an approved leave record directly and updates balance.
func (s *svc) CreateManualRequest(ctx context.Context, orgID, actorAccountID string, req request.CreateManualLeaveRequest) (*response.LeaveRequestResponse, *apperrors.Error) {
	ok, err := s.repo.ValidateEmployee(ctx, orgID, req.EmployeeID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if !ok {
		return nil, apperrors.NotFound("Employee not found in organization.")
	}

	lt, err := s.repo.FindLeaveTypeByID(ctx, orgID, req.LeaveTypeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave type not found.")
		}
		return nil, apperrors.Internal()
	}

	startDate, endDate, totalDays, appErr := s.validateDatesAndRules(ctx, lt.ID, req.StartDate, req.EndDate, req.IsHalfDay)
	if appErr != nil {
		return nil, appErr
	}

	if lt.RequiresBalance {
		if err := s.repo.EnsureEmployeeBalancesForYear(ctx, orgID, req.EmployeeID, startDate.Year()); err != nil {
			return nil, apperrors.Internal()
		}
		bal, bErr := s.repo.FindBalance(ctx, orgID, req.EmployeeID, lt.ID, startDate.Year())
		if bErr != nil {
			return nil, apperrors.Internal()
		}
		if bal.RemainingDays < totalDays {
			return nil, apperrors.Conflict("Insufficient remaining leave balance for this manual entry.")
		}
	}

	now := time.Now().UTC()
	lr := &models.LeaveRequest{
		OrganizationID:   orgID,
		EmployeeID:       req.EmployeeID,
		LeaveTypeID:      lt.ID,
		StartDate:        startDate,
		EndDate:          endDate,
		IsHalfDay:        req.IsHalfDay,
		RequestedDays:    totalDays,
		Reason:           strings.TrimSpace(req.Reason),
		RequestStatus:    "APPROVED",
		RevisionCount:    0,
		CurrentStepOrder: 1,
		Source:           "HR_MANUAL",
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	var actorPtr *string
	if actorAccountID != "" {
		actorPtr = &actorAccountID
	}
	approval := &models.LeaveApproval{
		OrganizationID:    orgID,
		ApproverAccountID: actorPtr,
		ApprovalLevel:     1,
		Decision:          "APPROVED",
		Remarks:           req.Remarks,
		DecidedAt:         now,
	}

	if err := s.repo.CreateManualApprovedRequestTx(ctx, orgID, lr, approval, startDate.Year(), lt.RequiresBalance); err != nil {
		return nil, apperrors.Internal()
	}

	created, err := s.repo.FindRequestByID(ctx, orgID, lr.ID)
	if err != nil {
		res := toReqResp(*lr)
		res.LeaveTypeName = lt.Name
		res.LeaveTypeCode = lt.Code
		res.DecisionNotes = req.Remarks
		return &res, nil
	}
	res := toReqResp(*created)
	return &res, nil
}

// EditRejectedRequest enforces SRS ORG-FR-096 / EMP-FR-043 / AT-010:
// Only REJECTED leave requests can be edited and resubmitted.
func (s *svc) EditRejectedRequest(ctx context.Context, orgID, id, actorEmployeeID string, enforceOwner bool, req request.EditLeaveRequest) (*response.LeaveRequestResponse, *apperrors.Error) {
	lr, err := s.repo.FindRequestByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave request not found.")
		}
		return nil, apperrors.Internal()
	}
	if enforceOwner && lr.EmployeeID != actorEmployeeID {
		return nil, apperrors.Forbidden("You can only edit your own leave requests.")
	}
	if lr.RequestStatus != "REJECTED" {
		return nil, apperrors.Conflict("Only REJECTED leave requests can be edited and resubmitted.")
	}

	leaveTypeID := lr.LeaveTypeID
	if req.LeaveTypeID != nil && strings.TrimSpace(*req.LeaveTypeID) != "" {
		leaveTypeID = strings.TrimSpace(*req.LeaveTypeID)
	}
	lt, err := s.repo.FindLeaveTypeByID(ctx, orgID, leaveTypeID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave type not found.")
		}
		return nil, apperrors.Internal()
	}
	if lt.Status != "ACTIVE" {
		return nil, apperrors.BadRequest("This leave type is inactive.")
	}

	startDate, endDate, totalDays, appErr := s.validateDatesAndRules(ctx, lt.ID, req.StartDate, req.EndDate, req.IsHalfDay)
	if appErr != nil {
		return nil, appErr
	}

	var reserveBalanceID *string
	if lt.RequiresBalance {
		if err := s.repo.EnsureEmployeeBalancesForYear(ctx, orgID, lr.EmployeeID, startDate.Year()); err != nil {
			return nil, apperrors.Internal()
		}
		bal, bErr := s.repo.FindBalance(ctx, orgID, lr.EmployeeID, lt.ID, startDate.Year())
		if bErr != nil {
			return nil, apperrors.Internal()
		}
		if bal.RemainingDays < totalDays {
			return nil, apperrors.Conflict("Insufficient remaining leave balance for this resubmission.")
		}
		reserveBalanceID = &bal.ID
	}

	lr.LeaveTypeID = lt.ID
	lr.StartDate = startDate
	lr.EndDate = endDate
	lr.IsHalfDay = req.IsHalfDay
	lr.RequestedDays = totalDays
	lr.Reason = strings.TrimSpace(req.Reason)
	lr.RequestStatus = "PENDING"
	lr.RevisionCount++
	lr.CurrentStepOrder = 1
	lr.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateRejectedRequestTx(ctx, orgID, lr, reserveBalanceID); err != nil {
		if errors.Is(err, workflowcheck.ErrStateChanged) {
			return nil, apperrors.Conflict("Only REJECTED leave requests can be edited and resubmitted.")
		}
		return nil, apperrors.Internal()
	}

	updated, err := s.repo.FindRequestByID(ctx, orgID, lr.ID)
	if err != nil {
		res := toReqResp(*lr)
		res.LeaveTypeCode = lt.Code
		res.LeaveTypeName = lt.Name
		return &res, nil
	}
	res := toReqResp(*updated)
	return &res, nil
}

func (s *svc) ReviewRequest(ctx context.Context, orgID, id, actorAccountID string, req request.ReviewLeaveRequest) (*response.LeaveRequestResponse, *apperrors.Error) {
	decision := strings.ToUpper(strings.TrimSpace(req.Decision))
	if decision != "APPROVED" && decision != "REJECTED" {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "decision", Message: "decision must be APPROVED or REJECTED."}})
	}

	lr, err := s.repo.FindRequestByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave request not found.")
		}
		return nil, apperrors.Internal()
	}
	if lr.RequestStatus != "PENDING" {
		return nil, apperrors.Conflict("Only PENDING leave requests can be reviewed.")
	}

	lt, err := s.repo.FindLeaveTypeByID(ctx, orgID, lr.LeaveTypeID)
	requiresBalance := err == nil && lt != nil && lt.RequiresBalance

	totalSteps := 1
	var workflowID string
	if rule, rErr := s.repo.FindLeaveRuleByType(ctx, lr.LeaveTypeID); rErr == nil && rule != nil && rule.ApprovalWorkflowID != nil && *rule.ApprovalWorkflowID != "" {
		workflowID = *rule.ApprovalWorkflowID
		if count, cErr := s.repo.WorkflowStepCount(ctx, orgID, workflowID); cErr == nil && count > 1 {
			totalSteps = count
		}
	}

	currentLevel := lr.CurrentStepOrder
	if currentLevel <= 0 {
		currentLevel = 1
	}

	if workflowID != "" {
		allowed, requiredRole, stepErr := s.repo.CanActorApproveStep(ctx, orgID, workflowID, actorAccountID, currentLevel)
		if stepErr != nil {
			return nil, apperrors.Internal()
		}
		if !allowed {
			return nil, workflowcheck.ForbiddenStepError(currentLevel, requiredRole)
		}
	}

	if decision == "APPROVED" && currentLevel < totalSteps {
		lr.CurrentStepOrder = currentLevel + 1
		lr.RequestStatus = "PENDING"
	} else {
		lr.RequestStatus = decision
	}

	var actorPtr *string
	if actorAccountID != "" {
		actorPtr = &actorAccountID
	}
	approval := &models.LeaveApproval{
		OrganizationID:    orgID,
		LeaveRequestID:    lr.ID,
		ApproverAccountID: actorPtr,
		ApprovalLevel:     currentLevel,
		Decision:          decision,
		Remarks:           req.Remarks,
		DecidedAt:         time.Now().UTC(),
	}
	if err := s.repo.ReviewRequestTx(ctx, orgID, lr, approval, lr.StartDate.Year(), requiresBalance); err != nil {
		if errors.Is(err, workflowcheck.ErrStateChanged) {
			return nil, apperrors.Conflict("This leave request was changed by someone else. Reload it and try again.")
		}
		return nil, apperrors.Internal()
	}
	res := toReqResp(*lr)
	res.DecisionNotes = req.Remarks
	return &res, nil
}

func (s *svc) CancelOwnRequest(ctx context.Context, orgID, id, employeeID string) (*response.LeaveRequestResponse, *apperrors.Error) {
	lr, err := s.repo.FindRequestByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Leave request not found.")
		}
		return nil, apperrors.Internal()
	}
	if lr.EmployeeID != employeeID {
		return nil, apperrors.Forbidden("You can only cancel your own leave requests.")
	}
	if lr.RequestStatus != "PENDING" {
		return nil, apperrors.Conflict("Only PENDING leave requests can be cancelled.")
	}
	lt, err := s.repo.FindLeaveTypeByID(ctx, orgID, lr.LeaveTypeID)
	requiresBalance := err == nil && lt != nil && lt.RequiresBalance

	if err := s.repo.CancelRequestTx(ctx, orgID, lr, lr.StartDate.Year(), requiresBalance); err != nil {
		if errors.Is(err, workflowcheck.ErrStateChanged) {
			return nil, apperrors.Conflict("Only PENDING leave requests can be cancelled.")
		}
		return nil, apperrors.Internal()
	}
	lr.RequestStatus = "CANCELLED"
	res := toReqResp(*lr)
	return &res, nil
}

func (s *svc) validateDatesAndRules(ctx context.Context, leaveTypeID, startStr, endStr string, isHalfDay bool) (time.Time, time.Time, float64, *apperrors.Error) {
	startDate, err := time.Parse("2006-01-02", strings.TrimSpace(startStr))
	if err != nil {
		return time.Time{}, time.Time{}, 0, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "startDate", Message: "startDate must be YYYY-MM-DD."}})
	}
	endDate, err := time.Parse("2006-01-02", strings.TrimSpace(endStr))
	if err != nil {
		return time.Time{}, time.Time{}, 0, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "endDate", Message: "endDate must be YYYY-MM-DD."}})
	}
	if endDate.Before(startDate) {
		return time.Time{}, time.Time{}, 0, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "endDate", Message: "endDate cannot be earlier than startDate."}})
	}

	totalDays := endDate.Sub(startDate).Hours()/24.0 + 1.0
	if isHalfDay {
		totalDays -= 0.5
		if totalDays < 0.5 {
			totalDays = 0.5
		}
	}

	if rule, rErr := s.repo.FindLeaveRuleByType(ctx, leaveTypeID); rErr == nil && rule != nil {
		if isHalfDay && !rule.AllowHalfDay {
			return time.Time{}, time.Time{}, 0, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "isHalfDay", Message: "Half-day requests are not allowed for this leave type."}})
		}
		if rule.MaxConsecutiveDays != nil && totalDays > float64(*rule.MaxConsecutiveDays) {
			return time.Time{}, time.Time{}, 0, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "endDate", Message: "Requested duration exceeds maximum consecutive leave days."}})
		}
	}
	return startDate, endDate, totalDays, nil
}

func toTypeResp(m models.LeaveType) response.LeaveTypeResponse {
	return response.LeaveTypeResponse{
		ID:              m.ID,
		OrganizationID:  m.OrganizationID,
		Code:            m.Code,
		Name:            m.Name,
		Description:     m.Description,
		IsPaid:          m.IsPaid,
		RequiresBalance: m.RequiresBalance,
		AnnualAllowance: m.AnnualAllowance,
		Status:          m.Status,
		CreatedAt:       m.CreatedAt,
	}
}

func toRuleResp(m models.LeaveRule) response.LeaveRuleResponse {
	cfg := m.RuleConfig
	if len(cfg) == 0 {
		cfg = json.RawMessage(`{}`)
	}
	return response.LeaveRuleResponse{
		ID:                 m.ID,
		OrganizationID:     m.OrganizationID,
		LeaveTypeID:        m.LeaveTypeID,
		LeaveTypeCode:      m.LeaveTypeCode,
		LeaveTypeName:      m.LeaveTypeName,
		ApprovalWorkflowID: m.ApprovalWorkflowID,
		RuleName:           m.RuleName,
		Entitlement:        m.Entitlement,
		AccrualType:        m.AccrualType,
		RuleConfig:         cfg,
		MinNoticeDays:      m.MinNoticeDays,
		MaxConsecutiveDays: m.MaxConsecutiveDays,
		AllowHalfDay:       m.AllowHalfDay,
		CarryOverLimit:     m.CarryOverLimit,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}
}

func toBalanceResp(m models.LeaveBalance) response.LeaveBalanceResponse {
	return response.LeaveBalanceResponse{
		ID:              m.ID,
		OrganizationID:  m.OrganizationID,
		EmployeeID:      m.EmployeeID,
		EmployeeCode:    m.EmployeeCode,
		EmployeeName:    m.EmployeeName,
		LeaveTypeID:     m.LeaveTypeID,
		LeaveTypeCode:   m.LeaveTypeCode,
		LeaveTypeName:   m.LeaveTypeName,
		RequiresBalance: m.RequiresBalance,
		BalanceYear:     m.BalanceYear,
		AllocatedDays:   m.AllocatedDays,
		UsedDays:        m.UsedDays,
		PendingDays:     m.PendingDays,
		RemainingDays:   m.RemainingDays,
	}
}

func toAdjustmentResp(m models.LeaveAdjustment) response.LeaveAdjustmentResponse {
	return response.LeaveAdjustmentResponse{
		ID:                  m.ID,
		OrganizationID:      m.OrganizationID,
		LeaveBalanceID:      m.LeaveBalanceID,
		EmployeeID:          m.EmployeeID,
		EmployeeCode:        m.EmployeeCode,
		EmployeeName:        m.EmployeeName,
		LeaveTypeID:         m.LeaveTypeID,
		LeaveTypeCode:       m.LeaveTypeCode,
		LeaveTypeName:       m.LeaveTypeName,
		AdjustmentDays:      m.AdjustmentDays,
		Reason:              m.Reason,
		AdjustedByAccountID: m.AdjustedByAccountID,
		AdjustedByName:      m.AdjustedByName,
		CreatedAt:           m.CreatedAt,
	}
}

func toApprovalResps(items []models.LeaveApproval) []response.LeaveApprovalResponse {
	out := make([]response.LeaveApprovalResponse, 0, len(items))
	for _, a := range items {
		out = append(out, response.LeaveApprovalResponse{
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

func toReqResp(m models.LeaveRequest) response.LeaveRequestResponse {
	source := m.Source
	if source == "" {
		source = "SELF_SERVICE"
	}
	step := m.CurrentStepOrder
	if step <= 0 {
		step = 1
	}
	return response.LeaveRequestResponse{
		ID:               m.ID,
		OrganizationID:   m.OrganizationID,
		EmployeeID:       m.EmployeeID,
		EmployeeCode:     m.EmployeeCode,
		EmployeeName:     m.EmployeeName,
		LeaveTypeID:      m.LeaveTypeID,
		LeaveTypeCode:    m.LeaveTypeCode,
		LeaveTypeName:    m.LeaveTypeName,
		StartDate:        m.StartDate.Format("2006-01-02"),
		EndDate:          m.EndDate.Format("2006-01-02"),
		IsHalfDay:        m.IsHalfDay,
		RequestedDays:    m.RequestedDays,
		Reason:           m.Reason,
		RequestStatus:    m.RequestStatus,
		RevisionCount:    m.RevisionCount,
		CurrentStepOrder: step,
		Source:           source,
		DecisionNotes:    m.DecisionNotes,
		CreatedAt:        m.CreatedAt,
		UpdatedAt:        m.UpdatedAt,
	}
}
