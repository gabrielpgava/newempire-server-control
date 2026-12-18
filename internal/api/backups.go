package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/go-chi/chi/v5"
)

func (a *App) backupRoot(id string) (*os.Root, error) {
	if !model.ValidID(id) {
		return nil, errors.New("invalid instance identifier")
	}
	parent, err := os.OpenRoot(a.Config.BackupDir)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	if err := parent.Mkdir(id, 0700); err != nil && !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	return parent.OpenRoot(id)
}
func (a *App) backupWire(ctx context.Context, id string, b backups.Backup) map[string]any {
	var note string
	a.setting(ctx, "backup-note:"+id+":"+b.ID, &note)
	var remote any
	a.setting(ctx, "backup-remote:"+id+":"+b.ID, &remote)
	return map[string]any{"id": b.ID, "instance_id": id, "created_at": b.CreatedAt.Unix(), "size": b.Bytes, "sha256": b.ArchiveSHA256, "note": note, "verified": true, "offsite": remote, "local": true}
}
func (a *App) listBackups(w http.ResponseWriter, r *http.Request) {
	root, err := a.backupRoot(instance(r).ID)
	if err != nil {
		fail(w, 500, err)
		return
	}
	defer root.Close()
	all, err := backups.List(r.Context(), root)
	if err != nil {
		fail(w, 500, err)
		return
	}
	out := []map[string]any{}
	for _, b := range all {
		out = append(out, a.backupWire(r.Context(), instance(r).ID, b))
	}
	remote, err := a.remoteBackups(r.Context(), instance(r).ID)
	if err != nil {
		fail(w, 500, err)
		return
	}
	for _, record := range remote {
		found := false
		for _, b := range all {
			if b.ID == record.Backup.ID {
				found = true
				break
			}
		}
		if !found {
			wire := a.backupWire(r.Context(), instance(r).ID, record.Backup)
			wire["local"] = false
			out = append(out, wire)
		}
	}
	respond(w, 200, out)
}

type backupRequest struct {
	Note      string            `json:"note"`
	Online    bool              `json:"online"`
	Format    string            `json:"format,omitempty"`
	Confirm   bool              `json:"confirm,omitempty"`
	OwnerID   string            `json:"owner_id,omitempty"`
	ProfileID string            `json:"profile_id,omitempty"`
	Selection backups.Selection `json:"selection,omitempty"`
}

type backupJobRequest struct {
	backupRequest
	Scheduled bool `json:"scheduled"`
}

func (a *App) createBackup(w http.ResponseWriter, r *http.Request) {
	var body backupRequest
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	if len(body.Note) > 1000 {
		fail(w, 400, errors.New("backup note must not exceed 1000 bytes"))
		return
	}
	if body.Format != "" && body.Format != "zip" && body.Format != "tar.zst" {
		fail(w, 400, errors.New("backup format must be zip or tar.zst"))
		return
	}
	if body.ProfileID != "" {
		if body.Selection.Selective() {
			fail(w, 400, errors.New("choose either a saved backup profile or an ad hoc path selection"))
			return
		}
		profiles, err := a.loadBackupProfiles(r.Context(), instance(r).ID)
		if err != nil {
			fail(w, http.StatusInternalServerError, errors.New("could not load backup profiles"))
			return
		}
		index := slices.IndexFunc(profiles, func(profile backupProfile) bool { return profile.ID == body.ProfileID })
		if index < 0 {
			fail(w, http.StatusBadRequest, errors.New("selected backup profile no longer exists"))
			return
		}
		body.Selection = profiles[index].Selection
	} else if body.Selection.Selective() {
		validated, err := a.validateBackupProfile(instance(r), backupProfile{Name: "ad hoc selection", Selection: body.Selection})
		if err != nil {
			fail(w, http.StatusBadRequest, err)
			return
		}
		body.Selection = validated.Selection
	}
	body.OwnerID = session(r).User.ID
	a.enqueue(w, r, instance(r).ID, "backup", body)
}
func (a *App) downloadBackup(w http.ResponseWriter, r *http.Request) {
	root, err := a.backupRoot(instance(r).ID)
	if err != nil {
		fail(w, 500, err)
		return
	}
	defer root.Close()
	f, b, err := backups.Open(root, chi.URLParam(r, "backupID"))
	if err != nil {
		fail(w, 404, errors.New("verified backup record not found"))
		return
	}
	defer f.Close()
	name := b.ID + "." + string(b.Format)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, name, b.CreatedAt, f)
}
func (a *App) previewBackup(w http.ResponseWriter, r *http.Request) {
	root, err := a.backupRoot(instance(r).ID)
	if err != nil {
		fail(w, 500, err)
		return
	}
	defer root.Close()
	id := chi.URLParam(r, "backupID")
	archive, backup, err := backups.Open(root, id)
	if err != nil {
		fail(w, 404, errors.New("verified backup record not found"))
		return
	}
	if err := archive.Close(); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not close backup archive"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	manifest, err := backups.Verify(ctx, root, id, nil)
	if err != nil {
		fail(w, 400, err)
		return
	}
	if _, err := a.backupInstance(ctx, root, id, instance(r)); err != nil {
		fail(w, 400, err)
		return
	}
	currentRoot, err := a.Instances.OpenRoot(instance(r).Root)
	if err != nil {
		fail(w, http.StatusServiceUnavailable, errors.New("could not inspect current instance data for the restore preview"))
		return
	}
	defer currentRoot.Close()
	current, err := treeStatManifest(ctx, currentRoot, "")
	if err != nil {
		fail(w, http.StatusServiceUnavailable, errors.New("could not inspect current instance data for the restore preview"))
		return
	}
	respond(w, http.StatusOK, restorePreviewResponse(backup, manifest, current))
}

func (a *App) backupInstance(ctx context.Context, storage *os.Root, id string, current model.Instance) (model.Instance, error) {
	return a.backupInstanceMetadata(ctx, storage, id, current, false)
}

func sameBackupInstance(restored, current model.Instance) bool {
	return restored.ID == current.ID && restored.Root == current.Root && restored.Port == current.Port && restored.RCONPort == current.RCONPort && restored.Adopted == current.Adopted
}

func (a *App) backupInstanceMetadata(ctx context.Context, storage *os.Root, id string, current model.Instance, allowMissing bool) (model.Instance, error) {
	if !model.ValidID(id) {
		return model.Instance{}, errors.New("invalid backup identifier")
	}
	metadata, err := files.ReadText(ctx, storage, id+".instance.json", 1<<20)
	if err != nil {
		return model.Instance{}, fmt.Errorf("portable instance metadata is unavailable; no restore was applied: %w", err)
	}
	var restored model.Instance
	if err := json.Unmarshal([]byte(metadata), &restored); err != nil {
		return model.Instance{}, fmt.Errorf("invalid portable instance metadata: %w", err)
	}
	if !sameBackupInstance(restored, current) {
		return model.Instance{}, errors.New("snapshot identity, directory, ports, or ownership mode differs from this instance; no restore was applied")
	}
	validate := a.Instances.Validate
	if allowMissing {
		validate = a.Instances.ValidateForRecovery
	}
	if err := validate(restored); err != nil {
		return model.Instance{}, fmt.Errorf("snapshot instance configuration failed preflight: %w", err)
	}
	restored.RCONSecret = current.RCONSecret
	return restored, nil
}
func (a *App) verifyBackup(w http.ResponseWriter, r *http.Request) {
	a.queueBackupOperation(w, r, "backup_verify")
}

func (a *App) queueBackupOperation(w http.ResponseWriter, r *http.Request, kind string) {
	id := chi.URLParam(r, "backupID")
	if !model.ValidID(id) {
		fail(w, 400, errors.New("invalid backup identifier"))
		return
	}
	a.enqueue(w, r, instance(r).ID, kind, map[string]string{"backup_id": id})
}
func (a *App) restoreBackup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Confirm     bool   `json:"confirm"`
		PreviewHash string `json:"preview_hash"`
	}
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	if !body.Confirm {
		fail(w, 400, errors.New("restoring world progress requires explicit administrator confirmation"))
		return
	}
	if len(body.PreviewHash) != 64 {
		fail(w, http.StatusBadRequest, errors.New("restore requires a current preview of the exact affected paths"))
		return
	}
	id := chi.URLParam(r, "backupID")
	if !model.ValidID(id) {
		fail(w, 400, errors.New("invalid backup identifier"))
		return
	}
	a.enqueue(w, r, instance(r).ID, "restore", map[string]string{"backup_id": id, "preview_hash": body.PreviewHash})
}

func (a *App) safetyBackup(ctx context.Context, t *jobs.Task, i model.Instance, note string) (backups.Backup, error) {
	if err := a.prepareOffline(ctx, i); err != nil {
		return backups.Backup{}, err
	}
	return a.createLocalBackup(ctx, t, i, note, backups.ZIP, backups.Selection{})
}
func (a *App) createLocalBackup(ctx context.Context, t *jobs.Task, i model.Instance, note string, format backups.Format, selection backups.Selection) (backups.Backup, error) {
	b, err := a.captureLocalBackup(ctx, t, i, format, selection)
	if err != nil {
		return b, err
	}
	return b, a.saveBackupMetadata(ctx, i, b, note)
}

func (a *App) captureLocalBackup(ctx context.Context, t *jobs.Task, i model.Instance, format backups.Format, selection backups.Selection) (backups.Backup, error) {
	root, err := a.Instances.OpenRoot(i.Root)
	if err != nil {
		return backups.Backup{}, err
	}
	defer root.Close()
	storage, err := a.backupRoot(i.ID)
	if err != nil {
		return backups.Backup{}, err
	}
	defer storage.Close()
	selection, err = selection.Normalize()
	if err != nil {
		return backups.Backup{}, err
	}
	var plannedBytes int64
	plannedEntries := 0
	err = files.Walk(ctx, root, ".", func(name string, info fs.FileInfo) error {
		if name == "." || !selection.ArchiveEntry(name) {
			return nil
		}
		if plannedEntries >= 99998 || info.Size() < 0 || info.Size() > 32<<30 || (!info.IsDir() && info.Size() > (128<<30)-plannedBytes) {
			return files.ErrTooLarge
		}
		plannedEntries++
		if !info.IsDir() {
			plannedBytes += info.Size()
		}
		return nil
	})
	if err != nil {
		return backups.Backup{}, err
	}
	if err := ensureSpace(storage, plannedBytes+int64(plannedEntries)*1024); err != nil {
		return backups.Backup{}, err
	}
	backupCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	last := time.Time{}
	progress := func(bytes int64) {
		if time.Since(last) < time.Second {
			return
		}
		last = time.Now()
		percent := 10
		if plannedBytes > 0 {
			percent = 10 + int(min(bytes*65/plannedBytes, 65))
		}
		if err := t.Progress(backupCtx, percent, fmt.Sprintf("Archived %d of %d bytes; verification follows", bytes, plannedBytes)); err != nil {
			cancel()
		}
	}
	return backups.CreateSelected(backupCtx, root, storage, format, selection, progress)
}

func (a *App) saveBackupMetadata(ctx context.Context, i model.Instance, b backups.Backup, note string) error {
	storage, err := a.backupRoot(i.ID)
	if err != nil {
		return err
	}
	defer storage.Close()
	if err := a.saveSetting(ctx, "backup-note:"+i.ID+":"+b.ID, note); err != nil {
		return fmt.Errorf("backup is verified locally but its note could not be saved: %w", err)
	}
	metadata, err := json.Marshal(i)
	if err != nil {
		return err
	}
	if err := files.WriteText(ctx, storage, b.ID+".instance.json", string(metadata), 1<<20); err != nil {
		return fmt.Errorf("archive is verified but portable instance metadata could not be saved: %w", err)
	}
	return nil
}

type onlineBackupSource interface {
	CaptureBackup(context.Context, model.Instance, backups.Selection, func(io.Reader) error) error
}

func (a *App) captureOnlineBackup(ctx context.Context, source onlineBackupSource, i model.Instance, format backups.Format, selection backups.Selection, resume func() error) (backups.Backup, error) {
	storage, err := a.backupRoot(i.ID)
	if err != nil {
		return backups.Backup{}, err
	}
	defer storage.Close()
	return backups.CreateCaptured(ctx, storage, format, selection, nil, func(consume func(io.Reader) error) error {
		err := source.CaptureBackup(ctx, i, selection, consume)
		return errors.Join(err, resume())
	})
}
func (a *App) registerBackupJobs() {
	a.Jobs.Register("backup_offline", 0, func(ctx context.Context, t *jobs.Task, raw json.RawMessage) (any, error) {
		var body struct {
			Note string `json:"note"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, err
		}
		if len(body.Note) > 1000 {
			return nil, errors.New("backup note must not exceed 1000 bytes")
		}
		i, err := a.Instances.Get(ctx, t.Job.InstanceID)
		if err != nil {
			return nil, err
		}
		b, err := a.safetyBackup(ctx, t, i, body.Note)
		return map[string]any{"backup": b, "state": "offline"}, err
	})
	a.Jobs.Register("backup", 0, func(ctx context.Context, t *jobs.Task, raw json.RawMessage) (result any, err error) {
		var body backupJobRequest
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, err
		}
		if body.Scheduled {
			defer func() {
				if err != nil {
					alertCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
					defer cancel()
					a.notify(alertCtx, "backup_failed", t.Job.InstanceID, t.Job.ID)
				}
			}()
		}
		i, err := a.Instances.Get(ctx, t.Job.InstanceID)
		if err != nil {
			return nil, err
		}
		if err := a.checkRestorePending(ctx, i.ID); err != nil {
			return nil, err
		}
		status, err := a.runtimeStatus(ctx, i)
		if err != nil {
			return nil, err
		}
		if err := t.Progress(ctx, 2, "Checking runtime and backup policy"); err != nil {
			return nil, err
		}
		wasRunning := status.PID > 0 || status.Ready
		if body.Scheduled {
			body.Online = status.Ready
			if !body.Online && (wasRunning || (status.State != "offline" && status.State != "crashed")) {
				return nil, errors.New("scheduled backup requires a stopped Minecraft server or a ready server with authenticated RCON; Minecraft was not stopped")
			}
		}
		resumeSaving := func() error { return nil }
		if body.Online {
			if !status.Ready {
				return nil, errors.New("online backup requires a ready Minecraft server with authenticated RCON")
			}
			recovery := backupSaveRecoveryRecord{BackupJobID: t.Job.ID, OwnerID: body.OwnerID, StartedAt: time.Now().Unix(), NoAutomaticStop: body.Scheduled}
			if err := a.saveSetting(ctx, backupSaveRecoveryKey(i.ID), recovery); err != nil {
				return nil, fmt.Errorf("persist Minecraft save recovery state before save-off: %w", err)
			}
			resumeSaving = sync.OnceValue(func() error {
				cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
				defer cancel()
				method, recoveryErr := a.restoreOnlineBackupSaving(cleanup, i, !recovery.NoAutomaticStop)
				if recoveryErr != nil {
					a.notify(cleanup, "job_failed", i.ID, t.Job.ID)
					return fmt.Errorf("Minecraft save recovery remains pending; retry it from Backups: %w", recoveryErr)
				}
				if clearErr := a.clearBackupSaveRecovery(cleanup, i.ID, recovery.BackupJobID); clearErr != nil {
					a.notify(cleanup, "job_failed", i.ID, t.Job.ID)
					return fmt.Errorf("Minecraft saving is safe but its recovery marker remains: %w", clearErr)
				}
				if method == "server-stopped-after-save-on-failure" {
					return errors.New("Minecraft was stopped after saving could not be re-enabled; review status before starting it")
				}
				return nil
			})
			defer func() {
				if resumeErr := resumeSaving(); !errors.Is(err, resumeErr) {
					err = errors.Join(err, resumeErr)
				}
			}()
			if _, err := a.runtimeCommand(ctx, i, "save-off"); err != nil {
				return nil, err
			}
			if _, err := a.runtimeCommand(ctx, i, "save-all flush"); err != nil {
				return nil, err
			}
		} else if wasRunning {
			if err := a.stopMinecraft(ctx, i); err != nil {
				return nil, err
			}
			defer func() {
				restartCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Minute)
				defer cancel()
				restartErr := a.Runtime.Start(restartCtx, i)
				if restartErr == nil {
					_, restartErr = a.awaitReady(restartCtx, i.ID, 3*time.Minute)
				}
				if restartErr != nil {
					err = errors.Join(err, errors.New("backup finished but Minecraft did not restart cleanly; inspect the console"))
				} else if err == nil {
					a.notify(restartCtx, "backup_succeeded", i.ID, t.Job.ID)
				}
			}()
		}
		if !body.Online {
			if err := a.prepareOffline(ctx, i); err != nil {
				return nil, err
			}
		}
		format := backups.ZIP
		if body.Format == "tar.zst" {
			format = backups.TARZSTD
		}
		var b backups.Backup
		if source, captures := a.Runtime.(onlineBackupSource); body.Online && !i.Adopted && captures {
			b, err = a.captureOnlineBackup(ctx, source, i, format, body.Selection, resumeSaving)
		} else {
			b, err = a.captureLocalBackup(ctx, t, i, format, body.Selection)
		}
		if resumeErr := resumeSaving(); resumeErr != nil && !errors.Is(err, resumeErr) {
			err = errors.Join(err, resumeErr)
		}
		if err == nil {
			err = a.saveBackupMetadata(ctx, i, b, body.Note)
		}
		if err != nil {
			if !body.Scheduled {
				a.notify(ctx, "backup_failed", i.ID, t.Job.ID)
			}
			return nil, err
		}
		remote, remoteErr := a.replicateBackup(ctx, i.ID, b)
		result = map[string]any{"backup": a.backupWire(ctx, i.ID, b), "local": "verified", "offsite": remote}
		if remoteErr != nil {
			a.notify(ctx, "offsite_failed", i.ID, t.Job.ID)
			return result, fmt.Errorf("local backup %s is verified; offsite replication failed: %w", b.ID, remoteErr)
		}
		if body.Online || !wasRunning {
			a.notify(ctx, "backup_succeeded", i.ID, t.Job.ID)
		}
		return result, nil
	})
	a.Jobs.Register("backup_verify", 0, func(ctx context.Context, t *jobs.Task, raw json.RawMessage) (any, error) {
		var body struct {
			BackupID string `json:"backup_id"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, err
		}
		root, err := a.backupRoot(t.Job.InstanceID)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		if err := t.Progress(ctx, 10, "Verifying the archive and every manifest entry"); err != nil {
			return nil, err
		}
		return backups.Verify(ctx, root, body.BackupID, nil)
	})
	a.Jobs.Register("restore", 0, func(ctx context.Context, t *jobs.Task, raw json.RawMessage) (any, error) {
		var body struct {
			BackupID    string `json:"backup_id"`
			PreviewHash string `json:"preview_hash"`
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, err
		}
		if len(body.PreviewHash) != 64 {
			return nil, errors.New("restore requires a current preview of the exact affected paths")
		}
		i, err := a.Instances.Get(ctx, t.Job.InstanceID)
		if err != nil {
			return nil, err
		}
		if err := a.checkRestorePending(ctx, i.ID); err != nil {
			return nil, err
		}
		storage, err := a.backupRoot(i.ID)
		if err != nil {
			return nil, err
		}
		defer storage.Close()
		if err := t.Progress(ctx, 5, "Verifying the selected snapshot before stopping Minecraft"); err != nil {
			return nil, err
		}
		archive, backup, err := backups.Open(storage, body.BackupID)
		if err != nil {
			return nil, err
		}
		if err := archive.Close(); err != nil {
			return nil, err
		}
		manifest, err := backups.Verify(ctx, storage, body.BackupID, nil)
		if err != nil {
			return nil, err
		}
		restoredInstance, err := a.backupInstance(ctx, storage, body.BackupID, i)
		if err != nil {
			return nil, err
		}
		parent, target, err := a.Instances.OpenParent(i.Root)
		if err != nil {
			return nil, err
		}
		defer parent.Close()
		status, err := a.runtimeStatus(ctx, i)
		if err != nil {
			return nil, err
		}
		if status.PID > 0 || status.Ready {
			if err := a.stopMinecraft(ctx, i); err != nil {
				return nil, err
			}
		}
		currentRoot, err := a.Instances.OpenRoot(i.Root)
		if err != nil {
			return nil, err
		}
		defer currentRoot.Close()
		current, err := treeStatManifest(ctx, currentRoot, "")
		if err != nil {
			return nil, err
		}
		if restorePlanHash(backup, manifest, current) != body.PreviewHash {
			return nil, errors.New("restore preview is stale; inspect the current affected paths and confirm again")
		}
		spaceNeeded := manifest.Bytes*2 + int64(len(manifest.Entries))*1024
		if manifest.Selection.Selective() {
			spaceNeeded = current.Bytes + manifest.Bytes + int64(len(current.Entries)+len(manifest.Entries))*1024
		}
		if err := ensureSpace(parent, spaceNeeded); err != nil {
			return nil, err
		}
		before, err := a.safetyBackup(ctx, t, i, "Before explicitly confirmed restore")
		if err != nil {
			return nil, err
		}
		current, err = treeStatManifest(ctx, currentRoot, "")
		if err != nil {
			return nil, err
		}
		if restorePlanHash(backup, manifest, current) != body.PreviewHash {
			return nil, errors.New("restore preview became stale before commit; inspect the current affected paths and confirm again")
		}
		spaceNeeded = manifest.Bytes*2 + int64(len(manifest.Entries))*1024
		if manifest.Selection.Selective() {
			spaceNeeded = current.Bytes + manifest.Bytes + int64(len(current.Entries)+len(manifest.Entries))*1024
		}
		if err := ensureSpace(parent, spaceNeeded); err != nil {
			return nil, err
		}
		if err := t.Progress(ctx, 70, "Extracting and validating restore data in same-filesystem staging"); err != nil {
			return nil, err
		}
		stageParent, stagePrefix, closeStage, err := a.openRestoreStaging(parent)
		if err != nil {
			return nil, err
		}
		defer closeStage()
		stage, err := backups.StageRestore(ctx, storage, body.BackupID, stageParent, nil)
		if err != nil {
			return nil, err
		}
		if manifest.Selection.Selective() {
			stage, err = mergeSelectiveRestore(ctx, stageParent, currentRoot, stage, current)
			if err != nil {
				return nil, fmt.Errorf("could not stage the selected restore paths: %w", err)
			}
			restoredInstance = i
		}
		if manifest.Selection.Covers("server.properties") {
			stage, err = preserveRestoreRuntimeProperties(ctx, stageParent, stage, i)
			if err != nil {
				return nil, fmt.Errorf("could not preserve the active server and RCON configuration: %w", err)
			}
		}
		stageRel := stage.Name
		if stagePrefix != "" {
			stageRel = path.Join(stagePrefix, stage.Name)
		}
		if err := a.assertStopped(ctx, i); err != nil {
			return nil, err
		}
		recovery := restoreRecovery{BackupID: body.BackupID, PreRestoreBackupID: before.ID, Previous: i, Restored: restoredInstance, Stage: stageRel, ExpectedManifestHash: manifestHash(stage.Manifest)}
		if err := a.saveSetting(ctx, "restore-pending:"+i.ID, recovery); err != nil {
			return nil, err
		}
		if err := t.CommitBarrier(ctx); err != nil {
			return nil, err
		}
		restored, restoreErr := a.commitRestore(ctx, i, parent, target, stageRel)
		recovery.Restore = restored
		saveErr := a.saveSetting(context.WithoutCancel(ctx), "restore-pending:"+i.ID, recovery)
		result := map[string]any{"restore": restored, "pre_restore_backup_id": before.ID, "state": "offline", "note": "Minecraft remains stopped so you can review restored runtime/content before starting."}
		if restoreErr != nil || saveErr != nil {
			a.notify(ctx, "restore_failed", i.ID, t.Job.ID)
			return result, errors.Join(restoreErr, saveErr)
		}
		if err := a.finishBackupRestore(ctx, i, restoredInstance, body.BackupID); err != nil {
			return result, err
		}
		a.notify(ctx, "restore_succeeded", i.ID, t.Job.ID)
		return result, nil
	})
	a.Jobs.Register("restore_reconcile", 0, a.reconcileRestoreJob)
}

func backupExtension(b backups.Backup) string {
	if strings.Contains(string(b.Format), "/") {
		return ""
	}
	return "." + string(b.Format)
}

func (a *App) openRestoreStaging(parent *os.Root) (*os.Root, string, func(), error) {
	staging, err := parent.OpenRoot(".nesc-staging")
	if err == nil {
		return staging, ".nesc-staging", func() { _ = staging.Close() }, nil
	}
	if errors.Is(err, fs.ErrNotExist) {
		return parent, "", func() {}, nil
	}
	return nil, "", nil, err
}

type boundedRestoreOutput struct {
	limit int
	buf   bytes.Buffer
}

func (b *boundedRestoreOutput) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > b.limit {
		return 0, files.ErrTooLarge
	}
	return b.buf.Write(p)
}

func parseStagedRestoreID(stageRel string) (string, bool) {
	if path.Base(stageRel) != "data" {
		return "", false
	}
	outer := path.Dir(stageRel)
	const prefix = ".nesc-staging/.nesc-restore-"
	if !strings.HasPrefix(outer, prefix) {
		return "", false
	}
	id := strings.TrimPrefix(outer, prefix)
	if !model.ValidID(id) {
		return "", false
	}
	return id, true
}

func (a *App) commitRestore(ctx context.Context, i model.Instance, parent *os.Root, target, stageRel string) (backups.RestoreResult, error) {
	if a.CommitRestore != nil {
		return a.CommitRestore(ctx, i, stageRel)
	}
	if runtime.GOOS == "linux" && !i.Adopted && filepath.IsAbs(a.Config.RuntimeHelper) && a.Provision == nil {
		stageID, ok := parseStagedRestoreID(stageRel)
		if !ok {
			return backups.RestoreResult{}, files.ErrUnsafePath
		}
		execCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(execCtx, "/usr/bin/sudo", "-n", a.Config.RuntimeHelper, "restore-commit", i.ID, stageID)
		cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C"}
		stdout := &boundedRestoreOutput{limit: 16 << 10}
		cmd.Stdout = stdout
		err := cmd.Run()
		var result backups.RestoreResult
		raw := strings.TrimSpace(stdout.buf.String())
		var decodeErr error
		if raw != "" {
			decodeErr = json.Unmarshal([]byte(raw), &result)
		}
		if err != nil {
			return result, fmt.Errorf("restricted restore commit failed: %w", errors.Join(err, decodeErr))
		}
		if decodeErr != nil || !result.Installed {
			return result, fmt.Errorf("restricted restore commit returned an invalid result: %w", decodeErr)
		}
		return result, nil
	}
	return backups.CommitRestore(ctx, parent, target, stageRel)
}
