package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"hrgo/backend/internal/modules/workspace/attendance/mapper"
	"hrgo/backend/internal/modules/workspace/attendance/models"
	"hrgo/backend/internal/modules/workspace/attendance/repository"
	"hrgo/backend/internal/modules/workspace/attendance/request"
	"hrgo/backend/internal/modules/workspace/attendance/response"
	shiftmodels "hrgo/backend/internal/modules/workspace/shift/models"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/internal/shared/workflowcheck"
)

type Service interface {
	CheckIn(ctx context.Context, orgID string, req request.CheckInRequest, actorID ...string) (*response.AttendanceResponse, *apperrors.Error)
	CheckOut(ctx context.Context, orgID string, req request.CheckOutRequest, actorID ...string) (*response.AttendanceResponse, *apperrors.Error)
	ManualEntry(ctx context.Context, orgID string, req request.ManualAttendanceRequest, actorID ...string) (*response.AttendanceResponse, *apperrors.Error)
	Recalculate(ctx context.Context, orgID string, req request.RecalculateAttendanceRequest) (*response.RecalculateAttendanceResponse, *apperrors.Error)

	GetRecordByID(ctx context.Context, orgID, id string) (*response.AttendanceResponse, *apperrors.Error)
	ListRecords(ctx context.Context, orgID string, q request.ListAttendanceQuery) (*response.AttendanceListResponse, *apperrors.Error)
	ListPunches(ctx context.Context, orgID string, q request.ListPunchesQuery) (*response.AttendancePunchListResponse, *apperrors.Error)
	GetSummary(ctx context.Context, orgID string, q request.AttendanceSummaryQuery) (*response.AttendanceSummaryResponse, *apperrors.Error)

	CreateLock(ctx context.Context, orgID, actorAccountID string, req request.CreateLockRequest) (*response.AttendanceLockResponse, *apperrors.Error)
	ListLocks(ctx context.Context, orgID string, q request.ListLocksQuery) (*response.AttendanceLockListResponse, *apperrors.Error)
	ReleaseLock(ctx context.Context, orgID, actorAccountID, id string) (*response.AttendanceLockResponse, *apperrors.Error)

	SubmitCorrection(ctx context.Context, orgID string, req request.CreateCorrectionRequest) (*response.CorrectionResponse, *apperrors.Error)
	GetCorrectionByID(ctx context.Context, orgID, id string) (*response.CorrectionResponse, *apperrors.Error)
	ListCorrections(ctx context.Context, orgID string, q request.ListCorrectionsQuery) (*response.CorrectionListResponse, *apperrors.Error)
	ReviewCorrection(ctx context.Context, orgID, actorAccountID, id string, req request.ReviewCorrectionRequest) (*response.CorrectionResponse, *apperrors.Error)
}

type service struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &service{repo: repo}
}

func optionalActor(actorID []string) *string {
	if len(actorID) > 0 && strings.TrimSpace(actorID[0]) != "" {
		v := strings.TrimSpace(actorID[0])
		return &v
	}
	return nil
}

func buildPagination(total int64, page, pageSize int) response.PaginationMeta {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if totalPages == 0 {
		totalPages = 1
	}
	return response.PaginationMeta{
		Total:       total,
		Page:        page,
		PageSize:    pageSize,
		TotalPages:  totalPages,
		HasNextPage: page < totalPages,
		HasPrevPage: page > 1,
	}
}

func (s *service) loadLocation(ctx context.Context, orgID string) *time.Location {
	tzName, err := s.repo.GetOrgTimezone(ctx, orgID)
	if err != nil || tzName == "" {
		tzName = "Asia/Yangon"
	}
	loc, loadErr := time.LoadLocation(tzName)
	if loadErr != nil {
		return time.FixedZone("MMT", 6*3600+30*60)
	}
	return loc
}

func (s *service) ensureEmployeeAndUnlocked(ctx context.Context, orgID, employeeID string, workDate time.Time) *apperrors.Error {
	valid, err := s.repo.ValidateEmployee(ctx, orgID, employeeID)
	if err != nil {
		return apperrors.Internal()
	}
	if !valid {
		return apperrors.NotFound("Employee not found in this organization.")
	}
	locked, err := s.repo.IsDateLocked(ctx, orgID, employeeID, workDate)
	if err != nil {
		return apperrors.Internal()
	}
	if locked {
		return apperrors.Conflict(fmt.Sprintf("Attendance period is locked for %s.", workDate.Format("2006-01-02")))
	}
	return nil
}

func (s *service) resolveShift(ctx context.Context, orgID, employeeID string, workDate time.Time, explicitShiftID *string) (*shiftmodels.Shift, error) {
	if explicitShiftID != nil && strings.TrimSpace(*explicitShiftID) != "" {
		return s.repo.FindShiftByID(ctx, orgID, strings.TrimSpace(*explicitShiftID))
	}
	return s.repo.GetAssignedShift(ctx, orgID, employeeID, workDate)
}

func (s *service) CheckIn(ctx context.Context, orgID string, req request.CheckInRequest, actorID ...string) (*response.AttendanceResponse, *apperrors.Error) {
	loc := s.loadLocation(ctx, orgID)
	ts := time.Now().UTC()
	if req.CheckInTime != nil && *req.CheckInTime != "" {
		parsed, err := mapper.ParseDateTime(req.CheckInTime, loc)
		if err != nil {
			return nil, apperrors.BadRequest(err.Error())
		}
		ts = parsed.UTC()
	}

	localTs := ts.In(loc)
	workDate := time.Date(localTs.Year(), localTs.Month(), localTs.Day(), 0, 0, 0, 0, time.UTC)

	if appErr := s.ensureEmployeeAndUnlocked(ctx, orgID, req.EmployeeID, workDate); appErr != nil {
		return nil, appErr
	}

	existing, err := s.repo.FindDayByDate(ctx, orgID, req.EmployeeID, workDate)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if existing != nil && existing.CheckIn != nil {
		return nil, apperrors.Conflict("Employee has already checked in for this date.")
	}

	source := "WEB"
	if req.Source != nil && strings.TrimSpace(*req.Source) != "" {
		source = strings.ToUpper(strings.TrimSpace(*req.Source))
	}

	shift, err := s.resolveShift(ctx, orgID, req.EmployeeID, workDate, req.ShiftID)
	if err != nil {
		return nil, apperrors.Internal()
	}

	day, err := s.buildDayMetricsWithShift(ctx, orgID, req.EmployeeID, workDate, &ts, nil, source, req.Remarks, shift, loc)
	if err != nil {
		return nil, apperrors.Internal()
	}

	punch := &models.AttendancePunch{
		OrganizationID: orgID,
		EmployeeID:     req.EmployeeID,
		PunchType:      "CHECK_IN",
		PunchTime:      ts,
		WorkDate:       workDate,
		Source:         source,
		IsOffline:      source == "MOBILE_OFFLINE",
		Notes:          req.Remarks,
		CreatedBy:      optionalActor(actorID),
		CreatedAt:      time.Now().UTC(),
	}
	if err := s.repo.CreatePunch(ctx, punch); err != nil {
		return nil, apperrors.Internal()
	}
	if err := s.repo.SaveDay(ctx, day); err != nil {
		return nil, apperrors.Internal()
	}
	_ = s.repo.LinkPunchesToDay(ctx, orgID, req.EmployeeID, workDate, day.ID)

	loaded, err := s.repo.FindDayByID(ctx, orgID, day.ID)
	if err != nil || loaded == nil {
		res := mapper.ToAttendanceResponse(*day)
		return &res, nil
	}
	res := mapper.ToAttendanceResponse(*loaded)
	return &res, nil
}

func (s *service) CheckOut(ctx context.Context, orgID string, req request.CheckOutRequest, actorID ...string) (*response.AttendanceResponse, *apperrors.Error) {
	loc := s.loadLocation(ctx, orgID)
	ts := time.Now().UTC()
	if req.CheckOutTime != nil && *req.CheckOutTime != "" {
		parsed, err := mapper.ParseDateTime(req.CheckOutTime, loc)
		if err != nil {
			return nil, apperrors.BadRequest(err.Error())
		}
		ts = parsed.UTC()
	}

	localTs := ts.In(loc)
	workDate := time.Date(localTs.Year(), localTs.Month(), localTs.Day(), 0, 0, 0, 0, time.UTC)

	if appErr := s.ensureEmployeeAndUnlocked(ctx, orgID, req.EmployeeID, workDate); appErr != nil {
		return nil, appErr
	}

	existing, err := s.repo.FindDayByDate(ctx, orgID, req.EmployeeID, workDate)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if existing == nil || existing.CheckIn == nil {
		return nil, apperrors.BadRequest("Cannot check out without an existing check-in record for this date.")
	}
	if existing.CheckOut != nil {
		return nil, apperrors.Conflict("Employee has already checked out for this date.")
	}
	if ts.Before(*existing.CheckIn) {
		return nil, apperrors.BadRequest("Check-out time cannot be earlier than check-in time.")
	}

	source := existing.Source
	if req.Source != nil && strings.TrimSpace(*req.Source) != "" {
		source = strings.ToUpper(strings.TrimSpace(*req.Source))
	}

	shift, err := s.resolveShift(ctx, orgID, req.EmployeeID, workDate, existing.ShiftID)
	if err != nil {
		return nil, apperrors.Internal()
	}

	remarks := existing.Remarks
	if req.Remarks != nil && *req.Remarks != "" {
		remarks = req.Remarks
	}

	day, err := s.buildDayMetricsWithShift(ctx, orgID, req.EmployeeID, workDate, existing.CheckIn, &ts, source, remarks, shift, loc)
	if err != nil {
		return nil, apperrors.Internal()
	}

	punch := &models.AttendancePunch{
		OrganizationID:  orgID,
		EmployeeID:      req.EmployeeID,
		AttendanceDayID: &existing.ID,
		PunchType:       "CHECK_OUT",
		PunchTime:       ts,
		WorkDate:        workDate,
		Source:          source,
		IsOffline:       source == "MOBILE_OFFLINE",
		Notes:           req.Remarks,
		CreatedBy:       optionalActor(actorID),
		CreatedAt:       time.Now().UTC(),
	}
	if err := s.repo.CreatePunch(ctx, punch); err != nil {
		return nil, apperrors.Internal()
	}
	if err := s.repo.SaveDay(ctx, day); err != nil {
		return nil, apperrors.Internal()
	}
	_ = s.repo.LinkPunchesToDay(ctx, orgID, req.EmployeeID, workDate, day.ID)

	loaded, err := s.repo.FindDayByID(ctx, orgID, day.ID)
	if err != nil || loaded == nil {
		res := mapper.ToAttendanceResponse(*day)
		return &res, nil
	}
	res := mapper.ToAttendanceResponse(*loaded)
	return &res, nil
}

func (s *service) ManualEntry(ctx context.Context, orgID string, req request.ManualAttendanceRequest, actorID ...string) (*response.AttendanceResponse, *apperrors.Error) {
	loc := s.loadLocation(ctx, orgID)
	workDate, err := mapper.ParseDate(req.AttendanceDate)
	if err != nil {
		return nil, apperrors.BadRequest(err.Error())
	}

	if appErr := s.ensureEmployeeAndUnlocked(ctx, orgID, req.EmployeeID, workDate); appErr != nil {
		return nil, appErr
	}

	checkIn, err := mapper.ParseDateTime(req.CheckIn, loc)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid checkIn: " + err.Error())
	}
	checkOut, err := mapper.ParseDateTime(req.CheckOut, loc)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid checkOut: " + err.Error())
	}
	if checkIn != nil && checkOut != nil && checkOut.Before(*checkIn) {
		return nil, apperrors.BadRequest("Check-out time cannot be earlier than check-in time.")
	}

	shift, err := s.resolveShift(ctx, orgID, req.EmployeeID, workDate, req.ShiftID)
	if err != nil {
		return nil, apperrors.Internal()
	}

	var checkInUTC, checkOutUTC *time.Time
	if checkIn != nil {
		v := checkIn.UTC()
		checkInUTC = &v
	}
	if checkOut != nil {
		v := checkOut.UTC()
		checkOutUTC = &v
	}

	day, err := s.buildDayMetricsWithShift(ctx, orgID, req.EmployeeID, workDate, checkInUTC, checkOutUTC, "MANUAL", req.Remarks, shift, loc)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if req.AttendanceStatus != nil && *req.AttendanceStatus != "" {
		day.Status = strings.ToUpper(*req.AttendanceStatus)
		if day.Status == "ABSENT" || day.Status == "ON_LEAVE" || day.Status == "HOLIDAY" {
			day.WorkedMinutes = 0
			day.LateMinutes = 0
			day.EarlyLeaveMinutes = 0
			day.OvertimeMinutes = 0
		}
	}

	now := time.Now().UTC()
	actorPtr := optionalActor(actorID)
	if checkInUTC != nil {
		_ = s.repo.CreatePunch(ctx, &models.AttendancePunch{
			OrganizationID: orgID,
			EmployeeID:     req.EmployeeID,
			PunchType:      "CHECK_IN",
			PunchTime:      *checkInUTC,
			WorkDate:       workDate,
			Source:         "MANUAL",
			Notes:          req.Remarks,
			CreatedBy:      actorPtr,
			CreatedAt:      now,
		})
	}
	if checkOutUTC != nil {
		_ = s.repo.CreatePunch(ctx, &models.AttendancePunch{
			OrganizationID: orgID,
			EmployeeID:     req.EmployeeID,
			PunchType:      "CHECK_OUT",
			PunchTime:      *checkOutUTC,
			WorkDate:       workDate,
			Source:         "MANUAL",
			Notes:          req.Remarks,
			CreatedBy:      actorPtr,
			CreatedAt:      now,
		})
	}

	if err := s.repo.SaveDay(ctx, day); err != nil {
		return nil, apperrors.Internal()
	}
	_ = s.repo.LinkPunchesToDay(ctx, orgID, req.EmployeeID, workDate, day.ID)

	loaded, err := s.repo.FindDayByID(ctx, orgID, day.ID)
	if err != nil || loaded == nil {
		res := mapper.ToAttendanceResponse(*day)
		return &res, nil
	}
	res := mapper.ToAttendanceResponse(*loaded)
	return &res, nil
}

func (s *service) Recalculate(ctx context.Context, orgID string, req request.RecalculateAttendanceRequest) (*response.RecalculateAttendanceResponse, *apperrors.Error) {
	fromDate, err := mapper.ParseDate(req.FromDate)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid fromDate: " + err.Error())
	}
	toDate, err := mapper.ParseDate(req.ToDate)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid toDate: " + err.Error())
	}
	if toDate.Before(fromDate) {
		return nil, apperrors.BadRequest("toDate must be on or after fromDate.")
	}
	if toDate.Sub(fromDate) > 93*24*time.Hour {
		return nil, apperrors.BadRequest("Recalculation range cannot exceed 93 days at once.")
	}

	if req.EmployeeID != nil && *req.EmployeeID != "" {
		ok, err := s.repo.ValidateEmployee(ctx, orgID, *req.EmployeeID)
		if err != nil {
			return nil, apperrors.Internal()
		}
		if !ok {
			return nil, apperrors.NotFound("Employee not found in this organization.")
		}
	}

	empIDs, err := s.repo.ListTargetEmployeesForRecalc(ctx, orgID, req.EmployeeID, req.BranchID, fromDate, toDate)
	if err != nil {
		return nil, apperrors.Internal()
	}

	loc := s.loadLocation(ctx, orgID)
	recalcCount := 0
	skippedLocked := 0

	for _, empID := range empIDs {
		branchID, _ := s.repo.GetEmployeeBranchID(ctx, orgID, empID)
		for d := fromDate; !d.After(toDate); d = d.AddDate(0, 0, 1) {
			locked, lockErr := s.repo.IsDateLocked(ctx, orgID, empID, d)
			if lockErr != nil {
				return nil, apperrors.Internal()
			}
			if locked {
				skippedLocked++
				continue
			}

			punches, pErr := s.repo.ListPunchesForDay(ctx, orgID, empID, d)
			if pErr != nil {
				return nil, apperrors.Internal()
			}
			existing, eErr := s.repo.FindDayByDate(ctx, orgID, empID, d)
			if eErr != nil {
				return nil, apperrors.Internal()
			}

			if len(punches) > 0 {
				var firstIn, lastOut *time.Time
				source := punches[0].Source
				for i := range punches {
					pt := punches[i].PunchTime
					if punches[i].PunchType == "CHECK_IN" {
						if firstIn == nil || pt.Before(*firstIn) {
							cp := pt
							firstIn = &cp
							source = punches[i].Source
						}
					} else if punches[i].PunchType == "CHECK_OUT" {
						if lastOut == nil || pt.After(*lastOut) {
							cp := pt
							lastOut = &cp
						}
					}
				}
				var remarks *string
				if existing != nil {
					remarks = existing.Remarks
				}
				shift, sErr := s.repo.GetAssignedShift(ctx, orgID, empID, d)
				if sErr != nil {
					return nil, apperrors.Internal()
				}
				day, buildErr := s.buildDayMetricsWithShift(ctx, orgID, empID, d, firstIn, lastOut, source, remarks, shift, loc)
				if buildErr != nil {
					return nil, apperrors.Internal()
				}
				if saveErr := s.repo.SaveDay(ctx, day); saveErr != nil {
					return nil, apperrors.Internal()
				}
				_ = s.repo.LinkPunchesToDay(ctx, orgID, empID, d, day.ID)
				recalcCount++
				continue
			}

			onLeave, _ := s.repo.HasApprovedLeave(ctx, orgID, empID, d)
			if onLeave {
				if _, saveErr := s.saveNonPunchDay(ctx, orgID, empID, d, "ON_LEAVE", loc); saveErr != nil {
					return nil, apperrors.Internal()
				}
				recalcCount++
				continue
			}

			isHol, _ := s.repo.IsHoliday(ctx, orgID, branchID, d)
			if isHol {
				if _, saveErr := s.saveNonPunchDay(ctx, orgID, empID, d, "HOLIDAY", loc); saveErr != nil {
					return nil, apperrors.Internal()
				}
				recalcCount++
				continue
			}

			if existing != nil {
				shift, sErr := s.resolveShift(ctx, orgID, empID, d, existing.ShiftID)
				if sErr != nil {
					return nil, apperrors.Internal()
				}
				day, buildErr := s.buildDayMetricsWithShift(ctx, orgID, empID, d, existing.CheckIn, existing.CheckOut, existing.Source, existing.Remarks, shift, loc)
				if buildErr != nil {
					return nil, apperrors.Internal()
				}
				if existing.Status == "ABSENT" && existing.CheckIn == nil {
					day.Status = "ABSENT"
				}
				if err := s.repo.SaveDay(ctx, day); err != nil {
					return nil, apperrors.Internal()
				}
				recalcCount++
			}
		}
	}

	return &response.RecalculateAttendanceResponse{
		FromDate:         fromDate.Format("2006-01-02"),
		ToDate:           toDate.Format("2006-01-02"),
		RecalculatedDays: recalcCount,
		SkippedLocked:    skippedLocked,
	}, nil
}

func (s *service) GetRecordByID(ctx context.Context, orgID, id string) (*response.AttendanceResponse, *apperrors.Error) {
	day, err := s.repo.FindDayByID(ctx, orgID, id)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if day == nil {
		return nil, apperrors.NotFound("Attendance record not found.")
	}
	res := mapper.ToAttendanceResponse(*day)
	return &res, nil
}

func (s *service) ListRecords(ctx context.Context, orgID string, q request.ListAttendanceQuery) (*response.AttendanceListResponse, *apperrors.Error) {
	items, total, err := s.repo.ListDays(ctx, orgID, q)
	if err != nil {
		return nil, apperrors.Internal()
	}
	out := make([]response.AttendanceResponse, 0, len(items))
	for _, it := range items {
		out = append(out, mapper.ToAttendanceResponse(it))
	}
	return &response.AttendanceListResponse{
		Items:      out,
		Pagination: buildPagination(total, q.Page, q.PageSize),
	}, nil
}

func (s *service) ListPunches(ctx context.Context, orgID string, q request.ListPunchesQuery) (*response.AttendancePunchListResponse, *apperrors.Error) {
	items, total, err := s.repo.ListPunches(ctx, orgID, q)
	if err != nil {
		return nil, apperrors.Internal()
	}
	out := make([]response.AttendancePunchResponse, 0, len(items))
	for _, it := range items {
		out = append(out, mapper.ToPunchResponse(it))
	}
	return &response.AttendancePunchListResponse{
		Items:      out,
		Pagination: buildPagination(total, q.Page, q.PageSize),
	}, nil
}

func (s *service) GetSummary(ctx context.Context, orgID string, q request.AttendanceSummaryQuery) (*response.AttendanceSummaryResponse, *apperrors.Error) {
	agg, err := s.repo.GetSummaryAggregate(ctx, orgID, q)
	if err != nil {
		return nil, apperrors.Internal()
	}
	return &response.AttendanceSummaryResponse{
		From:               q.From,
		To:                 q.To,
		TotalDays:          agg.TotalDays,
		PresentDays:        agg.PresentDays,
		LateDays:           agg.LateDays,
		AbsentDays:         agg.AbsentDays,
		HalfDays:           agg.HalfDays,
		OnLeaveDays:        agg.OnLeaveDays,
		HolidayDays:        agg.HolidayDays,
		TotalWorkedMinutes: agg.TotalWorkedMinutes,
		TotalLateMinutes:   agg.TotalLateMinutes,
	}, nil
}

func (s *service) CreateLock(ctx context.Context, orgID, actorAccountID string, req request.CreateLockRequest) (*response.AttendanceLockResponse, *apperrors.Error) {
	fromDate, err := mapper.ParseDate(req.FromDate)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid fromDate: " + err.Error())
	}
	toDate, err := mapper.ParseDate(req.ToDate)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid toDate: " + err.Error())
	}
	if toDate.Before(fromDate) {
		return nil, apperrors.BadRequest("toDate must be on or after fromDate.")
	}

	var lockedBy *string
	if strings.TrimSpace(actorAccountID) != "" {
		lockedBy = &actorAccountID
	}
	now := time.Now().UTC()
	lock := &models.AttendanceLock{
		OrganizationID: orgID,
		BranchID:       req.BranchID,
		FromDate:       fromDate,
		ToDate:         toDate,
		Reason:         req.Reason,
		Status:         "LOCKED",
		LockedBy:       lockedBy,
		LockedAt:       now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.CreateLock(ctx, lock); err != nil {
		return nil, apperrors.Internal()
	}
	loaded, err := s.repo.FindLockByID(ctx, orgID, lock.ID)
	if err != nil || loaded == nil {
		res := mapper.ToLockResponse(*lock)
		return &res, nil
	}
	res := mapper.ToLockResponse(*loaded)
	return &res, nil
}

func (s *service) ListLocks(ctx context.Context, orgID string, q request.ListLocksQuery) (*response.AttendanceLockListResponse, *apperrors.Error) {
	items, total, err := s.repo.ListLocks(ctx, orgID, q)
	if err != nil {
		return nil, apperrors.Internal()
	}
	out := make([]response.AttendanceLockResponse, 0, len(items))
	for _, it := range items {
		out = append(out, mapper.ToLockResponse(it))
	}
	return &response.AttendanceLockListResponse{
		Items:      out,
		Pagination: buildPagination(total, q.Page, q.PageSize),
	}, nil
}

func (s *service) ReleaseLock(ctx context.Context, orgID, actorAccountID, id string) (*response.AttendanceLockResponse, *apperrors.Error) {
	existing, err := s.repo.FindLockByID(ctx, orgID, id)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if existing == nil {
		return nil, apperrors.NotFound("Attendance lock not found.")
	}
	if existing.Status == "RELEASED" {
		res := mapper.ToLockResponse(*existing)
		return &res, nil
	}
	released, err := s.repo.ReleaseLock(ctx, orgID, id, actorAccountID, time.Now().UTC())
	if err != nil {
		return nil, apperrors.Internal()
	}
	if released == nil {
		return nil, apperrors.NotFound("Attendance lock not found.")
	}
	res := mapper.ToLockResponse(*released)
	return &res, nil
}

func (s *service) SubmitCorrection(ctx context.Context, orgID string, req request.CreateCorrectionRequest) (*response.CorrectionResponse, *apperrors.Error) {
	loc := s.loadLocation(ctx, orgID)
	workDate, err := mapper.ParseDate(req.AttendanceDate)
	if err != nil {
		return nil, apperrors.BadRequest(err.Error())
	}

	if appErr := s.ensureEmployeeAndUnlocked(ctx, orgID, req.EmployeeID, workDate); appErr != nil {
		return nil, appErr
	}

	reqIn, err := mapper.ParseDateTime(req.RequestedCheckIn, loc)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid requestedCheckIn: " + err.Error())
	}
	reqOut, err := mapper.ParseDateTime(req.RequestedCheckOut, loc)
	if err != nil {
		return nil, apperrors.BadRequest("Invalid requestedCheckOut: " + err.Error())
	}
	if reqIn == nil && reqOut == nil && req.RequestedStatus == nil {
		return nil, apperrors.BadRequest("Provide requestedCheckIn, requestedCheckOut, or requestedStatus.")
	}
	if reqIn != nil && reqOut != nil && reqOut.Before(*reqIn) {
		return nil, apperrors.BadRequest("requestedCheckOut cannot be earlier than requestedCheckIn.")
	}

	dayID := req.AttendanceID
	var origIn, origOut *time.Time
	existingDay, err := s.repo.FindDayByDate(ctx, orgID, req.EmployeeID, workDate)
	if err == nil && existingDay != nil {
		if dayID == nil {
			dayID = &existingDay.ID
		}
		origIn = existingDay.CheckIn
		origOut = existingDay.CheckOut
	}

	wfSpec, err := s.repo.GetActiveCorrectionWorkflow(ctx, orgID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if wfSpec == nil {
		wfSpec = &repository.WorkflowSpec{TotalSteps: 1}
	}

	var reqInUTC, reqOutUTC *time.Time
	if reqIn != nil {
		v := reqIn.UTC()
		reqInUTC = &v
	}
	if reqOut != nil {
		v := reqOut.UTC()
		reqOutUTC = &v
	}

	now := time.Now().UTC()
	corr := &models.AttendanceCorrection{
		OrganizationID:    orgID,
		AttendanceDayID:   dayID,
		EmployeeID:        req.EmployeeID,
		WorkDate:          workDate,
		OriginalCheckIn:   origIn,
		OriginalCheckOut:  origOut,
		RequestedCheckIn:  reqInUTC,
		RequestedCheckOut: reqOutUTC,
		RequestedStatus:   req.RequestedStatus,
		Reason:            strings.TrimSpace(req.Reason),
		Status:            "PENDING",
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	empID := req.EmployeeID
	approval := &models.ApprovalRequest{
		OrganizationID:   orgID,
		WorkflowID:       wfSpec.WorkflowID,
		ModuleType:       "ATTENDANCE_CORRECTION",
		RequesterID:      &empID,
		Status:           "PENDING",
		CurrentStepOrder: 1,
		TotalSteps:       wfSpec.TotalSteps,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.CreateCorrection(ctx, corr, approval); err != nil {
		return nil, apperrors.Internal()
	}

	loaded, err := s.repo.FindCorrectionByID(ctx, orgID, corr.ID)
	if err != nil || loaded == nil {
		res := mapper.ToCorrectionResponse(*corr)
		return &res, nil
	}
	res := mapper.ToCorrectionResponse(*loaded)
	return &res, nil
}

func (s *service) GetCorrectionByID(ctx context.Context, orgID, id string) (*response.CorrectionResponse, *apperrors.Error) {
	corr, err := s.repo.FindCorrectionByID(ctx, orgID, id)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if corr == nil {
		return nil, apperrors.NotFound("Attendance correction request not found.")
	}
	res := mapper.ToCorrectionResponse(*corr)
	return &res, nil
}

func (s *service) ListCorrections(ctx context.Context, orgID string, q request.ListCorrectionsQuery) (*response.CorrectionListResponse, *apperrors.Error) {
	items, total, err := s.repo.ListCorrections(ctx, orgID, q)
	if err != nil {
		return nil, apperrors.Internal()
	}
	out := make([]response.CorrectionResponse, 0, len(items))
	for _, it := range items {
		out = append(out, mapper.ToCorrectionResponse(it))
	}
	return &response.CorrectionListResponse{
		Items:      out,
		Pagination: buildPagination(total, q.Page, q.PageSize),
	}, nil
}

func (s *service) ReviewCorrection(ctx context.Context, orgID, actorAccountID, id string, req request.ReviewCorrectionRequest) (*response.CorrectionResponse, *apperrors.Error) {
	corr, err := s.repo.FindCorrectionByID(ctx, orgID, id)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if corr == nil {
		return nil, apperrors.NotFound("Attendance correction request not found.")
	}
	if corr.Status != "PENDING" {
		return nil, apperrors.Conflict("This attendance correction request has already been reviewed.")
	}

	locked, err := s.repo.IsDateLocked(ctx, orgID, corr.EmployeeID, corr.WorkDate)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if locked {
		return nil, apperrors.Conflict(fmt.Sprintf("Attendance period is locked for %s.", corr.WorkDate.Format("2006-01-02")))
	}

	notes := req.Reason
	if (notes == nil || strings.TrimSpace(*notes) == "") && req.RejectionReason != nil {
		notes = req.RejectionReason
	}

	approvalReq, err := s.repo.FindApprovalRequestByCorrectionID(ctx, orgID, corr.ID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if approvalReq != nil && approvalReq.WorkflowID != nil {
		step := approvalReq.CurrentStepOrder
		allowed, requiredRole, stepErr := s.repo.CanActorApproveStep(ctx, orgID, *approvalReq.WorkflowID, actorAccountID, step)
		if stepErr != nil {
			return nil, apperrors.Internal()
		}
		if !allowed {
			return nil, workflowcheck.ForbiddenStepError(step, requiredRole)
		}
	}

	decision := strings.ToUpper(strings.TrimSpace(req.Decision))
	now := time.Now().UTC()
	if decision == "REJECTED" || decision == "REJECT" {
		if notes == nil || strings.TrimSpace(*notes) == "" {
			return nil, apperrors.BadRequest("Rejection reason is required.")
		}
		corr.Status = "REJECTED"
		corr.ReviewedByAccountID = &actorAccountID
		corr.ReviewedAt = &now
		corr.ReviewNotes = notes
		corr.UpdatedAt = now
		if err := s.repo.RejectCorrection(ctx, corr); err != nil {
			return nil, correctionReviewError(err)
		}
		loaded, _ := s.repo.FindCorrectionByID(ctx, orgID, corr.ID)
		if loaded != nil {
			res := mapper.ToCorrectionResponse(*loaded)
			return &res, nil
		}
		res := mapper.ToCorrectionResponse(*corr)
		return &res, nil
	}

	// APPROVE / APPROVED path
	if approvalReq != nil && approvalReq.CurrentStepOrder < approvalReq.TotalSteps {
		if err := s.repo.AdvanceCorrectionStep(ctx, orgID, corr.ID, approvalReq.CurrentStepOrder+1, notes); err != nil {
			return nil, correctionReviewError(err)
		}
		loaded, _ := s.repo.FindCorrectionByID(ctx, orgID, corr.ID)
		if loaded != nil {
			res := mapper.ToCorrectionResponse(*loaded)
			return &res, nil
		}
		res := mapper.ToCorrectionResponse(*corr)
		return &res, nil
	}

	loc := s.loadLocation(ctx, orgID)
	existingDay, err := s.repo.FindDayByDate(ctx, orgID, corr.EmployeeID, corr.WorkDate)
	if err != nil {
		return nil, apperrors.Internal()
	}

	var checkIn, checkOut *time.Time
	var remarks *string
	var shiftID *string
	if existingDay != nil {
		checkIn = existingDay.CheckIn
		checkOut = existingDay.CheckOut
		remarks = existingDay.Remarks
		shiftID = existingDay.ShiftID
	}
	if corr.RequestedCheckIn != nil {
		checkIn = corr.RequestedCheckIn
	}
	if corr.RequestedCheckOut != nil {
		checkOut = corr.RequestedCheckOut
	}
	if checkIn != nil && checkOut != nil && checkOut.Before(*checkIn) {
		return nil, apperrors.BadRequest("Resulting check-out time cannot be earlier than check-in time.")
	}

	shift, sErr := s.resolveShift(ctx, orgID, corr.EmployeeID, corr.WorkDate, shiftID)
	if sErr != nil {
		return nil, apperrors.Internal()
	}

	day, err := s.buildDayMetricsWithShift(ctx, orgID, corr.EmployeeID, corr.WorkDate, checkIn, checkOut, "CORRECTION", remarks, shift, loc)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if corr.RequestedStatus != nil && *corr.RequestedStatus != "" {
		day.Status = strings.ToUpper(*corr.RequestedStatus)
	}

	corr.Status = "APPROVED"
	corr.ReviewedByAccountID = &actorAccountID
	corr.ReviewedAt = &now
	corr.ReviewNotes = notes
	corr.UpdatedAt = now

	if err := s.repo.ApproveCorrection(ctx, corr, day); err != nil {
		return nil, correctionReviewError(err)
	}

	loaded, _ := s.repo.FindCorrectionByID(ctx, orgID, corr.ID)
	if loaded != nil {
		res := mapper.ToCorrectionResponse(*loaded)
		return &res, nil
	}
	res := mapper.ToCorrectionResponse(*corr)
	return &res, nil
}

func correctionReviewError(err error) *apperrors.Error {
	if errors.Is(err, workflowcheck.ErrStateChanged) {
		return apperrors.Conflict("This attendance correction request was changed by someone else. Reload it and try again.")
	}
	return apperrors.Internal()
}

func (s *service) saveNonPunchDay(
	ctx context.Context,
	orgID, employeeID string,
	workDate time.Time,
	status string,
	loc *time.Location,
) (*models.AttendanceDay, error) {
	shift, err := s.repo.GetAssignedShift(ctx, orgID, employeeID, workDate)
	if err != nil {
		return nil, err
	}
	var shiftID *string
	scheduled := 0
	if shift != nil {
		shiftID = &shift.ID
		scheduled = calculateScheduledMinutes(shift, workDate, loc)
	}
	now := time.Now().UTC()
	day := &models.AttendanceDay{
		OrganizationID:   orgID,
		EmployeeID:       employeeID,
		ShiftID:          shiftID,
		WorkDate:         workDate,
		Status:           status,
		ScheduledMinutes: scheduled,
		Source:           "SYSTEM",
		LastCalculatedAt: now,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.repo.SaveDay(ctx, day); err != nil {
		return nil, err
	}
	return day, nil
}

func (s *service) buildDayMetricsWithShift(
	ctx context.Context,
	orgID, employeeID string,
	workDate time.Time,
	checkIn, checkOut *time.Time,
	source string,
	remarks *string,
	shift *shiftmodels.Shift,
	loc *time.Location,
) (*models.AttendanceDay, error) {
	gracePeriod, err := s.repo.GetGracePeriodMinutes(ctx, orgID)
	if err != nil {
		gracePeriod = 15
	}

	var shiftID *string
	var shiftName *string
	scheduled := 0
	if shift != nil {
		shiftID = &shift.ID
		sn := shift.ShiftName
		shiftName = &sn
		scheduled = calculateScheduledMinutes(shift, workDate, loc)
	}

	lateMinutes := 0
	if checkIn != nil && shift != nil {
		lateMinutes = calculateLateMinutes(*checkIn, workDate, shift, gracePeriod, loc)
	}

	workedMinutes := 0
	earlyLeaveMinutes := 0
	overtimeMinutes := 0
	if checkIn != nil && checkOut != nil {
		diff := int(checkOut.Sub(*checkIn).Minutes())
		if diff < 0 {
			diff = 0
		}
		if shift != nil && shift.BreakMinutes > 0 && diff > shift.BreakMinutes {
			diff -= shift.BreakMinutes
		}
		workedMinutes = diff
		if shift != nil {
			earlyLeaveMinutes = calculateEarlyLeaveMinutes(*checkOut, workDate, shift, loc)
		}
		if scheduled > 0 && workedMinutes > scheduled {
			overtimeMinutes = workedMinutes - scheduled
		}
	}

	status := "PRESENT"
	if checkIn == nil && checkOut == nil {
		status = "ABSENT"
	} else if checkOut != nil && workedMinutes > 0 && workedMinutes < 240 {
		status = "HALF_DAY"
	} else if lateMinutes > 0 {
		status = "LATE"
	}

	if source == "" {
		source = "WEB"
	}
	now := time.Now().UTC()
	return &models.AttendanceDay{
		OrganizationID:    orgID,
		EmployeeID:        employeeID,
		ShiftID:           shiftID,
		ShiftName:         shiftName,
		WorkDate:          workDate,
		CheckIn:           checkIn,
		CheckOut:          checkOut,
		Status:            status,
		ScheduledMinutes:  scheduled,
		WorkedMinutes:     workedMinutes,
		LateMinutes:       lateMinutes,
		EarlyLeaveMinutes: earlyLeaveMinutes,
		OvertimeMinutes:   overtimeMinutes,
		Source:            source,
		Remarks:           remarks,
		LastCalculatedAt:  now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}, nil
}

func parseShiftClock(clockStr string) (int, int, bool) {
	parts := strings.Split(strings.TrimSpace(clockStr), ":")
	if len(parts) < 2 {
		return 0, 0, false
	}
	var h, m int
	if _, err := fmt.Sscanf(parts[0], "%d", &h); err != nil {
		return 0, 0, false
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &m); err != nil {
		return 0, 0, false
	}
	return h, m, true
}

func calculateScheduledMinutes(shift *shiftmodels.Shift, workDate time.Time, loc *time.Location) int {
	sh, sm, ok1 := parseShiftClock(shift.StartTime)
	eh, em, ok2 := parseShiftClock(shift.EndTime)
	if !ok1 || !ok2 {
		return 0
	}
	start := time.Date(workDate.Year(), workDate.Month(), workDate.Day(), sh, sm, 0, 0, loc)
	end := time.Date(workDate.Year(), workDate.Month(), workDate.Day(), eh, em, 0, 0, loc)
	if end.Before(start) {
		end = end.AddDate(0, 0, 1)
	}
	total := int(end.Sub(start).Minutes()) - shift.BreakMinutes
	if total < 0 {
		return 0
	}
	return total
}

func calculateLateMinutes(checkIn time.Time, workDate time.Time, shift *shiftmodels.Shift, graceMinutes int, loc *time.Location) int {
	sh, sm, ok := parseShiftClock(shift.StartTime)
	if !ok {
		return 0
	}
	localIn := checkIn.In(loc)
	shiftStart := time.Date(workDate.Year(), workDate.Month(), workDate.Day(), sh, sm, 0, 0, loc)
	threshold := shiftStart.Add(time.Duration(graceMinutes) * time.Minute)
	if localIn.After(threshold) {
		return int(localIn.Sub(shiftStart).Minutes())
	}
	return 0
}

func calculateEarlyLeaveMinutes(checkOut time.Time, workDate time.Time, shift *shiftmodels.Shift, loc *time.Location) int {
	sh, sm, ok1 := parseShiftClock(shift.StartTime)
	eh, em, ok2 := parseShiftClock(shift.EndTime)
	if !ok1 || !ok2 {
		return 0
	}
	localOut := checkOut.In(loc)
	shiftStart := time.Date(workDate.Year(), workDate.Month(), workDate.Day(), sh, sm, 0, 0, loc)
	shiftEnd := time.Date(workDate.Year(), workDate.Month(), workDate.Day(), eh, em, 0, 0, loc)
	if shiftEnd.Before(shiftStart) {
		shiftEnd = shiftEnd.AddDate(0, 0, 1)
	}
	if localOut.Before(shiftEnd) {
		return int(shiftEnd.Sub(localOut).Minutes())
	}
	return 0
}
