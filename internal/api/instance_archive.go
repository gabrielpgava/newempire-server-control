package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/go-chi/chi/v5"
)

type instanceArchiveRequest struct {
	Confirm bool   `json:"confirm"`
	Owner   string `json:"owner,omitempty"`
}

func (a *App) archiveInstance(w http.ResponseWriter, r *http.Request) {
	var body instanceArchiveRequest
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	if !body.Confirm {
		fail(w, 400, errors.New("archiving an instance requires explicit confirmation"))
		return
	}
	body.Owner = session(r).User.ID
	a.enqueue(w, r, instance(r).ID, "instance_archive", body)
}

func (a *App) restoreArchivedInstance(w http.ResponseWriter, r *http.Request) {
	var body instanceArchiveRequest
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	if !body.Confirm {
		fail(w, 400, errors.New("restoring an archived instance requires explicit confirmation"))
		return
	}
	id := chi.URLParam(r, "instanceID")
	if !model.ValidID(id) {
		fail(w, 400, errors.New("invalid instance identifier"))
		return
	}
	archived, err := a.Instances.Get(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, 404, errors.New("archived instance not found"))
		return
	}
	if err != nil {
		fail(w, 500, errors.New("could not read archived instance"))
		return
	}
	if archived.ArchivedAt == nil {
		fail(w, 409, errors.New("instance is already active"))
		return
	}
	body.Owner = session(r).User.ID
	a.enqueue(w, r, id, "instance_restore", body)
}

func (a *App) registerArchiveJobs() {
	a.Jobs.Register("instance_archive", 0, a.runArchiveJob)
	a.Jobs.Register("instance_restore", 0, a.runArchiveRestoreJob)
}

func (a *App) runArchiveJob(ctx context.Context, task *jobs.Task, raw json.RawMessage) (any, error) {
	var body instanceArchiveRequest
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	if !body.Confirm {
		return nil, errors.New("archiving an instance requires explicit confirmation")
	}
	instance, err := a.Instances.Get(ctx, task.Job.InstanceID)
	if err != nil {
		return nil, err
	}
	if instance.ArchivedAt != nil {
		return nil, errors.New("instance is already archived")
	}
	if err := a.checkRestorePending(ctx, instance.ID); err != nil {
		return nil, err
	}
	if err := task.Progress(ctx, 2, "Checking runtime and recovery state"); err != nil {
		return nil, err
	}
	status, err := a.runtimeStatus(ctx, instance)
	if err != nil {
		return nil, err
	}
	if status.PID > 0 || status.Ready {
		if err := a.stopMinecraft(ctx, instance); err != nil {
			return nil, fmt.Errorf("stop Minecraft before archiving: %w", err)
		}
	}
	if err := a.assertStopped(ctx, instance); err != nil {
		return nil, err
	}
	if err := task.Progress(ctx, 5, "Creating and verifying a local safety backup"); err != nil {
		return nil, err
	}
	backup, err := a.safetyBackup(ctx, task, instance, "Verified safety backup before archiving")
	if err != nil {
		return nil, fmt.Errorf("instance remains active but Minecraft remains stopped because its safety backup was not verified: %w", err)
	}
	if err := task.Progress(ctx, 88, "Recording archive state and cancelling queued work"); err != nil {
		return nil, err
	}
	if err := task.CommitBarrier(ctx); err != nil {
		return nil, err
	}
	archivedAt := time.Now().UTC().Truncate(time.Second)
	instance.ArchivedAt = &archivedAt
	instance.ArchiveBackupID = backup.ID
	if err := a.commitArchive(ctx, task.Job.ID, instance, body.Owner); err != nil {
		return nil, err
	}
	return map[string]any{
		"instance":   instance,
		"backup":     a.backupWire(ctx, instance.ID, backup),
		"state":      "archived",
		"reversible": true,
	}, nil
}

func (a *App) commitArchive(ctx context.Context, jobID string, instance model.Instance, owner string) error {
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := a.Instances.UpdateTx(ctx, tx, instance); err != nil {
		return err
	}
	now := time.Now().Unix()
	if _, err := tx.ExecContext(ctx, "UPDATE jobs SET state='cancelled',error='Instance archived; restore it before retrying.',cancellable=0,finished_at=? WHERE instance_id=? AND state='queued' AND id<>?", now, instance.ID, jobID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO audit(time,user_id,action,instance_id,detail) VALUES(?,?,?,?,?)", now, owner, "instance.archive", instance.ID, "Archived after verifying safety backup "+instance.ArchiveBackupID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	a.Jobs.Revision.Add(1)
	return nil
}

func (a *App) runArchiveRestoreJob(ctx context.Context, task *jobs.Task, raw json.RawMessage) (any, error) {
	var body instanceArchiveRequest
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	if !body.Confirm {
		return nil, errors.New("restoring an archived instance requires explicit confirmation")
	}
	instance, err := a.Instances.Get(ctx, task.Job.InstanceID)
	if err != nil {
		return nil, err
	}
	if instance.ArchivedAt == nil || !model.ValidID(instance.ArchiveBackupID) {
		return nil, errors.New("instance has no verified archive to restore")
	}
	if err := a.checkRestorePending(ctx, instance.ID); err != nil {
		return nil, err
	}
	if err := task.Progress(ctx, 5, "Verifying retained instance root and archive backup"); err != nil {
		return nil, err
	}
	if err := a.Instances.Validate(instance); err != nil {
		return nil, fmt.Errorf("retained instance root cannot be restored: %w", err)
	}
	storage, err := a.backupRoot(instance.ID)
	if err != nil {
		return nil, err
	}
	_, verifyErr := backups.Verify(ctx, storage, instance.ArchiveBackupID, nil)
	closeErr := storage.Close()
	if err := errors.Join(verifyErr, closeErr); err != nil {
		return nil, fmt.Errorf("archived safety backup is not verifiable: %w", err)
	}
	status, err := a.runtimeStatus(ctx, instance)
	if err != nil {
		return nil, err
	}
	if status.PID > 0 || status.Ready {
		if err := a.stopMinecraft(ctx, instance); err != nil {
			return nil, fmt.Errorf("stop Minecraft before restoring its panel state: %w", err)
		}
	}
	if err := a.assertStopped(ctx, instance); err != nil {
		return nil, err
	}
	if err := task.Progress(ctx, 90, "Returning the retained instance to active administration"); err != nil {
		return nil, err
	}
	if err := task.CommitBarrier(ctx); err != nil {
		return nil, err
	}
	backupID := instance.ArchiveBackupID
	instance.ArchivedAt = nil
	instance.ArchiveBackupID = ""
	if err := a.commitArchiveRestore(ctx, instance, body.Owner); err != nil {
		return nil, err
	}
	return map[string]any{"instance": instance, "backup_id": backupID, "state": "active", "minecraft_started": false}, nil
}

func (a *App) commitArchiveRestore(ctx context.Context, instance model.Instance, owner string) error {
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := a.Instances.UpdateTx(ctx, tx, instance); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO audit(time,user_id,action,instance_id,detail) VALUES(?,?,?,?,?)", time.Now().Unix(), owner, "instance.restore_archive", instance.ID, "Restored retained instance without starting Minecraft"); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	a.Jobs.Revision.Add(1)
	return nil
}
