package api

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
)

const runtimeFabricOrigin = "https://meta.fabricmc.net"
const runtimeMojangManifest = "https://piston-meta.mojang.com/mc/game/version_manifest_v2.json"
const runtimeMetadataURL = "https://piston-meta.mojang.com/v1/packages/runtime-fixture/game.json"

func runtimeFabricFixture(t *testing.T) (*fabric.Client, []byte) {
	t.Helper()
	serverJar := []byte("runtime fixture server bytes")
	serverHash := sha1.Sum(serverJar)
	serverSHA1 := hex.EncodeToString(serverHash[:])
	metadata := []byte(fmt.Sprintf(`{"id":"fixture","javaVersion":{"majorVersion":21},"downloads":{"server":{"url":"https://piston-data.mojang.com/v1/objects/%s/server.jar","sha1":"%s","size":%d}}}`, serverSHA1, serverSHA1, len(serverJar)))
	metadataHash := sha1.Sum(metadata)
	metadataSHA1 := hex.EncodeToString(metadataHash[:])
	launcher := runtimeLauncherFixture(t)
	routes := map[string][]byte{
		runtimeFabricOrigin + "/v2/versions/game":                                   []byte(`[{"version":"fixture","stable":true}]`),
		runtimeFabricOrigin + "/v2/versions/loader":                                 []byte(`[{"version":"0.99.0","stable":true,"maven":"net.fabricmc:fabric-loader:0.99.0"}]`),
		runtimeFabricOrigin + "/v2/versions/installer":                              []byte(`[{"version":"9.9.0","stable":true,"url":"https://maven.fabricmc.net/net/fabricmc/fabric-installer/9.9.0/fabric-installer-9.9.0.jar","maven":"net.fabricmc:fabric-installer:9.9.0"}]`),
		runtimeFabricOrigin + "/v2/versions/loader/fixture":                         []byte(`[{"loader":{"version":"0.99.0","stable":true,"maven":"net.fabricmc:fabric-loader:0.99.0"},"intermediary":{"version":"mapping-alias","maven":"net.fabricmc:intermediary:mapping-alias"},"launcherMeta":{"min_java_version":21}}]`),
		runtimeMojangManifest:                                                       []byte(fmt.Sprintf(`{"versions":[{"id":"fixture","url":"%s","sha1":"%s"}]}`, runtimeMetadataURL, metadataSHA1)),
		runtimeMetadataURL:                                                          metadata,
		runtimeFabricOrigin + "/v2/versions/loader/fixture/0.99.0/9.9.0/server/jar": launcher,
	}
	client := fabric.NewClient(&http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		body, ok := routes[request.URL.String()]
		if !ok {
			return nil, fmt.Errorf("unexpected Fabric runtime fixture request: %s", request.URL)
		}
		return &http.Response{
			StatusCode:    http.StatusOK,
			Body:          io.NopCloser(bytes.NewReader(body)),
			ContentLength: int64(len(body)),
			Header:        make(http.Header),
			Request:       request,
		}, nil
	})})
	return client, launcher
}

func runtimeLauncherFixture(t *testing.T) []byte {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for _, file := range []struct{ name, content string }{
		{"META-INF/MANIFEST.MF", "Manifest-Version: 1.0\r\nMain-Class: net.fabricmc.installer.ServerLauncher\r\n\r\n"},
		{"net/fabricmc/installer/ServerLauncher.class", "\xca\xfe\xba\xbe\x00\x00\x00\x34"},
		{"install.properties", "fabric-loader-version=0.99.0\ngame-version=fixture\n"},
	} {
		entry, err := writer.Create(file.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(entry, file.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return archive.Bytes()
}

func runtimeMigrationHarness(t *testing.T, failStart bool) (*harness, string, []byte) {
	t.Helper()
	h := newHarness(t, fixtureContent(t))
	javaPath := filepath.Join(t.TempDir(), "allowlisted-java")
	javaScript := []byte("#!/bin/sh\nprintf 'openjdk version \"23.0.1\"\\n' >&2\n")
	if err := os.WriteFile(javaPath, javaScript, 0700); err != nil {
		t.Fatal(err)
	}
	h.app.Config.JavaPaths = []string{javaPath}
	h.app.Instances.Config.JavaPaths = []string{javaPath}
	h.instance.JavaPath = javaPath
	h.instance.LoaderVersion = "0.90.0"
	if err := h.app.Instances.Update(t.Context(), h.instance); err != nil {
		t.Fatal(err)
	}
	h.app.Fabric, _ = runtimeFabricFixture(t)
	launcher := []byte("previous runtime launcher")
	if err := os.WriteFile(filepath.Join(h.instance.Root, h.instance.Jar), launcher, 0600); err != nil {
		t.Fatal(err)
	}
	h.runtime.mu.Lock()
	h.runtime.failStart = failStart
	h.runtime.mu.Unlock()
	return h, javaPath, launcher
}

func applyOfflineRuntimeMigration(t *testing.T, h *harness, javaPath string) jobs.Job {
	t.Helper()
	base := "/instances/" + h.instance.ID
	request := runtimeRequest{MinecraftVersion: "fixture", LoaderVersion: "0.99.0", InstallerVersion: "9.9.0", JavaPath: javaPath}
	plan := decodeResponse[struct {
		PlanHash string   `json:"plan_hash"`
		Blocked  []string `json:"blocked"`
	}](t, h.request(t, http.MethodPost, base+"/runtime/plan", request, &h.session, true), http.StatusOK)
	if len(plan.Blocked) != 0 {
		t.Fatalf("runtime plan was unexpectedly blocked: %v", plan.Blocked)
	}
	request.PlanHash = plan.PlanHash
	request.Confirm = true
	job := h.queue(t, base+"/runtime/apply", request)
	if job.State != "interrupted" || job.Step != jobs.AwaitingVerificationStep {
		t.Fatalf("offline runtime update was not retained for startup verification: %+v", job)
	}
	view := decodeResponse[struct {
		Job jobs.Job `json:"job"`
	}](t, h.request(t, http.MethodGet, "/jobs/"+job.ID, nil, &h.session, false), http.StatusOK)
	if view.Job.State != "recovering" || view.Job.Cancellable {
		t.Fatalf("offline runtime update was not exposed as recovering: %+v", view.Job)
	}
	return job
}

func TestOfflineRuntimeUpdateCompletesOnlyAfterVerifiedStart(t *testing.T) {
	h, javaPath, previousLauncher := runtimeMigrationHarness(t, false)
	update := applyOfflineRuntimeMigration(t, h, javaPath)
	if h.runtime.ready {
		t.Fatal("offline runtime update started Minecraft without operator action")
	}

	start := h.queue(t, "/instances/"+h.instance.ID+"/actions/start", map[string]any{})
	if start.State != "succeeded" {
		t.Fatalf("explicit verification start failed: %+v", start)
	}
	resolved, err := h.app.Jobs.Get(t.Context(), update.ID)
	if err != nil || resolved.State != "succeeded" || resolved.Progress != 100 {
		t.Fatalf("runtime job completed before or after the wrong verification state: %+v %v", resolved, err)
	}
	current, err := h.app.Instances.Get(t.Context(), h.instance.ID)
	if err != nil || current.LoaderVersion != "0.99.0" {
		t.Fatalf("verified runtime metadata was not retained: %+v %v", current, err)
	}
	installed, err := os.ReadFile(filepath.Join(current.Root, current.Jar))
	if err != nil || bytes.Equal(installed, previousLauncher) {
		t.Fatalf("verified Fabric launcher did not replace the previous file: %v", err)
	}
	world, err := os.ReadFile(filepath.Join(current.Root, "world", "level.dat"))
	if err != nil || string(world) != "controlled-world-progress" {
		t.Fatalf("runtime verification changed world data: %q %v", world, err)
	}
}

func TestOfflineRuntimeUpdateFailureRestoresBeforeFailingTheJob(t *testing.T) {
	h, javaPath, previousLauncher := runtimeMigrationHarness(t, true)
	update := applyOfflineRuntimeMigration(t, h, javaPath)

	start := h.queue(t, "/instances/"+h.instance.ID+"/actions/start", map[string]any{})
	if start.State != "failed" {
		t.Fatalf("controlled startup failure reported success: %+v", start)
	}
	resolved, err := h.app.Jobs.Get(t.Context(), update.ID)
	if err != nil || resolved.State != "failed" || !strings.Contains(resolved.Error, "previous runtime was restored") {
		t.Fatalf("runtime update did not record failed startup recovery: %+v %v", resolved, err)
	}
	current, err := h.app.Instances.Get(t.Context(), h.instance.ID)
	if err != nil || current.LoaderVersion != "0.90.0" {
		t.Fatalf("failed update did not restore previous runtime metadata: %+v %v", current, err)
	}
	launcher, err := os.ReadFile(filepath.Join(current.Root, current.Jar))
	if err != nil || !bytes.Equal(launcher, previousLauncher) {
		t.Fatalf("failed update did not restore the prior launcher: %q %v", launcher, err)
	}
	world, err := os.ReadFile(filepath.Join(current.Root, "world", "level.dat"))
	if err != nil || string(world) != "controlled-world-progress" {
		t.Fatalf("failed update changed world data: %q %v", world, err)
	}
}
