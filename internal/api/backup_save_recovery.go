package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

const backupSaveRecoveryKind = "backup_save_reconcile"

type backupSaveRecoveryRecord struct {
	BackupJobID     string `json:"backup_job_id"`
	OwnerID         string `json:"owner_id,omitempty"`
	StartedAt       int64  `json:"started_at"`
	NoAutomaticStop bool   `json:"no_automatic_stop,omitempty"`
}

type backupSaveRecoveryRequest struct {
	Confirm   bool   `json:"confirm"`
	Automatic bool   `json:"automatic,omitempty"`
	OwnerID   string `json:"owner_id,omitempty"`
}

type backupSaveRecoveryView struct {
	Pending       bool   `json:"pending"`
	BackupJobID   string `json:"backup_job_id,omitempty"`
	RecoveryJobID string `json:"recovery_job_id,omitempty"`
}

func backupSaveRecoveryKey(id string) string {
	return "backup-save-off:" + id
}

func (a *App) backupSaveRecoveryState(ctx context.Context, id string) (backupSaveRecoveryRecord, bool, error) {
	var record backupSaveRecoveryRecord
	var raw string
	err := a.DB.QueryRowContext(ctx, "SELECT value FROM settings WHERE key=?", backupSaveRecoveryKey(id)).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return record, false, nil
	}
	if err != nil {
		return record, false, fmt.Errorf("read online backup save recovery state: %w", err)
	}
	if err := json.Unmarshal([]byte(raw), &record); err != nil {
		return record, true, fmt.Errorf("decode online backup save recovery state: %w", err)
	}
	return record, true, nil
}

func (a *App) instanceCanRunJobs(ctx context.Context, id string) (bool, error) {
	active, err := a.Instances.IsActive(ctx, id)
	if err != nil || !active {
		return active, err
	}
	_, pending, err := a.backupSaveRecoveryState(ctx, id)
	return !pending, err
}

func jobForClient(job jobs.Job) jobs.Job {
	if job.Kind == backupSaveRecoveryKind && (job.State == "queued" || job.State == "running") {
		job.State = "recovering"
		job.Cancellable = false
	}
	if job.Kind == "runtime" && job.State == "interrupted" && job.Step == jobs.AwaitingVerificationStep {
		job.State = "recovering"
		job.Cancellable = false
	}
	return job
}

func (a *App) queuePendingBackupSaveRecoveries(ctx context.Context) error {
	rows, err := a.DB.QueryContext(ctx, "SELECT key FROM settings WHERE key LIKE ? ORDER BY key", "backup-save-off:%")
	if err != nil {
		return err
	}
	instanceIDs := []string{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			rows.Close()
			return err
		}
		id := strings.TrimPrefix(key, "backup-save-off:")
		if !model.ValidID(id) {
			rows.Close()
			return errors.New("invalid instance identifier in backup save recovery state")
		}
		instanceIDs = append(instanceIDs, id)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, id := range instanceIDs {
		var queued bool
		if err := a.DB.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM jobs WHERE instance_id=? AND kind=? AND state IN ('queued','running'))", id, backupSaveRecoveryKind).Scan(&queued); err != nil {
			return err
		}
		if queued {
			continue
		}
		request := backupSaveRecoveryRequest{Confirm: true, Automatic: true, OwnerID: "system:backup-recovery"}
		if _, err := a.Jobs.Enqueue(ctx, id, backupSaveRecoveryKind, request, "", 100); err != nil {
			return fmt.Errorf("queue Minecraft save recovery for instance %s: %w", id, err)
		}
	}
	return nil
}

func (a *App) backupSaveRecoveryStatus(w http.ResponseWriter, r *http.Request) {
	id := instance(r).ID
	record, pending, err := a.backupSaveRecoveryState(r.Context(), id)
	if err != nil {
		fail(w, 503, errors.New("could not read Minecraft save recovery state"))
		return
	}
	view := backupSaveRecoveryView{Pending: pending, BackupJobID: record.BackupJobID}
	if pending {
		err := a.DB.QueryRowContext(r.Context(), "SELECT id FROM jobs WHERE instance_id=? AND kind=? AND state IN ('queued','running') ORDER BY created_at DESC,rowid DESC LIMIT 1", id, backupSaveRecoveryKind).Scan(&view.RecoveryJobID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			fail(w, 503, errors.New("could not read the save recovery job"))
			return
		}
	}
	respond(w, 200, view)
}

func (a *App) recoverBackupSaving(w http.ResponseWriter, r *http.Request) {
	var body backupSaveRecoveryRequest
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	if !body.Confirm {
		fail(w, 400, errors.New("Minecraft save recovery requires explicit confirmation"))
		return
	}
	_, pending, err := a.backupSaveRecoveryState(r.Context(), instance(r).ID)
	if err != nil {
		fail(w, 503, errors.New("could not read Minecraft save recovery state"))
		return
	}
	if !pending {
		fail(w, 409, errors.New("no Minecraft save recovery is pending"))
		return
	}
	body.OwnerID = session(r).User.ID
	body.Automatic = false
	a.enqueue(w, r, instance(r).ID, backupSaveRecoveryKind, body)
}

func (a *App) registerBackupSaveRecoveryJob() {
	a.Jobs.Register(backupSaveRecoveryKind, 0, a.runBackupSaveRecoveryJob)
}

func (a *App) runBackupSaveRecoveryJob(ctx context.Context, task *jobs.Task, raw json.RawMessage) (any, error) {
	var request backupSaveRecoveryRequest
	if err := json.Unmarshal(raw, &request); err != nil {
		return nil, err
	}
	if !request.Automatic && !request.Confirm {
		return nil, errors.New("Minecraft save recovery requires explicit confirmation")
	}
	instance, err := a.Instances.Get(ctx, task.Job.InstanceID)
	if err != nil {
		return nil, err
	}
	record, pending, err := a.backupSaveRecoveryState(ctx, instance.ID)
	if err != nil {
		return nil, err
	}
	if !pending {
		return map[string]any{"state": "active", "save_recovery": "not pending"}, nil
	}
	if err := task.Progress(ctx, 5, "Checking Minecraft save state after the interrupted backup"); err != nil {
		return nil, err
	}
	if err := task.CommitBarrier(ctx); err != nil {
		return nil, err
	}
	method, err := a.restoreOnlineBackupSaving(ctx, instance, !request.Automatic || !record.NoAutomaticStop)
	if err != nil {
		if request.Automatic && record.NoAutomaticStop {
			a.notify(ctx, "backup_failed", instance.ID, record.BackupJobID)
		}
		return nil, err
	}
	actor := request.OwnerID
	if actor == "" {
		actor = record.OwnerID
	}
	if actor == "" {
		actor = "system:backup-recovery"
	}
	if err := a.finishBackupSaveRecovery(ctx, instance.ID, record, actor, task.Job.ID, method); err != nil {
		return nil, err
	}
	return map[string]any{
		"instance":              instance,
		"backup_job_id":         record.BackupJobID,
		"save_recovery":         method,
		"minecraft_started":     false,
		"interrupted_job_state": "failed",
	}, nil
}
