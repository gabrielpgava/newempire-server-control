package api

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/gabrielpgava/newempire-server-control/internal/scheduler"
)

func TestInstanceArchiveRequiresExplicitConfirmation(t *testing.T) {
	h := newHarness(t, nil)
	response := h.request(t, "POST", "/instances/"+h.instance.ID+"/archive", map[string]bool{"confirm": false}, &h.session, true)
	if response.Code != 400 {
		t.Fatalf("archive without confirmation returned %d: %s", response.Code, response.Body.String())
	}
}

func TestInstanceArchiveCreatesVerifiedBackupAndRestoresStoppedInstance(t *testing.T) {
	h := newHarness(t, nil)
	second := h.instance
	second.ID = model.NewID()
	second.Name = "Second fixture"
	second.Port = 25665
	second.RCONPort = 25675
	second.Root = filepath.Join(h.app.Config.InstanceDir, second.ID)
	if err := os.Mkdir(second.Root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := h.app.Instances.Save(t.Context(), second); err != nil {
		t.Fatal(err)
	}
	scheduleNow := time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC)
	schedule, err := h.app.Schedules.Save(t.Context(), scheduler.Schedule{
		InstanceID: h.instance.ID,
		Kind:       "backup",
		Hour:       2,
		Minute:     0,
		Weekdays:   []int{0, 1, 2, 3, 4, 5, 6},
		Timezone:   "UTC",
		Enabled:    true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.ExecContext(t.Context(), "UPDATE schedules SET next_run=? WHERE id=?", scheduleNow.Add(-time.Minute).Unix(), schedule.ID); err != nil {
		t.Fatal(err)
	}
	h.runtime.ready = true

	job := h.queue(t, "/instances/"+h.instance.ID+"/archive", map[string]bool{"confirm": true})
	mustSucceed(t, job)
	archived, err := h.app.Instances.Get(t.Context(), h.instance.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.ArchivedAt == nil || !model.ValidID(archived.ArchiveBackupID) {
		t.Fatalf("archive state did not retain its verified backup reference: %+v", archived)
	}
	if err := h.app.Instances.CheckCollisions(t.Context(), filepath.Join(h.app.Config.InstanceDir, model.NewID()), archived.Port, 27999); err == nil {
		t.Fatal("archived instance released its game port")
	}
	backupRoot, err := h.app.backupRoot(archived.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, verifyErr := backups.Verify(t.Context(), backupRoot, archived.ArchiveBackupID, nil)
	closeErr := backupRoot.Close()
	if err := errors.Join(verifyErr, closeErr); err != nil {
		t.Fatalf("archive backup did not remain verifiable: %v", err)
	}
	if response := h.request(t, "GET", "/instances", nil, &h.session, false); response.Code != 200 {
		t.Fatalf("active instance list returned %d: %s", response.Code, response.Body.String())
	} else {
		active := decodeResponse[[]model.Instance](t, response, 200)
		if len(active) != 1 || active[0].ID != second.ID {
			t.Fatalf("active list included the archived instance or hid its neighbor: %+v", active)
		}
	}
	if response := h.request(t, "GET", "/instances/archived", nil, &h.session, false); response.Code != 200 {
		t.Fatalf("archive list returned %d: %s", response.Code, response.Body.String())
	} else {
		all := decodeResponse[[]model.Instance](t, response, 200)
		if len(all) != 1 || all[0].ID != archived.ID || all[0].ArchiveBackupID != archived.ArchiveBackupID {
			t.Fatalf("archive list did not identify the retained instance and recovery point: %+v", all)
		}
	}
	if response := h.request(t, "GET", "/instances/"+archived.ID+"/status", nil, &h.session, false); response.Code != 404 {
		t.Fatalf("archived instance remained available for active operations: %d %s", response.Code, response.Body.String())
	}
	if err := h.app.Schedules.Tick(t.Context(), scheduleNow); err != nil {
		t.Fatal(err)
	}
	var scheduledJobs, nextRun int64
	if err := h.app.DB.QueryRowContext(t.Context(), "SELECT count(*) FROM jobs WHERE instance_id=? AND kind='backup'", archived.ID).Scan(&scheduledJobs); err != nil {
		t.Fatal(err)
	}
	if scheduledJobs != 0 {
		t.Fatalf("archive allowed scheduled work to target the inactive instance: %d", scheduledJobs)
	}
	if err := h.app.DB.QueryRowContext(t.Context(), "SELECT next_run FROM schedules WHERE id=?", schedule.ID).Scan(&nextRun); err != nil || nextRun <= scheduleNow.Unix() {
		t.Fatalf("archived schedule did not advance beyond the skipped run: next=%d err=%v", nextRun, err)
	}

	restorePath := "/archives/" + archived.ID + "/restore"
	if response := h.request(t, "POST", restorePath, map[string]bool{"confirm": false}, &h.session, true); response.Code != 400 {
		t.Fatalf("restore without confirmation returned %d: %s", response.Code, response.Body.String())
	}
	restore := h.queue(t, restorePath, map[string]bool{"confirm": true})
	mustSucceed(t, restore)
	restored, err := h.app.Instances.Get(t.Context(), archived.ID)
	if err != nil {
		t.Fatal(err)
	}
	if restored.ArchivedAt != nil || restored.ArchiveBackupID != "" || restored.RCONSecret != h.instance.RCONSecret {
		t.Fatalf("restore did not reactivate the original instance and credentials: %+v", restored)
	}
	if _, err := os.Stat(filepath.Join(restored.Root, "world", "level.dat")); err != nil {
		t.Fatalf("restore did not retain world data: %v", err)
	}
	status := h.request(t, "GET", "/instances/"+restored.ID+"/status", nil, &h.session, false)
	if status.Code != 200 {
		t.Fatalf("restored instance is not available: %d %s", status.Code, status.Body.String())
	}
	var runtimeStatus model.RuntimeStatus
	if err := json.Unmarshal(status.Body.Bytes(), &runtimeStatus); err != nil || runtimeStatus.State != "offline" {
		t.Fatalf("restore started Minecraft or returned malformed status: %+v %v", runtimeStatus, err)
	}
}

func TestInstanceArchiveBackupFailureLeavesInstanceActive(t *testing.T) {
	h := newHarness(t, nil)
	h.app.Prepare = func(context.Context, model.Instance) error {
		return errors.New("controlled offline preparation failure")
	}

	job := h.queue(t, "/instances/"+h.instance.ID+"/archive", map[string]bool{"confirm": true})
	if job.State != "failed" || !strings.Contains(job.Error, "controlled offline preparation failure") {
		t.Fatalf("archive did not report backup failure: %+v", job)
	}
	instance, err := h.app.Instances.Get(t.Context(), h.instance.ID)
	if err != nil {
		t.Fatal(err)
	}
	if instance.ArchivedAt != nil || instance.ArchiveBackupID != "" {
		t.Fatalf("instance was archived without a verified backup: %+v", instance)
	}
	if _, err := os.Stat(filepath.Join(instance.Root, "world", "level.dat")); err != nil {
		t.Fatalf("backup failure changed world data: %v", err)
	}
}

func TestInstanceArchiveRestoreRequiresAnIntactSafetyBackup(t *testing.T) {
	h := newHarness(t, nil)
	archivedJob := h.queue(t, "/instances/"+h.instance.ID+"/archive", map[string]bool{"confirm": true})
	mustSucceed(t, archivedJob)
	archived, err := h.app.Instances.Get(t.Context(), h.instance.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(h.app.Config.BackupDir, archived.ID, archived.ArchiveBackupID+".zip")); err != nil {
		t.Fatal(err)
	}

	restore := h.queue(t, "/archives/"+archived.ID+"/restore", map[string]bool{"confirm": true})
	if restore.State != "failed" || !strings.Contains(restore.Error, "not verifiable") {
		t.Fatalf("restore accepted a missing safety backup: %+v", restore)
	}
	stillArchived, err := h.app.Instances.Get(t.Context(), archived.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stillArchived.ArchivedAt == nil || stillArchived.ArchiveBackupID != archived.ArchiveBackupID {
		t.Fatalf("failed restore removed the archive recovery state: %+v", stillArchived)
	}
}

func TestInstanceArchiveRequiresAdministrator(t *testing.T) {
	h := newHarness(t, nil)
	viewer, err := h.app.Auth.CreateUser(t.Context(), "archive-viewer", "controlled-password", "viewer", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.ExecContext(t.Context(), "INSERT INTO instance_permissions(user_id,instance_id,role) VALUES(?,?,?)", viewer.ID, h.instance.ID, "viewer"); err != nil {
		t.Fatal(err)
	}
	session, err := h.app.Auth.Login(t.Context(), viewer.Username, "controlled-password", "")
	if err != nil {
		t.Fatal(err)
	}
	response := h.request(t, "POST", "/instances/"+h.instance.ID+"/archive", map[string]bool{"confirm": true}, &session, true)
	if response.Code != 403 {
		t.Fatalf("non-administrator could archive an instance: %d %s", response.Code, response.Body.String())
	}
}

func TestInstanceArchiveCancelsQueuedWorkAndRejectsNewJobs(t *testing.T) {
	h := newHarness(t, nil)
	pendingID := model.NewID()
	_, err := h.app.DB.ExecContext(t.Context(),
		"INSERT INTO jobs(id,instance_id,kind,payload,state,created_at,available_at) VALUES(?,?,?,?,?,?,?)",
		pendingID, h.instance.ID, "start", "{}", "queued", time.Now().Unix(), time.Now().Add(time.Hour).Unix())
	if err != nil {
		t.Fatal(err)
	}

	job := h.queue(t, "/instances/"+h.instance.ID+"/archive", map[string]bool{"confirm": true})
	mustSucceed(t, job)
	pending, err := h.app.Jobs.Get(t.Context(), pendingID)
	if err != nil {
		t.Fatal(err)
	}
	if pending.State != "cancelled" {
		t.Fatalf("queued instance work was not cancelled during archive: %+v", pending)
	}

	_, err = h.app.DB.ExecContext(t.Context(),
		"INSERT INTO jobs(id,instance_id,kind,payload,state,created_at,available_at) VALUES(?,?,?,?,?,?,?)",
		model.NewID(), h.instance.ID, "start", "{}", "queued", time.Now().Unix(), time.Now().Add(time.Hour).Unix())
	if err == nil {
		t.Fatal("database accepted new work for an archived instance")
	}
}
