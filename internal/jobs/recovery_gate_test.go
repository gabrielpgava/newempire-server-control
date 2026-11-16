package jobs

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/gabrielpgava/newempire-server-control/internal/database"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func TestClaimBlocksInstanceWorkWhileOnlineBackupRecoveryIsPending(t *testing.T) {
	ctx := context.Background()
	db, err := database.Open(filepath.Join(t.TempDir(), "panel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	engine := New(db)
	engine.Register("instance_work", 0, func(context.Context, *Task, json.RawMessage) (any, error) { return nil, nil })
	engine.Register("backup_save_reconcile", 0, func(context.Context, *Task, json.RawMessage) (any, error) { return nil, nil })
	instanceID := model.NewID()
	if _, err := engine.Enqueue(ctx, instanceID, "instance_work", map[string]bool{"write": true}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO settings(key,value) VALUES(?,?)", "backup-save-off:"+instanceID, `{"backup_job_id":"interrupted"}`); err != nil {
		t.Fatal(err)
	}

	if _, err := engine.claim(ctx, ""); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("instance work was claimed while save recovery was pending: %v", err)
	}
	recovery, err := engine.Enqueue(ctx, instanceID, "backup_save_reconcile", map[string]bool{"automatic": true}, "", 100)
	if err != nil {
		t.Fatal(err)
	}
	claimedRecovery, err := engine.claim(ctx, recovery.ID)
	if err != nil || claimedRecovery.State != "running" {
		t.Fatalf("save recovery could not run through the instance gate: %+v %v", claimedRecovery, err)
	}
	if _, err := engine.claim(ctx, ""); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("another instance job overlapped active save recovery: %v", err)
	}
	if _, err := db.ExecContext(ctx, "UPDATE jobs SET state='succeeded' WHERE id=?", recovery.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM settings WHERE key=?", "backup-save-off:"+instanceID); err != nil {
		t.Fatal(err)
	}
	job, err := engine.claim(ctx, "")
	if err != nil || job.State != "running" {
		t.Fatalf("instance work stayed blocked after save recovery completed: %+v err=%v", job, err)
	}
}
