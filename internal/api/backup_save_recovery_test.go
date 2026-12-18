package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

type backupSaveRecoveryRuntime struct {
	*fakeRuntime
	saveOnErr error
	stopErr   error
}

func (r *backupSaveRecoveryRuntime) Command(ctx context.Context, instance model.Instance, command string) (string, error) {
	if command == "save-on" && r.saveOnErr != nil {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.commands = append(r.commands, command)
		return "", r.saveOnErr
	}
	return r.fakeRuntime.Command(ctx, instance, command)
}

func (r *backupSaveRecoveryRuntime) Stop(context.Context, model.Instance) error {
	return r.stopErr
}

func TestOnlineBackupPersistsRecoveryMarkerWhenSaveOnCannotBeAcknowledged(t *testing.T) {
	h := newHarness(t, nil)
	h.runtime.mu.Lock()
	h.runtime.ready = true
	h.runtime.mu.Unlock()
	h.app.Runtime = &backupSaveRecoveryRuntime{
		fakeRuntime: h.runtime,
		saveOnErr:   errors.New("controlled save-on failure"),
		stopErr:     errors.New("controlled systemd stop failure"),
	}

	job := h.queue(t, "/instances/"+h.instance.ID+"/backups", backupRequest{Online: true})
	if job.State != "failed" {
		t.Fatalf("backup with unavailable RCON completed: %+v", job)
	}
	var raw string
	if err := h.app.DB.QueryRowContext(t.Context(), "SELECT value FROM settings WHERE key=?", "backup-save-off:"+h.instance.ID).Scan(&raw); err != nil {
		t.Fatalf("online backup did not retain save recovery state: %v", err)
	}
	var marker struct {
		JobID string `json:"backup_job_id"`
	}
	if err := json.Unmarshal([]byte(raw), &marker); err != nil || marker.JobID != job.ID {
		t.Fatalf("save recovery state did not reference the interrupted backup: %+v err=%v", marker, err)
	}
}

func TestScheduledBackupSaveRecoveryDoesNotStopMinecraftAutomatically(t *testing.T) {
	h := newHarness(t, nil)
	old := h.app
	old.Wait()
	h.runtime.ready = true
	rt := &backupSaveRecoveryRuntime{fakeRuntime: h.runtime, saveOnErr: errors.New("controlled save-on failure")}
	begin := func() {
		h.app = New(old.Config, old.DB, old.Vault, rt, old.Version, nil)
		if err := h.app.Start(t.Context()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(h.app.Wait)
		h.handler = h.app.Router()
	}
	assertPendingWithoutStop := func() {
		t.Helper()
		record, pending, err := h.app.backupSaveRecoveryState(t.Context(), h.instance.ID)
		if err != nil || !pending || !record.NoAutomaticStop {
			t.Fatalf("expected non-disruptive save recovery fence: %+v, %v", record, err)
		}
		h.runtime.mu.Lock()
		defer h.runtime.mu.Unlock()
		if slices.Contains(h.runtime.commands, "stop") {
			t.Fatalf("automatic recovery sent stop: %v", h.runtime.commands)
		}
	}

	begin()
	job, err := h.app.Jobs.Enqueue(t.Context(), h.instance.ID, "backup", map[string]bool{"scheduled": true}, "", -10)
	if err != nil {
		t.Fatal(err)
	}
	if outcome := h.wait(t, job.ID); outcome.State != "failed" || !strings.Contains(outcome.Error, "save recovery remains pending") {
		t.Fatalf("expected actionable scheduled failure, got %+v", outcome)
	}
	assertPendingWithoutStop()
	h.app.Wait()

	begin()
	reconcile := decodeResponse[backupSaveRecoveryView](t, h.request(t, http.MethodGet, "/instances/"+h.instance.ID+"/backups/save-recovery", nil, &h.session, false), http.StatusOK)
	// The automatic job may have already failed by the time the API reads it.
	if reconcile.RecoveryJobID == "" {
		if err := h.app.DB.QueryRowContext(t.Context(), "SELECT id FROM jobs WHERE instance_id=? AND kind=?", h.instance.ID, backupSaveRecoveryKind).Scan(&reconcile.RecoveryJobID); err != nil {
			t.Fatal(err)
		}
	}
	if outcome := h.wait(t, reconcile.RecoveryJobID); outcome.State != "failed" {
		t.Fatalf("automatic recovery should fail without stopping Minecraft: %+v", outcome)
	}
	assertPendingWithoutStop()
	confirmed := h.queue(t, "/instances/"+h.instance.ID+"/backups/recover-save", map[string]bool{"confirm": true})
	mustSucceed(t, confirmed)
	if _, pending, err := h.app.backupSaveRecoveryState(t.Context(), h.instance.ID); err != nil || pending {
		t.Fatalf("confirmed recovery did not clear the fence: pending=%v err=%v", pending, err)
	}
}

func TestPanelRestartReconcilesInterruptedOnlineBackupSaving(t *testing.T) {
	h := newHarness(t, nil)
	original := h.app
	original.Wait()

	backupJobID := model.NewID()
	record := backupSaveRecoveryRecord{BackupJobID: backupJobID, OwnerID: h.session.User.ID, StartedAt: 1_800_000_000}
	if err := original.saveSetting(t.Context(), backupSaveRecoveryKey(h.instance.ID), record); err != nil {
		t.Fatal(err)
	}
	if _, err := original.DB.ExecContext(t.Context(),
		"INSERT INTO jobs(id,instance_id,kind,payload,state,created_at) VALUES(?,?,?,?,?,?)",
		backupJobID, h.instance.ID, "backup", `{"online":true}`, "running", 1_800_000_000,
	); err != nil {
		t.Fatal(err)
	}
	h.runtime.mu.Lock()
	h.runtime.ready = true
	h.runtime.mu.Unlock()

	restarted := New(original.Config, original.DB, original.Vault, h.runtime, original.Version, nil)
	if err := restarted.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	h.app = restarted
	h.handler = restarted.Router()
	t.Cleanup(restarted.Wait)

	all, err := restarted.Jobs.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var recoveryJobID string
	for _, job := range all {
		if job.Kind == backupSaveRecoveryKind {
			recoveryJobID = job.ID
		}
	}
	if !model.ValidID(recoveryJobID) {
		t.Fatalf("panel restart did not queue a save recovery job: %+v", all)
	}
	recoveryJob := h.wait(t, recoveryJobID)
	mustSucceed(t, recoveryJob)
	interrupted, err := restarted.Jobs.Get(t.Context(), backupJobID)
	if err != nil {
		t.Fatal(err)
	}
	if interrupted.State != "failed" || !strings.Contains(interrupted.Error, "saving is safe again") {
		t.Fatalf("interrupted backup did not retain its recovery outcome: %+v", interrupted)
	}
	if _, pending, err := restarted.backupSaveRecoveryState(t.Context(), h.instance.ID); err != nil || pending {
		t.Fatalf("save recovery marker remained after successful reconciliation: pending=%t err=%v", pending, err)
	}
	h.runtime.mu.Lock()
	commands := append([]string(nil), h.runtime.commands...)
	h.runtime.mu.Unlock()
	if !slices.Contains(commands, "save-on") {
		t.Fatalf("panel restart did not re-enable Minecraft saving: %v", commands)
	}
}

func TestBackupSaveRecoveryBlocksMutationsUntilAdminRetryCompletes(t *testing.T) {
	h := newHarness(t, nil)
	h.runtime.mu.Lock()
	h.runtime.ready = true
	h.runtime.mu.Unlock()

	backupJobID := model.NewID()
	record := backupSaveRecoveryRecord{BackupJobID: backupJobID, OwnerID: h.session.User.ID, StartedAt: time.Now().Unix()}
	if err := h.app.saveSetting(t.Context(), backupSaveRecoveryKey(h.instance.ID), record); err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.ExecContext(t.Context(),
		"INSERT INTO jobs(id,instance_id,kind,payload,state,created_at) VALUES(?,?,?,?,?,?)",
		backupJobID, h.instance.ID, "backup", `{"online":true}`, "interrupted", record.StartedAt,
	); err != nil {
		t.Fatal(err)
	}

	base := "/instances/" + h.instance.ID
	status := decodeResponse[model.RuntimeStatus](t, h.request(t, http.MethodGet, base+"/status", nil, &h.session, false), http.StatusOK)
	if status.State != "recovering" || !status.RecoveryPending {
		t.Fatalf("runtime status did not expose pending recovery: %+v", status)
	}
	view := decodeResponse[backupSaveRecoveryView](t, h.request(t, http.MethodGet, base+"/backups/save-recovery", nil, &h.session, false), http.StatusOK)
	if !view.Pending || view.BackupJobID != backupJobID {
		t.Fatalf("backup recovery endpoint omitted pending state: %+v", view)
	}
	if response := h.request(t, http.MethodPost, base+"/files", map[string]any{"operation": "mkdir", "path": "blocked"}, &h.session, true); response.Code != http.StatusConflict {
		t.Fatalf("instance mutation passed a pending save recovery: HTTP %d: %s", response.Code, response.Body.String())
	}
	if response := h.request(t, http.MethodPost, base+"/backups/recover-save", map[string]any{"confirm": false}, &h.session, true); response.Code != http.StatusBadRequest {
		t.Fatalf("unconfirmed recovery returned HTTP %d: %s", response.Code, response.Body.String())
	}

	queued := decodeResponse[struct {
		ID string `json:"id"`
	}](t, h.request(t, http.MethodPost, base+"/backups/recover-save", map[string]any{"confirm": true}, &h.session, true), http.StatusAccepted)
	recovered := h.wait(t, queued.ID)
	if recovered.State != "succeeded" {
		t.Fatalf("confirmed recovery failed: %+v", recovered)
	}
	interrupted, err := h.app.Jobs.Get(t.Context(), backupJobID)
	if err != nil {
		t.Fatal(err)
	}
	if interrupted.State != "failed" || !strings.Contains(interrupted.Error, "saving is safe again") {
		t.Fatalf("interrupted backup outcome was not reconciled: %+v", interrupted)
	}
	view = decodeResponse[backupSaveRecoveryView](t, h.request(t, http.MethodGet, base+"/backups/save-recovery", nil, &h.session, false), http.StatusOK)
	if view.Pending {
		t.Fatalf("recovery marker remained after the confirmed retry: %+v", view)
	}
}
