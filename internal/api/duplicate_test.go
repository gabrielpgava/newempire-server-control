package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

type duplicateTestConfig struct {
	Name          string
	Port          int
	RCONPort      int
	IncludeWorlds bool
}

type duplicatePreviewFixture struct {
	TargetID       string   `json:"target_id"`
	PreviewHash    string   `json:"preview_hash"`
	IncludedWorlds []string `json:"included_worlds"`
	ExcludedWorlds []string `json:"excluded_worlds"`
	TopLevelPaths  []string `json:"top_level_paths"`
	GeneratedPaths []string `json:"generated_paths"`
	FileCount      int      `json:"file_count"`
	TotalBytes     int64    `json:"total_bytes"`
}

func duplicateHarness(t *testing.T) *harness {
	t.Helper()
	h, java, _ := creationHarness(t)
	h.instance.JavaPath = java
	if err := h.app.Instances.Update(t.Context(), h.instance); err != nil {
		t.Fatal(err)
	}
	return h
}

func duplicateTestBody(config duplicateTestConfig) map[string]any {
	return map[string]any{
		"name":           config.Name,
		"memory_mb":      2048,
		"port":           config.Port,
		"rcon_port":      config.RCONPort,
		"include_worlds": config.IncludeWorlds,
		"eula":           true,
	}
}

func previewDuplicate(t *testing.T, h *harness, body map[string]any) duplicatePreviewFixture {
	t.Helper()
	response := h.request(t, "POST", "/instances/"+h.instance.ID+"/duplicate/preview", body, &h.session, true)
	if response.Code != 200 {
		t.Fatalf("duplicate preview returned %d: %s", response.Code, response.Body.String())
	}
	var preview duplicatePreviewFixture
	if err := json.Unmarshal(response.Body.Bytes(), &preview); err != nil {
		t.Fatal(err)
	}
	if !model.ValidID(preview.TargetID) || preview.PreviewHash == "" || preview.FileCount == 0 || preview.TotalBytes == 0 {
		t.Fatalf("duplicate preview did not describe source content: %+v", preview)
	}
	if strings.Contains(response.Body.String(), h.instance.RCONSecret) {
		t.Fatal("duplicate preview exposed the source RCON secret")
	}
	return preview
}

func applyDuplicate(t *testing.T, h *harness, body map[string]any, preview duplicatePreviewFixture) jobs.Job {
	t.Helper()
	body["target_id"] = preview.TargetID
	body["preview_hash"] = preview.PreviewHash
	body["confirm"] = true
	return h.queue(t, "/instances/"+h.instance.ID+"/duplicate", body)
}

func registeredDuplicate(t *testing.T, h *harness, id string) model.Instance {
	t.Helper()
	duplicate, err := h.app.Instances.Get(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return duplicate
}

func TestDuplicateInstanceCopiesReviewedWorldWithNewIdentityAndRCON(t *testing.T) {
	h := duplicateHarness(t)
	body := duplicateTestBody(duplicateTestConfig{Name: "Copied survival", Port: 25665, RCONPort: 25675, IncludeWorlds: true})
	preview := previewDuplicate(t, h, body)
	if strings.Join(preview.IncludedWorlds, ",") != "world" || strings.Join(preview.GeneratedPaths, ",") != "eula.txt" {
		t.Fatalf("duplicate preview did not describe the selected source content: %+v", preview)
	}
	job := applyDuplicate(t, h, body, preview)
	mustSucceed(t, job)
	duplicate := registeredDuplicate(t, h, preview.TargetID)
	if duplicate.ID == h.instance.ID || duplicate.Root == h.instance.Root || duplicate.Adopted {
		t.Fatalf("duplicate was not registered as a distinct managed instance: %+v", duplicate)
	}
	if duplicate.Name != body["name"] || duplicate.Port != 25665 || duplicate.RCONPort != 25675 || duplicate.JavaPath != h.instance.JavaPath || duplicate.RCONSecret == h.instance.RCONSecret {
		t.Fatalf("duplicate did not receive independent runtime settings and credentials: %+v", duplicate)
	}

	world, err := os.ReadFile(filepath.Join(duplicate.Root, "world", "level.dat"))
	if err != nil || string(world) != "controlled-world-progress" {
		t.Fatalf("reviewed world was not copied: %q %v", world, err)
	}
	properties, err := os.ReadFile(filepath.Join(duplicate.Root, "server.properties"))
	if err != nil {
		t.Fatal(err)
	}
	values, err := fabric.ReadProperties(properties)
	if err != nil || values["rcon.password"] != duplicate.RCONSecret || values["server-port"] != "25665" || values["rcon.port"] != "25675" || values["unknown-key"] != "preserved" {
		t.Fatalf("duplicate configuration did not rotate instance identity: %+v %v", values, err)
	}
	sourceProperties, err := os.ReadFile(filepath.Join(h.instance.Root, "server.properties"))
	if err != nil || !strings.Contains(string(sourceProperties), "rcon.password=dummy-rcon-secret") {
		t.Fatalf("duplication changed the source configuration: %s %v", sourceProperties, err)
	}
}

func TestDuplicateInstanceCanExcludeWorldData(t *testing.T) {
	h := duplicateHarness(t)
	body := duplicateTestBody(duplicateTestConfig{Name: "Fresh world", Port: 25665, RCONPort: 25675})
	preview := previewDuplicate(t, h, body)
	if len(preview.IncludedWorlds) != 0 || strings.Join(preview.ExcludedWorlds, ",") != "world" {
		t.Fatalf("duplicate preview did not show the excluded world: %+v", preview)
	}
	job := applyDuplicate(t, h, body, preview)
	mustSucceed(t, job)
	duplicate := registeredDuplicate(t, h, preview.TargetID)
	if _, err := os.Stat(filepath.Join(duplicate.Root, "world")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("excluded world was copied: %v", err)
	}
	if _, err := os.Stat(filepath.Join(h.instance.Root, "world", "level.dat")); err != nil {
		t.Fatalf("excluding the source world changed the source: %v", err)
	}
}

func TestDuplicateInstanceRejectsRunningSourceAndConflictingPort(t *testing.T) {
	t.Run("running source", func(t *testing.T) {
		h := duplicateHarness(t)
		h.runtime.ready = true
		body := duplicateTestBody(duplicateTestConfig{Name: "Copied survival", Port: 25665, RCONPort: 25675, IncludeWorlds: true})
		response := h.request(t, "POST", "/instances/"+h.instance.ID+"/duplicate/preview", body, &h.session, true)
		if response.Code != 409 {
			t.Fatalf("running source was not rejected: %d %s", response.Code, response.Body.String())
		}
	})
	t.Run("conflicting port", func(t *testing.T) {
		h := duplicateHarness(t)
		body := duplicateTestBody(duplicateTestConfig{Name: "Copied survival", Port: h.instance.Port, RCONPort: 25675, IncludeWorlds: true})
		response := h.request(t, "POST", "/instances/"+h.instance.ID+"/duplicate/preview", body, &h.session, true)
		if response.Code != 409 {
			t.Fatalf("conflicting source port was not rejected: %d %s", response.Code, response.Body.String())
		}
	})
}

func TestDuplicateInstancePreviewRequiresAdministrator(t *testing.T) {
	h := duplicateHarness(t)
	viewer, err := h.app.Auth.CreateUser(t.Context(), "duplicate-viewer", "controlled-password", "viewer", false)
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
	body := duplicateTestBody(duplicateTestConfig{Name: "Copied survival", Port: 25665, RCONPort: 25675, IncludeWorlds: true})
	response := h.request(t, "POST", "/instances/"+h.instance.ID+"/duplicate/preview", body, &session, true)
	if response.Code != http.StatusForbidden {
		t.Fatalf("viewer could preview a duplicate: %d %s", response.Code, response.Body.String())
	}
}

func TestDuplicateInstanceRejectsStalePreviewBeforeProvisioning(t *testing.T) {
	h := duplicateHarness(t)
	body := duplicateTestBody(duplicateTestConfig{Name: "Copied survival", Port: 25665, RCONPort: 25675, IncludeWorlds: true})
	preview := previewDuplicate(t, h, body)
	worldFile := filepath.Join(h.instance.Root, "world", "level.dat")
	before, err := os.Stat(worldFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(worldFile, []byte("modified-world-progress"), 0660); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(worldFile, before.ModTime().Add(time.Second), before.ModTime().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	var provisions atomic.Int32
	h.app.Provision = func(_ context.Context, target model.Instance, _ bool) error {
		provisions.Add(1)
		return os.MkdirAll(target.Root, 0770)
	}
	job := applyDuplicate(t, h, body, preview)
	if job.State != "failed" || !strings.Contains(job.Error, "stale") || provisions.Load() != 0 {
		t.Fatalf("stale duplicate preview reached provisioning: %+v calls=%d", job, provisions.Load())
	}
	if _, err := h.app.Instances.Get(t.Context(), preview.TargetID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("stale duplicate registered a target: %v", err)
	}
}
