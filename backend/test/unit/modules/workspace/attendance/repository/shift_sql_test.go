package repository_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"hrgo/backend/internal/modules/workspace/attendance/repository"
)

type sqlRecorder struct {
	logger.Interface
	statements []string
}

func (r *sqlRecorder) Trace(_ context.Context, _ time.Time, fc func() (string, int64), _ error) {
	sql, _ := fc()
	r.statements = append(r.statements, sql)
}

// shifts has no branch_name column; the model's read-only field must not be
// selected from it. DryRun builds the real SQL without connecting.
func TestGetAssignedShiftSelectsOnlyShiftColumns(t *testing.T) {
	rec := &sqlRecorder{Interface: logger.Discard}
	db, err := gorm.Open(postgres.Open("host=127.0.0.1 port=1 user=x dbname=x sslmode=disable"), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
		Logger:               rec,
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := repository.New(db).GetAssignedShift(context.Background(), "org-1", "emp-1", time.Now()); err != nil {
		t.Fatal(err)
	}
	if len(rec.statements) == 0 {
		t.Fatal("no SQL recorded")
	}
	sql := rec.statements[0]
	if strings.Contains(sql, "branch_name") {
		t.Fatalf("query selects a column shifts does not have: %s", sql)
	}
	if !strings.Contains(sql, "a.organization_id = 'org-1'") {
		t.Fatalf("query is missing the tenant filter: %s", sql)
	}
}
