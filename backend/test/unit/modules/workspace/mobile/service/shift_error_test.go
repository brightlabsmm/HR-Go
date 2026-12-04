package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	attendancemodels "hrgo/backend/internal/modules/workspace/attendance/models"
	"hrgo/backend/internal/modules/workspace/mobile/models"
	"hrgo/backend/internal/modules/workspace/mobile/request"
	"hrgo/backend/internal/modules/workspace/mobile/service"
	"hrgo/backend/internal/shared/security"
)

// A failed shift lookup must not be treated as "no shift": that would save the
// punch without late or early-leave detection.
func TestMobileService_ShiftLookupFailureSavesNothing(t *testing.T) {
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	checkedIn := now.Add(-time.Hour)
	open := []attendancemodels.AttendanceRecord{{ID: "rec-1", AttendanceDate: today, CheckIn: &checkedIn}}
	newService := func(repo *mockMobileRepo) service.Service {
		repo.shiftErr = errors.New("db down")
		return service.New(repo, security.NewTokenManager("test-secret"))
	}
	ctx := context.Background()

	repo := &mockMobileRepo{}
	if _, appErr := newService(repo).CheckIn(ctx, "org-1", "emp-1", request.MobilePunchRequest{}); appErr == nil || len(repo.records) != 0 {
		t.Errorf("check-in: err=%v records=%+v", appErr, repo.records)
	}

	repo = &mockMobileRepo{records: append([]attendancemodels.AttendanceRecord(nil), open...)}
	if _, appErr := newService(repo).CheckOut(ctx, "org-1", "emp-1", request.MobilePunchRequest{}); appErr == nil {
		t.Error("check-out: expected an error")
	}

	for _, eventType := range []string{"CHECK_IN", "CHECK_OUT"} {
		repo = &mockMobileRepo{offlineEvents: map[string]*models.OfflineAttendanceEvent{}}
		if eventType == "CHECK_OUT" {
			repo.records = append(repo.records, open...)
		}
		before := len(repo.records)
		res, appErr := newService(repo).SyncOfflinePunches(ctx, "org-1", "emp-1", request.MobileSyncRequest{
			Events: []request.OfflineEventRequest{{LocalEventID: "ev-1", EventType: eventType, LocalEventTime: now}},
		})
		if appErr != nil {
			t.Fatalf("sync %s: %v", eventType, appErr)
		}
		if res.Results[0].ResultStatus != "REJECTED" || res.FailedCount != 1 || len(repo.records) != before {
			t.Errorf("sync %s: results=%+v records=%+v", eventType, res.Results, repo.records)
		}
		// The event must stay unsynced so the client can retry it.
		if ev := repo.offlineEvents["ev-1"]; ev != nil && ev.SyncStatus == "SYNCED" {
			t.Errorf("sync %s: event was marked synced", eventType)
		}
	}
}
