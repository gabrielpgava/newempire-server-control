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

func TestRuntimeUpdateRemainsInterruptedUntilStartupVerification(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "panel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	engine := New(db)
	engine.Register("runtime", 0, func(ctx context.Context, task *Task, _ json.RawMessage) (any, error) {
		if err := task.Progress(ctx, 90, AwaitingVerificationStep); err != nil {
			return nil, err
		}
		if err := task.CommitBarrier(ctx); err != nil {
			return nil, err
		}
		return map[string]string{"health": "pending"}, ErrAwaitingVerification
	})
	queued, err := engine.Enqueue(t.Context(), model.NewID(), "runtime", nil, "", 0)
	if err != nil {
		t.Fatal(err)
	}

	job, err := engine.RunOne(t.Context(), queued.ID)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Health string `json:"health"`
	}
	if err := json.Unmarshal(job.Result, &result); err != nil {
		t.Fatal(err)
	}
	if job.State != "interrupted" || job.Step != AwaitingVerificationStep || job.FinishedAt.Valid || job.Cancellable || result.Health != "pending" {
		t.Fatalf("runtime update was not left pending verification: %+v", job)
	}
}

func TestReconcileInterruptedRuntimeUsesPendingVerificationState(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "panel.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	engine := New(db)
	engine.Register("runtime", 0, func(context.Context, *Task, json.RawMessage) (any, error) { return nil, nil })
	instanceID := model.NewID()
	queued, err := engine.Enqueue(t.Context(), instanceID, "runtime", nil, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "UPDATE jobs SET state='running',step='Applying runtime' WHERE id=?", queued.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "INSERT INTO settings(key,value) VALUES(?,?)", "runtime-pending:"+instanceID, `{}`); err != nil {
		t.Fatal(err)
	}

	if err := engine.ReconcileInterrupted(t.Context()); err != nil {
		t.Fatal(err)
	}
	job, err := engine.Get(t.Context(), queued.ID)
	if err != nil {
		t.Fatal(err)
	}
	if job.State != "interrupted" || job.Step != AwaitingVerificationStep || job.Error != "" || job.Cancellable || job.FinishedAt.Valid {
		t.Fatalf("restart lost the pending runtime verification: %+v", job)
	}
}

func TestRuntimePendingGateProtectsMutationsButAllowsRecoveryAndMaintenance(t *testing.T) {
	cases := []struct {
		name    string
		kind    string
		blocked bool
	}{
		{name: "blocks file mutation", kind: "file", blocked: true},
		{name: "blocks duplication", kind: "instance_duplicate", blocked: true},
		{name: "blocks partial content rollback", kind: "recovery_content", blocked: true},
		{name: "blocks unrelated filesystem recovery", kind: "recovery_filesystem", blocked: true},
		{name: "allows start", kind: "start"},
		{name: "allows runtime recovery", kind: "recovery_runtime"},
		{name: "allows restore reconciliation", kind: "restore_reconcile"},
		{name: "allows save reconciliation", kind: "backup_save_reconcile"},
		{name: "allows retention", kind: "retention"},
		{name: "allows backup verification", kind: "backup_verify"},
		{name: "allows offsite fetch", kind: "offsite_fetch"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, err := database.Open(filepath.Join(t.TempDir(), "panel.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			engine := New(db)
			for _, kind := range []string{"file", "instance_duplicate", "start", "recovery_runtime", "recovery_content", "recovery_filesystem", "restore_reconcile", "backup_save_reconcile", "retention", "backup_verify", "offsite_fetch"} {
				engine.Register(kind, 0, func(context.Context, *Task, json.RawMessage) (any, error) { return nil, nil })
			}
			instanceID := model.NewID()
			queued, err := engine.Enqueue(t.Context(), instanceID, tc.kind, nil, "", 0)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.ExecContext(t.Context(), "INSERT INTO settings(key,value) VALUES(?,?)", "runtime-pending:"+instanceID, `{}`); err != nil {
				t.Fatal(err)
			}

			claimed, err := engine.claim(t.Context(), queued.ID)
			if tc.blocked {
				if !errors.Is(err, sql.ErrNoRows) {
					t.Fatalf("instance mutation passed the runtime-recovery gate: %+v %v", claimed, err)
				}
				return
			}
			if err != nil || claimed.State != "running" {
				t.Fatalf("safe recovery/maintenance job could not run: %+v %v", claimed, err)
			}
		})
	}
}
