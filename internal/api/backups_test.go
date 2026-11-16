package api

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func backupID(t *testing.T, h *harness) string {
	t.Helper()
	j := h.queue(t, "/instances/"+h.instance.ID+"/backups", map[string]any{})
	mustSucceed(t, j)
	var result struct {
		Backup struct{ ID string } `json:"backup"`
	}
	if err := json.Unmarshal(j.Result, &result); err != nil || result.Backup.ID == "" {
		t.Fatalf("backup job result: %s %v", j.Result, err)
	}
	return result.Backup.ID
}

func restorePreviewHash(t *testing.T, h *harness, id string) string {
	t.Helper()
	base := "/instances/" + h.instance.ID + "/backups/" + id
	preview := decodeResponse[struct {
		PreviewHash string `json:"preview_hash"`
	}](t, h.request(t, "GET", base+"/preview", nil, &h.session, false), 200)
	if len(preview.PreviewHash) != 64 {
		t.Fatal("restore preview did not return its path-bound confirmation hash")
	}
	return preview.PreviewHash
}

func TestRestoreMetadataPreflightLeavesRunningServerUntouched(t *testing.T) {
	h := newHarness(t, nil)
	id := backupID(t, h)
	previewHash := restorePreviewHash(t, h, id)
	for _, invalid := range []string{"missing", "malformed", "identity", "ports", "ownership", "java", "memory", "launcher"} {
		t.Run(invalid, func(t *testing.T) {
			metadataPath := filepath.Join(h.app.Config.BackupDir, h.instance.ID, id+".instance.json")
			metadata := h.instance
			switch invalid {
			case "missing":
				if err := os.Remove(metadataPath); err != nil {
					t.Fatal(err)
				}
			case "malformed":
				if err := os.WriteFile(metadataPath, []byte("{"), 0600); err != nil {
					t.Fatal(err)
				}
			case "identity":
				metadata.Root += "-other"
			case "ports":
				metadata.Port++
			case "ownership":
				metadata.Adopted = !metadata.Adopted
			case "java":
				metadata.JavaPath = "/unapproved/java"
			case "memory":
				metadata.MemoryMB = 0
			case "launcher":
				metadata.Jar = "../unapproved.jar"
			}
			if invalid != "missing" && invalid != "malformed" {
				raw, err := json.Marshal(metadata)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(metadataPath, raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			worldPath := filepath.Join(h.instance.Root, "world", "level.dat")
			if err := os.WriteFile(worldPath, []byte("valuable newer world"), 0660); err != nil {
				t.Fatal(err)
			}
			h.runtime.mu.Lock()
			h.runtime.ready = true
			h.runtime.mu.Unlock()
			base := "/instances/" + h.instance.ID + "/backups/" + id
			if r := h.request(t, "GET", base+"/preview", nil, &h.session, false); r.Code != 400 {
				t.Fatalf("invalid metadata preview returned %d: %s", r.Code, r.Body.String())
			}
			j := h.queue(t, base+"/restore", map[string]any{"confirm": true, "preview_hash": previewHash})
			if j.State != "failed" {
				t.Fatal("restore accepted invalid portable metadata")
			}
			world, err := os.ReadFile(worldPath)
			if err != nil || string(world) != "valuable newer world" {
				t.Fatalf("preflight changed world data: %q %v", world, err)
			}
			status, err := h.runtime.Status(t.Context(), h.instance)
			if err != nil || !status.Ready {
				t.Fatal("preflight stopped Minecraft")
			}
			root, err := h.app.backupRoot(h.instance.ID)
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()
			all, err := backups.List(t.Context(), root)
			if err != nil || len(all) != 1 {
				t.Fatalf("invalid restore did work before preflight: %d backups, %v", len(all), err)
			}
		})
	}
}

func TestRestoreReconfiguresArchivedMemoryLimit(t *testing.T) {
	h := newHarness(t, nil)
	id := backupID(t, h)
	current := h.instance
	current.MemoryMB = 2048
	if err := h.app.Instances.Update(t.Context(), current); err != nil {
		t.Fatal(err)
	}
	configured := make(chan model.Instance, 1)
	h.app.Provision = func(_ context.Context, i model.Instance, reconfigure bool) error {
		if !reconfigure {
			t.Error("restore attempted to create a new service")
		}
		configured <- i
		return nil
	}
	mustSucceed(t, h.queue(t, "/instances/"+h.instance.ID+"/backups/"+id+"/restore", map[string]any{"confirm": true, "preview_hash": restorePreviewHash(t, h, id)}))
	select {
	case restored := <-configured:
		if restored.MemoryMB != h.instance.MemoryMB || restored.RCONSecret != h.instance.RCONSecret {
			t.Fatalf("wrong restored service configuration: %+v", restored)
		}
	default:
		t.Fatal("archived memory limit did not reach the restricted service helper")
	}
}

func TestFullRestorePreservesCurrentRCONCredentialAndPorts(t *testing.T) {
	h := newHarness(t, nil)
	properties := filepath.Join(h.instance.Root, "server.properties")
	archivedProperties := "# archived settings\nlevel-name=world\nserver-port=30001\nrcon.port=30002\nenable-rcon=false\nrcon.password=archived-rcon-password\nmotd=archived message\n"
	if err := os.WriteFile(properties, []byte(archivedProperties), 0660); err != nil {
		t.Fatal(err)
	}
	id := backupID(t, h)
	currentProperties := "level-name=world\nserver-port=25565\nrcon.port=25575\nenable-rcon=true\nrcon.password=dummy-rcon-secret\nmotd=current message\n"
	if err := os.WriteFile(properties, []byte(currentProperties), 0660); err != nil {
		t.Fatal(err)
	}
	mustSucceed(t, h.queue(t, "/instances/"+h.instance.ID+"/backups/"+id+"/restore", map[string]any{
		"confirm": true, "preview_hash": restorePreviewHash(t, h, id),
	}))
	restored, err := os.ReadFile(properties)
	if err != nil {
		t.Fatal(err)
	}
	values, err := fabric.ReadProperties(restored)
	if err != nil {
		t.Fatal(err)
	}
	if values["server-port"] != "25565" || values["rcon.port"] != "25575" || values["enable-rcon"] != "true" || values["rcon.password"] != h.instance.RCONSecret || values["motd"] != "archived message" {
		t.Fatalf("restore did not preserve managed credentials/ports and archived user settings: %+v", values)
	}
}

func TestSelectiveBackupRestoreReplacesOnlySelectedPaths(t *testing.T) {
	h := newHarness(t, nil)
	world := filepath.Join(h.instance.Root, "world")
	playerData := filepath.Join(world, "playerdata")
	if err := os.MkdirAll(playerData, 0770); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(playerData, "retained.dat"), []byte("before backup"), 0660); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.instance.Root, "unrelated.txt"), []byte("before backup"), 0660); err != nil {
		t.Fatal(err)
	}
	base := "/instances/" + h.instance.ID + "/backups"
	profile := decodeResponse[backupProfile](t, h.request(t, "POST", base+"/profiles", backupProfile{
		Name:      "World excluding player persistence",
		Selection: backups.Selection{Include: []string{"world"}, Exclude: []string{"world/playerdata"}},
	}, &h.session, true), 200)
	created := h.queue(t, base, map[string]any{"profile_id": profile.ID, "note": "Selected world"})
	mustSucceed(t, created)
	var result struct {
		Backup struct {
			ID string `json:"id"`
		} `json:"backup"`
	}
	if err := json.Unmarshal(created.Result, &result); err != nil {
		t.Fatal(err)
	}
	storage, err := h.app.backupRoot(h.instance.ID)
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := backups.Verify(t.Context(), storage, result.Backup.ID, nil)
	storage.Close()
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Selection.Include) != 1 || manifest.Selection.Include[0] != "world" || len(manifest.Selection.Exclude) != 1 || manifest.Selection.Exclude[0] != "world/playerdata" {
		t.Fatalf("backup did not retain its exact path selection: %+v", manifest.Selection)
	}

	if err := os.WriteFile(filepath.Join(world, "level.dat"), []byte("newer world"), 0660); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(world, "new-region.dat"), []byte("not in backup"), 0660); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(playerData, "retained.dat"), []byte("current excluded player data"), 0660); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(playerData, "new.dat"), []byte("new excluded player data"), 0660); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.instance.Root, "unrelated.txt"), []byte("current unrelated data"), 0660); err != nil {
		t.Fatal(err)
	}
	preview := decodeResponse[struct {
		PreviewHash string          `json:"preview_hash"`
		Effects     []restoreEffect `json:"effects"`
	}](t, h.request(t, "GET", base+"/"+result.Backup.ID+"/preview", nil, &h.session, false), 200)
	if preview.PreviewHash == "" {
		t.Fatal("selective restore preview omitted its confirmation hash")
	}
	effects := make(map[string]string, len(preview.Effects))
	for _, effect := range preview.Effects {
		effects[effect.Path] = effect.Action
	}
	if effects["world/level.dat"] != "replace" || effects["world/new-region.dat"] != "remove" || effects["world/playerdata/new.dat"] != "" || effects["unrelated.txt"] != "" {
		t.Fatalf("restore preview did not show exact selected effects: %+v", preview.Effects)
	}
	restore := h.queue(t, base+"/"+result.Backup.ID+"/restore", map[string]any{"confirm": true, "preview_hash": preview.PreviewHash})
	mustSucceed(t, restore)
	var recovery struct {
		PreRestoreBackupID string `json:"pre_restore_backup_id"`
	}
	if err := json.Unmarshal(restore.Result, &recovery); err != nil || !model.ValidID(recovery.PreRestoreBackupID) {
		t.Fatalf("restore did not report its verified pre-restore backup: %s %v", restore.Result, err)
	}
	storage, err = h.app.backupRoot(h.instance.ID)
	if err != nil {
		t.Fatal(err)
	}
	safetyManifest, safetyErr := backups.Verify(t.Context(), storage, recovery.PreRestoreBackupID, nil)
	storage.Close()
	if safetyErr != nil || safetyManifest.Selection.Selective() {
		t.Fatalf("pre-restore recovery point was not a verified full backup: %+v %v", safetyManifest, safetyErr)
	}

	level, err := os.ReadFile(filepath.Join(world, "level.dat"))
	if err != nil || string(level) != "controlled-world-progress" {
		t.Fatalf("selected world file was not restored: %q %v", level, err)
	}
	if _, err := os.Stat(filepath.Join(world, "new-region.dat")); !os.IsNotExist(err) {
		t.Fatalf("new file in selected world scope was not removed: %v", err)
	}
	retained, err := os.ReadFile(filepath.Join(playerData, "retained.dat"))
	if err != nil || string(retained) != "current excluded player data" {
		t.Fatalf("excluded player persistence was changed: %q %v", retained, err)
	}
	newPlayerData, err := os.ReadFile(filepath.Join(playerData, "new.dat"))
	if err != nil || string(newPlayerData) != "new excluded player data" {
		t.Fatalf("new excluded player persistence was lost: %q %v", newPlayerData, err)
	}
	unrelated, err := os.ReadFile(filepath.Join(h.instance.Root, "unrelated.txt"))
	if err != nil || string(unrelated) != "current unrelated data" {
		t.Fatalf("unselected instance data was changed: %q %v", unrelated, err)
	}
}

func TestRestoreRejectsAStalePathPreviewBeforeTakingTheSafetyBackup(t *testing.T) {
	h := newHarness(t, nil)
	id := backupID(t, h)
	previewHash := restorePreviewHash(t, h, id)
	newFile := filepath.Join(h.instance.Root, "world", "new-after-preview.dat")
	if err := os.WriteFile(newFile, []byte("new path"), 0660); err != nil {
		t.Fatal(err)
	}
	restore := h.queue(t, "/instances/"+h.instance.ID+"/backups/"+id+"/restore", map[string]any{"confirm": true, "preview_hash": previewHash})
	if restore.State != "failed" || !strings.Contains(restore.Error, "preview is stale") {
		t.Fatalf("restore applied a stale path preview: %+v", restore)
	}
	if _, err := os.Stat(newFile); err != nil {
		t.Fatalf("stale preview failure changed the new current file: %v", err)
	}
	storage, err := h.app.backupRoot(h.instance.ID)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := backups.List(t.Context(), storage)
	storage.Close()
	if err != nil || len(entries) != 1 {
		t.Fatalf("stale preview created a safety backup before failing: backups=%d err=%v", len(entries), err)
	}
}

func TestRestorePreviewRemainsValidWhenOnlyCurrentFileContentsChange(t *testing.T) {
	h := newHarness(t, nil)
	id := backupID(t, h)
	currentOnly := filepath.Join(h.instance.Root, "world", "current-only.dat")
	if err := os.WriteFile(currentOnly, []byte("before preview"), 0660); err != nil {
		t.Fatal(err)
	}
	previewHash := restorePreviewHash(t, h, id)
	if err := os.WriteFile(currentOnly, []byte("content changed after preview"), 0660); err != nil {
		t.Fatal(err)
	}
	restore := h.queue(t, "/instances/"+h.instance.ID+"/backups/"+id+"/restore", map[string]any{"confirm": true, "preview_hash": previewHash})
	mustSucceed(t, restore)
	if _, err := os.Stat(currentOnly); !os.IsNotExist(err) {
		t.Fatalf("confirmed full restore retained a current-only path: %v", err)
	}
}

func TestBackupProfilesValidateUpdateAndDeletePaths(t *testing.T) {
	h := newHarness(t, nil)
	base := "/instances/" + h.instance.ID + "/backups"
	invalid := h.request(t, "POST", base+"/profiles", backupProfile{
		Name:      "Unsafe",
		Selection: backups.Selection{Include: []string{"../outside"}},
	}, &h.session, true)
	if invalid.Code != 400 {
		t.Fatalf("unsafe profile path returned HTTP %d: %s", invalid.Code, invalid.Body.String())
	}
	profile := decodeResponse[backupProfile](t, h.request(t, "POST", base+"/profiles", backupProfile{
		Name:      "Server files",
		Selection: backups.Selection{Include: []string{"server.properties"}},
	}, &h.session, true), 200)
	viewer, err := h.app.Auth.CreateUser(t.Context(), "backup-profile-viewer", "controlled-password", "viewer", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.ExecContext(t.Context(), "INSERT INTO instance_permissions(user_id,instance_id,role) VALUES(?,?,?)", viewer.ID, h.instance.ID, "viewer"); err != nil {
		t.Fatal(err)
	}
	viewerSession, err := h.app.Auth.Login(t.Context(), viewer.Username, "controlled-password", "")
	if err != nil {
		t.Fatal(err)
	}
	if response := h.request(t, "POST", base+"/profiles", backupProfile{Name: "Unauthorized", Selection: backups.Selection{Include: []string{"world"}}}, &viewerSession, true); response.Code != 403 {
		t.Fatalf("viewer changed an administrator backup profile: HTTP %d: %s", response.Code, response.Body.String())
	}
	duplicate := h.request(t, "POST", base+"/profiles", backupProfile{
		Name:      "server FILES",
		Selection: backups.Selection{Include: []string{"world"}},
	}, &h.session, true)
	if duplicate.Code != 409 {
		t.Fatalf("duplicate profile name returned HTTP %d: %s", duplicate.Code, duplicate.Body.String())
	}
	profile.Name = "Updated server files"
	updated := decodeResponse[backupProfile](t, h.request(t, "POST", base+"/profiles", profile, &h.session, true), 200)
	if updated.ID != profile.ID || updated.Name != profile.Name {
		t.Fatalf("profile update changed its identity or missed its name: %+v", updated)
	}
	if response := h.request(t, "DELETE", base+"/profiles/"+profile.ID, nil, &h.session, true); response.Code != 200 {
		t.Fatalf("profile deletion returned HTTP %d: %s", response.Code, response.Body.String())
	}
	profiles := decodeResponse[[]backupProfile](t, h.request(t, "GET", base+"/profiles", nil, &h.session, false), 200)
	if len(profiles) != 0 {
		t.Fatalf("deleted backup profile remains listed: %+v", profiles)
	}
	if response := h.request(t, "POST", base, map[string]string{"profile_id": profile.ID}, &h.session, true); response.Code != 400 {
		t.Fatalf("backup request accepted a deleted profile: HTTP %d: %s", response.Code, response.Body.String())
	}
}
