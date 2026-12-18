package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/auth"
	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func TestCreateInstancePropagatesRecoveryFlags(t *testing.T) {
	h := newHarness(t, fixtureContent(t))
	h.app.Fabric, _ = runtimeFabricFixture(t)
	javaPath := filepath.Join(t.TempDir(), "allowlisted-java")
	if err := os.WriteFile(javaPath, []byte("#!/bin/sh\nprintf 'openjdk version \"23.0.1\"\\n' >&2\n"), 0700); err != nil {
		t.Fatal(err)
	}
	h.app.Config.JavaPaths = []string{javaPath}
	h.app.Instances.Config.JavaPaths = []string{javaPath}

	var provisioned model.Instance
	h.app.Provision = func(_ context.Context, i model.Instance, _ bool) error {
		provisioned = i
		return os.MkdirAll(i.Root, 0770)
	}
	j := h.queue(t, "/instances", map[string]any{
		"mode":                  "create",
		"name":                  "Recovery Test",
		"minecraft_version":     "fixture",
		"loader_version":        "0.99.0",
		"installer_version":     "9.9.0",
		"java_path":             javaPath,
		"memory_mb":             1024,
		"port":                  25566,
		"rcon_port":             25576,
		"eula":                  true,
		"auto_start":            true,
		"auto_restart_on_crash": true,
	})
	if j.State != "succeeded" {
		t.Fatalf("create job failed: %+v", j)
	}
	if !provisioned.AutoStart || !provisioned.AutoRestartOnCrash {
		t.Fatalf("provisioned instance missing recovery flags: %+v", provisioned)
	}
	stored, err := h.app.Instances.Get(t.Context(), provisioned.ID)
	if err != nil || !stored.AutoStart || !stored.AutoRestartOnCrash {
		t.Fatalf("stored instance missing recovery flags: %+v %v", stored, err)
	}
}

func TestUpdateRecoveryPolicy(t *testing.T) {
	h := newHarness(t, fixtureContent(t))
	path := "/instances/" + h.instance.ID + "/recovery-policy"

	hash, err := harnessPasswordHash()
	if err != nil {
		t.Fatal(err)
	}
	opID := model.NewID()
	if _, err := h.app.DB.ExecContext(t.Context(), "INSERT INTO users(id,username,password_hash,role,created_at) VALUES(?,?,?,?,?)", opID, "op-user", hash, "operator", time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.ExecContext(t.Context(), "INSERT INTO instance_permissions(user_id,instance_id,role) VALUES(?,?,?)", opID, h.instance.ID, "operator"); err != nil {
		t.Fatal(err)
	}
	opSession, err := h.app.Auth.Login(t.Context(), "op-user", "controlled-password", "")
	if err != nil {
		t.Fatal(err)
	}
	resp := h.request(t, http.MethodPut, path, map[string]bool{"auto_start": true, "auto_restart_on_crash": true}, &opSession, true)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("operator should not update recovery policy: %d %s", resp.Code, resp.Body.String())
	}

	h.runtime.mu.Lock()
	h.runtime.ready = true
	h.runtime.mu.Unlock()
	resp = h.request(t, http.MethodPut, path, map[string]bool{"auto_start": true, "auto_restart_on_crash": true}, &h.session, true)
	if resp.Code != http.StatusConflict {
		t.Fatalf("running instance should reject recovery policy update: %d %s", resp.Code, resp.Body.String())
	}

	h.runtime.mu.Lock()
	h.runtime.ready = false
	h.runtime.mu.Unlock()
	var reconfigured bool
	var got model.Instance
	h.app.Provision = func(_ context.Context, i model.Instance, reconfigure bool) error {
		reconfigured = reconfigure
		got = i
		return nil
	}
	resp = h.request(t, http.MethodPut, path, map[string]bool{"auto_start": true, "auto_restart_on_crash": true}, &h.session, true)
	if resp.Code != http.StatusOK {
		t.Fatalf("recovery policy update failed: %d %s", resp.Code, resp.Body.String())
	}
	if !reconfigured || !got.AutoStart || !got.AutoRestartOnCrash {
		t.Fatalf("provision reconfigure not applied: reconfigured=%v inst=%+v", reconfigured, got)
	}
	stored, err := h.app.Instances.Get(t.Context(), h.instance.ID)
	if err != nil || !stored.AutoStart || !stored.AutoRestartOnCrash {
		t.Fatalf("persisted instance flags missing: %+v %v", stored, err)
	}
}

func TestRunningRuntimeUpdateVerifiesStartupLogsAndRedactsSecrets(t *testing.T) {
	runOnlineUpdate := func(t *testing.T, logs []model.LogLine, logsErr error) (*harness, []byte, map[string]any, string) {
		t.Helper()
		h, javaPath, prevLauncher := runtimeMigrationHarness(t, false)
		h.runtime.mu.Lock()
		h.runtime.ready = true
		h.runtime.logs = logs
		h.runtime.logsErr = logsErr
		h.runtime.mu.Unlock()

		base := "/instances/" + h.instance.ID
		req := runtimeRequest{MinecraftVersion: "fixture", LoaderVersion: "0.99.0", InstallerVersion: "9.9.0", JavaPath: javaPath}
		plan := decodeResponse[struct {
			PlanHash string `json:"plan_hash"`
		}](t, h.request(t, http.MethodPost, base+"/runtime/plan", req, &h.session, true), http.StatusOK)
		req.PlanHash = plan.PlanHash
		req.Confirm = true
		j := h.queue(t, base+"/runtime/apply", req)
		var result map[string]any
		if len(j.Result) > 0 {
			_ = json.Unmarshal(j.Result, &result)
		}
		return h, prevLauncher, result, j.State + "|" + j.Error
	}

	t.Run("clean logs succeed and redact secret", func(t *testing.T) {
		lines := []model.LogLine{
			{Time: time.Now(), Message: "Starting Fabric Loader"},
			{Time: time.Now(), Message: "RCON running with dummy-rcon-secret"},
			{Time: time.Now(), Message: "Done (1.234s)! For help, type \"help\""},
		}
		h, _, result, stateErr := runOnlineUpdate(t, lines, nil)
		if !strings.HasPrefix(stateErr, "succeeded|") {
			t.Fatalf("clean startup logs failed update: %s", stateErr)
		}
		raw, _ := json.Marshal(result["startup_logs"])
		if strings.Contains(string(raw), "dummy-rcon-secret") || !strings.Contains(string(raw), "[REDACTED]") {
			t.Fatalf("startup log summary did not redact secret: %s", raw)
		}
		current, err := h.app.Instances.Get(t.Context(), h.instance.ID)
		if err != nil || current.LoaderVersion != "0.99.0" {
			t.Fatalf("unexpected loader version: %+v %v", current, err)
		}
	})

	t.Run("fatal startup signature triggers rollback", func(t *testing.T) {
		lines := []model.LogLine{
			{Time: time.Now(), Message: "MixinApplyError from mod badmod (dummy-rcon-secret)"},
		}
		h, prevLauncher, _, stateErr := runOnlineUpdate(t, lines, nil)
		if !strings.HasPrefix(stateErr, "failed|") || !strings.Contains(stateErr, "startup log verification detected fatal error") {
			t.Fatalf("fatal startup log did not fail update: %s", stateErr)
		}
		if strings.Contains(stateErr, "dummy-rcon-secret") {
			t.Fatalf("job error leaked RCON secret: %s", stateErr)
		}
		current, err := h.app.Instances.Get(t.Context(), h.instance.ID)
		if err != nil || current.LoaderVersion != "0.90.0" {
			t.Fatalf("failed startup log check did not roll back loader: %+v %v", current, err)
		}
		launcher, err := os.ReadFile(filepath.Join(current.Root, current.Jar))
		if err != nil || !bytes.Equal(launcher, prevLauncher) {
			t.Fatalf("failed startup log check did not restore launcher: %v", err)
		}
	})

	t.Run("unreadable logs trigger rollback", func(t *testing.T) {
		h, _, _, stateErr := runOnlineUpdate(t, nil, errors.New("journal unavailable"))
		if !strings.HasPrefix(stateErr, "failed|") || !strings.Contains(stateErr, "failed to verify startup logs") {
			t.Fatalf("log read error did not trigger rollback: %s", stateErr)
		}
		current, err := h.app.Instances.Get(t.Context(), h.instance.ID)
		if err != nil || current.LoaderVersion != "0.90.0" {
			t.Fatalf("log failure did not restore loader: %+v %v", current, err)
		}
	})

	_ = auth.Token()
}

func TestRestorePreviewAndRestoreSucceedWithUnreadableInstanceFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires unprivileged user so 0000 file mode blocks OpenRegular")
	}
	h := newHarness(t, fixtureContent(t))
	levelDat := filepath.Join(h.instance.Root, "world", "level.dat")
	t.Cleanup(func() { _ = os.Chmod(levelDat, 0660) })

	createBackupJob := h.queue(t, "/instances/"+h.instance.ID+"/backups", map[string]any{"online": false, "note": "before chmod"})
	if createBackupJob.State != "succeeded" {
		t.Fatalf("backup creation failed: %+v", createBackupJob)
	}
	backupsList := decodeResponse[[]struct {
		ID string `json:"id"`
	}](t, h.request(t, http.MethodGet, "/instances/"+h.instance.ID+"/backups", nil, &h.session, false), http.StatusOK)
	if len(backupsList) == 0 {
		t.Fatal("expected created backup")
	}
	backupID := backupsList[0].ID

	if err := os.Chmod(levelDat, 0000); err != nil {
		t.Fatal(err)
	}
	preview := decodeResponse[struct {
		PreviewHash string `json:"preview_hash"`
	}](t, h.request(t, http.MethodGet, "/instances/"+h.instance.ID+"/backups/"+backupID+"/preview", nil, &h.session, false), http.StatusOK)
	if len(preview.PreviewHash) != 64 {
		t.Fatalf("expected 64-char preview_hash, got %q", preview.PreviewHash)
	}

	h.app.Prepare = func(_ context.Context, _ model.Instance) error {
		return os.Chmod(levelDat, 0660)
	}
	restoreJob := h.queue(t, "/instances/"+h.instance.ID+"/backups/"+backupID+"/restore", map[string]any{
		"confirm":      true,
		"preview_hash": preview.PreviewHash,
	})
	if restoreJob.State != "succeeded" {
		t.Fatalf("restore failed with unreadable instance file before prepare: %+v", restoreJob)
	}
}

func TestRestoreStagesInWorkspaceWhenParentIsReadOnly(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires unprivileged user so 0555 parent blocks direct parent writes")
	}
	h := newHarness(t, fixtureContent(t))
	parentDir := filepath.Dir(h.instance.Root)
	stagingDir := filepath.Join(parentDir, ".nesc-staging")
	if err := os.Mkdir(stagingDir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parentDir, 0755) })

	createBackupJob := h.queue(t, "/instances/"+h.instance.ID+"/backups", map[string]any{"online": false, "note": "workspace restore"})
	if createBackupJob.State != "succeeded" {
		t.Fatalf("backup creation failed: %+v", createBackupJob)
	}
	backupsList := decodeResponse[[]struct {
		ID string `json:"id"`
	}](t, h.request(t, http.MethodGet, "/instances/"+h.instance.ID+"/backups", nil, &h.session, false), http.StatusOK)
	if len(backupsList) == 0 {
		t.Fatal("expected created backup")
	}
	backupID := backupsList[0].ID

	preview := decodeResponse[struct {
		PreviewHash string `json:"preview_hash"`
	}](t, h.request(t, http.MethodGet, "/instances/"+h.instance.ID+"/backups/"+backupID+"/preview", nil, &h.session, false), http.StatusOK)

	if err := os.Chmod(parentDir, 0555); err != nil {
		t.Fatal(err)
	}
	var committedStage string
	h.app.CommitRestore = func(ctx context.Context, inst model.Instance, stageRel string) (backups.RestoreResult, error) {
		committedStage = stageRel
		if err := os.Chmod(parentDir, 0755); err != nil {
			return backups.RestoreResult{}, err
		}
		defer func() { _ = os.Chmod(parentDir, 0555) }()
		parent, target, err := h.app.Instances.OpenParent(inst.Root)
		if err != nil {
			return backups.RestoreResult{}, err
		}
		defer parent.Close()
		return backups.CommitRestore(ctx, parent, target, stageRel)
	}

	restoreJob := h.queue(t, "/instances/"+h.instance.ID+"/backups/"+backupID+"/restore", map[string]any{
		"confirm":      true,
		"preview_hash": preview.PreviewHash,
	})
	if restoreJob.State != "succeeded" {
		t.Fatalf("restore failed with read-only parent: %+v", restoreJob)
	}
	if !strings.HasPrefix(committedStage, ".nesc-staging/.nesc-restore-") {
		t.Fatalf("expected stage inside .nesc-staging, got %q", committedStage)
	}
}

func TestFileTrashAndRecoverWorkWhenParentIsReadOnly(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires unprivileged user so 0555 parent blocks direct parent writes")
	}
	h := newHarness(t, fixtureContent(t))
	parentDir := filepath.Dir(h.instance.Root)
	recoveryDir := filepath.Join(parentDir, ".nesc-recovery-"+h.instance.ID)
	if err := os.Mkdir(recoveryDir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parentDir, 0755) })

	if err := os.WriteFile(filepath.Join(h.instance.Root, "notes.txt"), []byte("keep me"), 0660); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parentDir, 0555); err != nil {
		t.Fatal(err)
	}

	trashJob := h.queue(t, "/instances/"+h.instance.ID+"/files", map[string]any{
		"operation": "trash",
		"path":      "notes.txt",
		"confirm":   true,
	})
	if trashJob.State != "succeeded" {
		t.Fatalf("trash failed with read-only parent: %+v", trashJob)
	}
	var trashed struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(trashJob.Result, &trashed); err != nil || trashed.Token == "" {
		t.Fatalf("missing trash recovery token: %s (%v)", trashJob.Result, err)
	}

	recoverJob := h.queue(t, "/instances/"+h.instance.ID+"/files", map[string]any{
		"operation": "recover",
		"token":     trashed.Token,
		"confirm":   true,
	})
	if recoverJob.State != "succeeded" {
		t.Fatalf("recover failed with read-only parent: %+v", recoverJob)
	}
	data, err := os.ReadFile(filepath.Join(h.instance.Root, "notes.txt"))
	if err != nil || string(data) != "keep me" {
		t.Fatalf("recovered file mismatch: %q %v", data, err)
	}
}
