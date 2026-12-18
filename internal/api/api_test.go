package api

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/auth"
	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/config"
	"github.com/gabrielpgava/newempire-server-control/internal/database"
	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/gabrielpgava/newempire-server-control/internal/modrinth"
	"github.com/gabrielpgava/newempire-server-control/internal/scheduler"
	"github.com/gabrielpgava/newempire-server-control/internal/secrets"
)

type fakeRuntime struct {
	mu         sync.Mutex
	ready      bool
	failStart  bool
	commandErr error
	commands   []string
	logs       []model.LogLine
	logsErr    error
}

func (f *fakeRuntime) Status(context.Context, model.Instance) (model.RuntimeStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	state := "offline"
	pid := 0
	if f.ready {
		state = "running"
		pid = 123
	}
	return model.RuntimeStatus{State: state, Ready: f.ready, PID: pid, Players: []string{}}, nil
}
func (f *fakeRuntime) Start(context.Context, model.Instance) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failStart {
		return errors.New("controlled startup failure")
	}
	f.ready = true
	return nil
}
func (f *fakeRuntime) Stop(context.Context, model.Instance) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ready = false
	return nil
}
func (f *fakeRuntime) Restart(ctx context.Context, i model.Instance) error {
	if err := f.Stop(ctx, i); err != nil {
		return err
	}
	return f.Start(ctx, i)
}
func (f *fakeRuntime) Logs(context.Context, model.Instance, int) ([]model.LogLine, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.logsErr != nil {
		return nil, f.logsErr
	}
	if f.logs != nil {
		return append([]model.LogLine(nil), f.logs...), nil
	}
	return []model.LogLine{{Time: time.Now(), Message: "fixture dummy-rcon-secret"}}, nil
}
func (f *fakeRuntime) Command(_ context.Context, i model.Instance, command string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.commands = append(f.commands, command)
	if command == "stop" {
		f.ready = false
	}
	return "Controlled command accepted " + i.RCONSecret, f.commandErr
}

type harness struct {
	app      *App
	handler  http.Handler
	runtime  *fakeRuntime
	session  auth.Session
	instance model.Instance
}

var harnessPasswordHash = sync.OnceValues(func() (string, error) {
	return auth.PasswordHash("controlled-password")
})

func newHarness(t *testing.T, content *modrinth.Service) *harness {
	t.Helper()
	dir := t.TempDir()
	c := config.Default()
	c.DataDir = dir
	c.InstanceDir = filepath.Join(dir, "instances")
	c.BackupDir = filepath.Join(dir, "backups")
	c.JavaPaths = []string{"/usr/bin/java"}
	c.MaxUploadBytes = 8 << 20
	if err := c.Prepare(); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(filepath.Join(dir, "panel.db"))
	if err != nil {
		t.Fatal(err)
	}
	vault, err := secrets.Open(filepath.Join(dir, "master.key"))
	if err != nil {
		t.Fatal(err)
	}
	rt := &fakeRuntime{}
	a := New(c, db, vault, rt, "0.1.0", nil)
	a.Content = content
	a.Provision = func(_ context.Context, i model.Instance, _ bool) error { return os.MkdirAll(i.Root, 0770) }
	a.Prepare = func(context.Context, model.Instance) error { return nil }
	ctx, cancel := context.WithCancel(context.Background())
	if err := a.Start(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cancel(); a.Wait(); db.Close() })
	hash, err := harnessPasswordHash()
	if err != nil {
		t.Fatal(err)
	}
	// Authentication/bootstrap have dedicated tests; reuse only the fixture hash, never a session.
	if _, err := db.ExecContext(ctx, "INSERT INTO users(id,username,password_hash,role,created_at) VALUES(?,?,?,?,?)", model.NewID(), "owner", hash, "owner", time.Now().Unix()); err != nil {
		t.Fatal(err)
	}
	session, err := a.Auth.Login(ctx, "owner", "controlled-password", "")
	if err != nil {
		t.Fatal(err)
	}
	i := model.Instance{ID: model.NewID(), Name: "Integration fixture", JavaPath: "/usr/bin/java", Jar: "launcher.jar", MinecraftVersion: "fixture", LoaderVersion: "fixture", MemoryMB: 1024, Port: 25565, RCONPort: 25575, RCONSecret: "dummy-rcon-secret", EULA: true, CreatedAt: time.Now().UTC()}
	i.Root = filepath.Join(c.InstanceDir, i.ID)
	if err := os.Mkdir(i.Root, 0770); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(i.Root, "world"), 0770); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(i.Root, "world", "level.dat"), []byte("controlled-world-progress"), 0660)
	os.WriteFile(filepath.Join(i.Root, "server.properties"), []byte("# Keep this comment\nunknown-key=preserved\nrcon.password=dummy-rcon-secret\nlevel-name=world\n"), 0660)
	if err := a.Instances.Save(ctx, i); err != nil {
		t.Fatal(err)
	}
	return &harness{app: a, handler: a.Router(), runtime: rt, session: session, instance: i}
}
func (h *harness) request(t *testing.T, method, path string, body any, session *auth.Session, csrf bool) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(data)
	}
	req := httptest.NewRequest(method, "http://127.0.0.1:8080/api/v1"+path, reader)
	req.RemoteAddr = "127.0.0.1:2345"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", h.app.Config.PublicURL)
	if session != nil {
		req.AddCookie(&http.Cookie{Name: "nec_session", Value: session.Token})
		if csrf {
			req.Header.Set("X-CSRF-Token", session.CSRF)
		}
	}
	response := httptest.NewRecorder()
	h.handler.ServeHTTP(response, req)
	return response
}
func decodeResponse[T any](t *testing.T, response *httptest.ResponseRecorder, status int) T {
	t.Helper()
	if response.Code != status {
		t.Fatalf("HTTP %d, want %d: %s", response.Code, status, response.Body.String())
	}
	var out T
	if err := json.Unmarshal(response.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}
func (h *harness) wait(t *testing.T, id string) jobs.Job {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		j, err := h.app.Jobs.Get(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if j.State != "queued" && j.State != "running" {
			return j
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("job did not reach a terminal state")
	return jobs.Job{}
}
func (h *harness) queue(t *testing.T, path string, body any) jobs.Job {
	t.Helper()
	response := h.request(t, "POST", path, body, &h.session, true)
	queued := decodeResponse[jobs.Job](t, response, 202)
	return h.wait(t, queued.ID)
}
func mustSucceed(t *testing.T, j jobs.Job) {
	t.Helper()
	if j.State != "succeeded" {
		t.Fatalf("job %s failed (%s): %s", j.Kind, j.State, j.Error)
	}
}

func TestAuthenticationCSRFIsolationAndSecretRedaction(t *testing.T) {
	h := newHarness(t, nil)
	base := "/instances/" + h.instance.ID
	if r := h.request(t, "GET", "/instances", nil, nil, false); r.Code != 401 {
		t.Fatalf("unauthenticated list returned %d", r.Code)
	}
	if r := h.request(t, "POST", base+"/actions/start", map[string]any{}, &h.session, false); r.Code != 403 {
		t.Fatal("missing CSRF was accepted")
	}
	viewer, err := h.app.Auth.CreateUser(context.Background(), "viewer", "controlled-password", "viewer", false)
	if err != nil {
		t.Fatal(err)
	}
	viewSession, err := h.app.Auth.Login(context.Background(), "viewer", "controlled-password", "")
	if err != nil {
		t.Fatal(err)
	}
	visible := decodeResponse[[]model.Instance](t, h.request(t, "GET", "/instances", nil, &viewSession, false), 200)
	if len(visible) != 0 {
		t.Fatal("viewer saw an ungranted instance")
	}
	if _, err := h.app.DB.Exec("INSERT INTO instance_permissions VALUES(?,?,?)", viewer.ID, h.instance.ID, "viewer"); err != nil {
		t.Fatal(err)
	}
	if r := h.request(t, "POST", base+"/actions/start", map[string]any{}, &viewSession, true); r.Code != 403 {
		t.Fatal("viewer could start the instance")
	}
	for _, endpoint := range []string{base, base + "/logs", base + "/properties"} {
		response := h.request(t, "GET", endpoint, nil, &h.session, false)
		if response.Code != 200 {
			t.Fatalf("%s: %d %s", endpoint, response.Code, response.Body.String())
		}
		if strings.Contains(response.Body.String(), h.instance.RCONSecret) {
			t.Fatalf("credential leaked through %s", endpoint)
		}
	}
	if r := h.request(t, "GET", base+"/file?path=server.properties", nil, &h.session, false); r.Code != 400 {
		t.Fatal("raw RCON configuration was downloadable")
	}
	if r := h.request(t, "GET", base+"/file?path=..%2Fmaster.key", nil, &h.session, false); r.Code != 400 {
		t.Fatal("path traversal accepted")
	}
	if r := h.request(t, "POST", "/setup", map[string]string{"token": "wrong", "username": "another", "password": "controlled-password"}, nil, false); r.Code == 201 {
		t.Fatal("bootstrap reopened after owner creation")
	}
}

func TestJobAndScheduleRoutesEnforceInstanceAccessAndAdminCancellation(t *testing.T) {
	h := newHarness(t, nil)
	ctx := context.Background()

	other := h.instance
	other.ID = model.NewID()
	other.Name = "Second integration fixture"
	other.Root = filepath.Join(h.app.Config.InstanceDir, other.ID)
	other.Port = 25566
	other.RCONPort = 25576
	other.CreatedAt = time.Now().UTC()
	if err := os.Mkdir(other.Root, 0770); err != nil {
		t.Fatal(err)
	}
	if err := h.app.Instances.Save(ctx, other); err != nil {
		t.Fatal(err)
	}

	viewer, err := h.app.Auth.CreateUser(ctx, "job-viewer", "controlled-password", "viewer", false)
	if err != nil {
		t.Fatal(err)
	}
	viewerSession, err := h.app.Auth.Login(ctx, "job-viewer", "controlled-password", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.ExecContext(ctx, "INSERT INTO instance_permissions VALUES(?,?,?)", viewer.ID, h.instance.ID, "viewer"); err != nil {
		t.Fatal(err)
	}
	ownSchedule, err := h.app.Schedules.Save(ctx, scheduler.Schedule{
		InstanceID: h.instance.ID, Kind: "backup", Hour: 3, Weekdays: []int{1}, Timezone: "UTC", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	otherSchedule, err := h.app.Schedules.Save(ctx, scheduler.Schedule{
		InstanceID: other.ID, Kind: "backup", Hour: 3, Weekdays: []int{1}, Timezone: "UTC", Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	viewerSchedules := decodeResponse[[]scheduler.Schedule](t, h.request(t, http.MethodGet, "/schedules", nil, &viewerSession, false), http.StatusOK)
	if len(viewerSchedules) != 1 || viewerSchedules[0].ID != ownSchedule.ID {
		t.Fatalf("viewer schedule scope = %+v, want only %s", viewerSchedules, ownSchedule.ID)
	}
	ownerSchedules := decodeResponse[[]scheduler.Schedule](t, h.request(t, http.MethodGet, "/schedules", nil, &h.session, false), http.StatusOK)
	visibleScheduleIDs := make(map[string]bool, len(ownerSchedules))
	for _, schedule := range ownerSchedules {
		visibleScheduleIDs[schedule.ID] = true
	}
	if len(ownerSchedules) != 2 || !visibleScheduleIDs[ownSchedule.ID] || !visibleScheduleIDs[otherSchedule.ID] {
		t.Fatalf("owner schedule list = %+v, want both fixture schedules", ownerSchedules)
	}

	const payload = `{"credential":"api-job-payload-sentinel"}`
	insertJob := func(instanceID, state string, cancellable bool) string {
		t.Helper()
		id := model.NewID()
		_, err := h.app.DB.ExecContext(ctx,
			"INSERT INTO jobs(id,instance_id,kind,payload,state,cancellable,created_at) VALUES(?,?,?,?,?,?,?)",
			id, instanceID, "api_access_fixture", payload, state, cancellable, time.Now().Unix(),
		)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	ownJob := insertJob(h.instance.ID, "succeeded", false)
	otherJob := insertJob(other.ID, "succeeded", false)
	globalJob := insertJob("", "succeeded", false)
	cancellableJob := insertJob(h.instance.ID, "running", true)
	completedJob := insertJob(h.instance.ID, "succeeded", false)
	if _, err := h.app.DB.ExecContext(ctx, "INSERT INTO job_steps(job_id,time,progress,message) VALUES(?,?,?,?)", ownJob, time.Now().Unix(), 100, "completed fixture step"); err != nil {
		t.Fatal(err)
	}

	viewerResponse := h.request(t, http.MethodGet, "/jobs", nil, &viewerSession, false)
	viewerJobs := decodeResponse[[]jobs.Job](t, viewerResponse, http.StatusOK)
	visibleToViewer := make(map[string]bool, len(viewerJobs))
	for _, job := range viewerJobs {
		visibleToViewer[job.ID] = true
	}
	if !visibleToViewer[ownJob] || visibleToViewer[otherJob] || visibleToViewer[globalJob] {
		t.Fatalf("viewer job scope is wrong: %v", visibleToViewer)
	}
	if bytes.Contains(viewerResponse.Body.Bytes(), []byte("api-job-payload-sentinel")) {
		t.Fatal("job listing exposed a job payload")
	}

	ownerResponse := h.request(t, http.MethodGet, "/jobs", nil, &h.session, false)
	ownerJobs := decodeResponse[[]jobs.Job](t, ownerResponse, http.StatusOK)
	visibleToOwner := make(map[string]bool, len(ownerJobs))
	for _, job := range ownerJobs {
		visibleToOwner[job.ID] = true
	}
	for _, id := range []string{ownJob, otherJob, globalJob, cancellableJob, completedJob} {
		if !visibleToOwner[id] {
			t.Errorf("owner cannot see job %s", id)
		}
	}
	if bytes.Contains(ownerResponse.Body.Bytes(), []byte("api-job-payload-sentinel")) {
		t.Fatal("admin job listing exposed a job payload")
	}

	ownDetail := decodeResponse[struct {
		Job   jobs.Job    `json:"job"`
		Steps []jobs.Step `json:"steps"`
	}](t, h.request(t, http.MethodGet, "/jobs/"+ownJob, nil, &viewerSession, false), http.StatusOK)
	if ownDetail.Job.ID != ownJob || len(ownDetail.Steps) != 1 || ownDetail.Steps[0].Message != "completed fixture step" {
		t.Fatalf("unexpected visible job detail: %+v", ownDetail)
	}
	if bytes.Contains(ownDetail.Job.Payload, []byte("api-job-payload-sentinel")) {
		t.Fatal("job detail exposed a job payload")
	}
	for _, id := range []string{otherJob, globalJob, model.NewID()} {
		response := h.request(t, http.MethodGet, "/jobs/"+id, nil, &viewerSession, false)
		if response.Code != http.StatusNotFound {
			t.Errorf("viewer GET /jobs/%s returned %d, want 404", id, response.Code)
		}
	}
	globalDetail := decodeResponse[struct {
		Job jobs.Job `json:"job"`
	}](t, h.request(t, http.MethodGet, "/jobs/"+globalJob, nil, &h.session, false), http.StatusOK)
	if globalDetail.Job.ID != globalJob || bytes.Contains(globalDetail.Job.Payload, []byte("api-job-payload-sentinel")) {
		t.Fatalf("unexpected global job detail: %+v", globalDetail.Job)
	}

	if response := h.request(t, http.MethodPost, "/jobs/"+cancellableJob+"/cancel", map[string]any{}, &viewerSession, true); response.Code != http.StatusForbidden {
		t.Errorf("viewer cancellation returned %d, want 403", response.Code)
	}
	if response := h.request(t, http.MethodPost, "/jobs/"+otherJob+"/cancel", map[string]any{}, &viewerSession, true); response.Code != http.StatusNotFound {
		t.Errorf("viewer cancellation of another instance returned %d, want 404", response.Code)
	}
	decodeResponse[map[string]bool](t, h.request(t, http.MethodPost, "/jobs/"+cancellableJob+"/cancel", map[string]any{}, &h.session, true), http.StatusOK)
	var state string
	var cancelRequested bool
	if err := h.app.DB.QueryRowContext(ctx, "SELECT state,cancel_requested FROM jobs WHERE id=?", cancellableJob).Scan(&state, &cancelRequested); err != nil {
		t.Fatal(err)
	}
	if state != "running" || !cancelRequested {
		t.Fatalf("cancellation state = %q, requested=%v", state, cancelRequested)
	}
	if response := h.request(t, http.MethodPost, "/jobs/"+completedJob+"/cancel", map[string]any{}, &h.session, true); response.Code != http.StatusConflict {
		t.Errorf("completed job cancellation returned %d, want 409", response.Code)
	}
}

func TestFileEditRecoveryBackupRangeAndRestore(t *testing.T) {
	h := newHarness(t, nil)
	base := "/instances/" + h.instance.ID
	os.WriteFile(filepath.Join(h.instance.Root, "config.txt"), []byte("original"), 0660)
	preview := decodeResponse[map[string]string](t, h.request(t, "GET", base+"/file?path=config.txt&preview=true", nil, &h.session, false), 200)
	stale := h.queue(t, base+"/files", map[string]any{"operation": "write", "path": "config.txt", "content": "bad", "etag": "stale", "confirm": true})
	if stale.State != "failed" {
		t.Fatal("stale configuration edit was accepted")
	}
	edit := h.queue(t, base+"/files", map[string]any{"operation": "write", "path": "config.txt", "content": "changed", "etag": preview["etag"], "confirm": true})
	mustSucceed(t, edit)
	trash := h.queue(t, base+"/files", map[string]any{"operation": "trash", "path": "config.txt", "confirm": true})
	mustSucceed(t, trash)
	var entry recoveryEntry
	if err := json.Unmarshal(trash.Result, &entry); err != nil {
		t.Fatal(err)
	}
	recovery := decodeResponse[[]recoveryEntry](t, h.request(t, http.MethodGet, base+"/recovery", nil, &h.session, false), http.StatusOK)
	if len(recovery) != 1 || recovery[0].Token != entry.Token {
		t.Fatalf("recovery list = %+v, want trashed entry %s", recovery, entry.Token)
	}
	recover := h.queue(t, base+"/files", map[string]any{"operation": "recover", "token": entry.Token, "confirm": true})
	mustSucceed(t, recover)
	backup := h.queue(t, base+"/backups", map[string]any{"note": "Controlled restore fixture"})
	mustSucceed(t, backup)
	var result struct {
		Backup struct {
			ID string `json:"id"`
		} `json:"backup"`
	}
	if err := json.Unmarshal(backup.Result, &result); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("GET", "http://127.0.0.1:8080/api/v1"+base+"/backups/"+result.Backup.ID+"/download", nil)
	request.AddCookie(&http.Cookie{Name: "nec_session", Value: h.session.Token})
	request.Header.Set("Range", "bytes=0-9")
	response := httptest.NewRecorder()
	h.handler.ServeHTTP(response, request)
	if response.Code != 206 || response.Body.Len() != 10 {
		t.Fatalf("range download failed: %d", response.Code)
	}
	os.WriteFile(filepath.Join(h.instance.Root, "world", "level.dat"), []byte("newer-world-progress"), 0660)
	restore := h.queue(t, base+"/backups/"+result.Backup.ID+"/restore", map[string]any{"confirm": true, "preview_hash": restorePreviewHash(t, h, result.Backup.ID)})
	mustSucceed(t, restore)
	world, err := os.ReadFile(filepath.Join(h.instance.Root, "world", "level.dat"))
	if err != nil || string(world) != "controlled-world-progress" {
		t.Fatalf("explicit restore failed: %s %v", world, err)
	}
	var records int
	if err := h.app.DB.QueryRow("SELECT count(*) FROM audit WHERE instance_id=?", h.instance.ID).Scan(&records); err != nil || records < 6 {
		t.Fatal("mutations lack audit history")
	}
}

func TestFileReadAndExportRoutesPreserveBoundaries(t *testing.T) {
	h := newHarness(t, nil)
	base := "/instances/" + h.instance.ID
	for name, content := range map[string][]byte{
		"docs/readme.txt":        []byte("visible documentation"),
		"docs/.NeWempire-lock":   []byte("hidden transaction data"),
		"docs/server.properties": []byte("rcon.password=hidden"),
		"public/export.txt":      []byte("archive content"),
		"binary.dat":             {0, 1, 2},
		"large.txt":              []byte(strings.Repeat("x", (1<<20)+1)),
	} {
		path := filepath.Join(h.instance.Root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("outside instance"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(h.instance.Root, "outside-link.txt")); err != nil {
		t.Fatal(err)
	}

	listed := decodeResponse[[]map[string]any](t, h.request(t, http.MethodGet, base+"/files?path=docs", nil, &h.session, false), http.StatusOK)
	if len(listed) != 1 || listed[0]["path"] != "docs/readme.txt" {
		t.Fatalf("protected files appeared in listing: %+v", listed)
	}
	search := decodeResponse[[]map[string]any](t, h.request(t, http.MethodGet, base+"/files?path=docs&q=readme", nil, &h.session, false), http.StatusOK)
	if len(search) != 1 || search[0]["path"] != "docs/readme.txt" {
		t.Fatalf("file search returned unexpected results: %+v", search)
	}
	file := h.request(t, http.MethodGet, base+"/file?path=docs/readme.txt", nil, &h.session, false)
	if file.Code != http.StatusOK || file.Body.String() != "visible documentation" {
		t.Fatalf("safe file download = %d %q", file.Code, file.Body.String())
	}
	for _, test := range []struct {
		path string
		code int
	}{{"server.properties", http.StatusBadRequest}, {"outside-link.txt", http.StatusNotFound}} {
		response := h.request(t, http.MethodGet, base+"/file?path="+test.path, nil, &h.session, false)
		if response.Code != test.code {
			t.Errorf("download of protected path %q returned %d, want %d", test.path, response.Code, test.code)
		}
	}
	for _, path := range []string{"binary.dat", "large.txt"} {
		response := h.request(t, http.MethodGet, base+"/file?path="+path+"&preview=true", nil, &h.session, false)
		if response.Code != http.StatusBadRequest {
			t.Errorf("preview of invalid/oversized file %q returned %d", path, response.Code)
		}
	}

	export := h.request(t, http.MethodGet, base+"/export?path=public", nil, &h.session, false)
	if export.Code != http.StatusOK || export.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("safe export = %d %q", export.Code, export.Header().Get("Content-Type"))
	}
	archive, err := zip.NewReader(bytes.NewReader(export.Body.Bytes()), int64(export.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	foundExport := false
	for _, archivedFile := range archive.File {
		if archivedFile.Name != "public/export.txt" {
			continue
		}
		file, err := archivedFile.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(file)
		file.Close()
		if err != nil || string(content) != "archive content" {
			t.Fatalf("exported file content = %q, %v", content, err)
		}
		foundExport = true
	}
	if !foundExport {
		t.Fatalf("safe export archive omitted public/export.txt: %+v", archive.File)
	}
	blocked := h.request(t, http.MethodGet, base+"/export?path=.", nil, &h.session, false)
	if blocked.Code != http.StatusBadRequest || !strings.Contains(blocked.Body.String(), "protected configuration") {
		t.Fatalf("export containing protected configuration = %d %s", blocked.Code, blocked.Body.String())
	}

	viewer, err := h.app.Auth.CreateUser(context.Background(), "file-viewer", "controlled-password", "viewer", false)
	if err != nil {
		t.Fatal(err)
	}
	viewerSession, err := h.app.Auth.Login(context.Background(), "file-viewer", "controlled-password", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.Exec("INSERT INTO instance_permissions VALUES(?,?,?)", viewer.ID, h.instance.ID, "viewer"); err != nil {
		t.Fatal(err)
	}
	if response := h.request(t, http.MethodGet, base+"/files", nil, &viewerSession, false); response.Code != http.StatusForbidden {
		t.Fatalf("viewer file listing returned %d, want 403", response.Code)
	}
}

func TestFileMutationRejectsUnsafeRequests(t *testing.T) {
	h := newHarness(t, nil)
	base := "/instances/" + h.instance.ID + "/files"
	for _, test := range []struct {
		name string
		body map[string]any
		want string
	}{
		{"unsupported operation", map[string]any{"operation": "chmod", "path": "safe.txt", "confirm": true}, "unsupported file operation"},
		{"traversal", map[string]any{"operation": "mkdir", "path": "../outside"}, "unsafe relative path"},
		{"invalid recovery token", map[string]any{"operation": "recover", "token": "invalid", "confirm": true}, "invalid recovery token"},
		{"protected move destination", map[string]any{"operation": "move", "path": "safe.txt", "destination": "server.properties", "confirm": true}, "use Settings to edit server.properties"},
		{"missing confirmation", map[string]any{"operation": "trash", "path": "safe.txt"}, "explicit confirmation is required"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := h.request(t, http.MethodPost, base, test.body, &h.session, true)
			var failure map[string]string
			if response.Code != http.StatusBadRequest || json.Unmarshal(response.Body.Bytes(), &failure) != nil || !strings.Contains(failure["error"], test.want) {
				t.Fatalf("invalid mutation response = %d %s, want error containing %q", response.Code, response.Body.String(), test.want)
			}
		})
	}
}

func TestBackupListAndOperationRoutesPreserveOutcomes(t *testing.T) {
	h := newHarness(t, nil)
	base := "/instances/" + h.instance.ID + "/backups"
	for _, test := range []struct {
		body map[string]any
		want string
	}{
		{map[string]any{"note": strings.Repeat("x", 1001)}, "backup note must not exceed 1000 bytes"},
		{map[string]any{"format": "rar"}, "backup format must be zip or tar.zst"},
	} {
		response := h.request(t, http.MethodPost, base, test.body, &h.session, true)
		var failure map[string]string
		if response.Code != http.StatusBadRequest || json.Unmarshal(response.Body.Bytes(), &failure) != nil || failure["error"] != test.want {
			t.Fatalf("invalid backup request = %d %s, want %q", response.Code, response.Body.String(), test.want)
		}
	}
	created := h.queue(t, base, map[string]any{"note": "listed fixture"})
	mustSucceed(t, created)
	var result struct {
		Backup struct {
			ID string `json:"id"`
		} `json:"backup"`
	}
	if err := json.Unmarshal(created.Result, &result); err != nil {
		t.Fatal(err)
	}
	remoteID := model.NewID()
	remote := offsiteRecord{
		State: "uploaded",
		Backup: backups.Backup{
			ID: remoteID, CreatedAt: time.Now().UTC(), Bytes: 42, ArchiveSHA256: "controlled-digest",
		},
		Instance: h.instance,
	}
	if err := h.app.saveSetting(t.Context(), "backup-remote:"+h.instance.ID+":"+remoteID, remote); err != nil {
		t.Fatal(err)
	}
	localRemote := remote
	localRemote.Backup.ID = result.Backup.ID
	if err := h.app.saveSetting(t.Context(), "backup-remote:"+h.instance.ID+":"+result.Backup.ID, localRemote); err != nil {
		t.Fatal(err)
	}
	listed := decodeResponse[[]map[string]any](t, h.request(t, http.MethodGet, base, nil, &h.session, false), http.StatusOK)
	byID := make(map[string]map[string]any, len(listed))
	for _, backup := range listed {
		byID[backup["id"].(string)] = backup
	}
	if len(byID) != 2 || byID[result.Backup.ID]["note"] != "listed fixture" || byID[result.Backup.ID]["local"] != true || byID[remoteID]["local"] != false {
		t.Fatalf("backup listing = %+v, want local and remote-only records", listed)
	}
	for _, action := range []string{"verify", "fetch-offsite"} {
		invalid := h.request(t, http.MethodPost, base+"/invalid/"+action, map[string]any{}, &h.session, true)
		var failure map[string]string
		if invalid.Code != http.StatusBadRequest || json.Unmarshal(invalid.Body.Bytes(), &failure) != nil || failure["error"] != "invalid backup identifier" {
			t.Fatalf("invalid %s request = %d %s", action, invalid.Code, invalid.Body.String())
		}
		accepted := h.request(t, http.MethodPost, base+"/"+result.Backup.ID+"/"+action, map[string]any{}, &h.session, true)
		if accepted.Code != http.StatusAccepted {
			t.Fatalf("valid %s request returned %d: %s", action, accepted.Code, accepted.Body.String())
		}
		var queued struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(accepted.Body.Bytes(), &queued); err != nil {
			t.Fatal(err)
		}
		if job := h.wait(t, queued.ID); job.State == "queued" || job.State == "running" {
			t.Fatalf("%s job did not reach a terminal state: %+v", action, job)
		}
	}

	corrupt := filepath.Join(h.app.Config.BackupDir, h.instance.ID, model.NewID()+".json")
	if err := os.WriteFile(corrupt, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if response := h.request(t, http.MethodGet, base, nil, &h.session, false); response.Code != http.StatusInternalServerError {
		t.Fatalf("corrupt backup metadata returned %d", response.Code)
	}
	if err := os.Remove(corrupt); err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.Exec("DROP TABLE settings"); err != nil {
		t.Fatal(err)
	}
	if response := h.request(t, http.MethodGet, base, nil, &h.session, false); response.Code != http.StatusInternalServerError {
		t.Fatalf("remote backup listing database failure returned %d", response.Code)
	}
	backupDirFile := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(backupDirFile, nil, 0600); err != nil {
		t.Fatal(err)
	}
	h.app.Config.BackupDir = backupDirFile
	if response := h.request(t, http.MethodGet, base, nil, &h.session, false); response.Code != http.StatusInternalServerError {
		t.Fatalf("backup root failure returned %d", response.Code)
	}
}

func TestOnlineBackupAlwaysReenablesSavingAndOfflineMutationsRejectRunning(t *testing.T) {
	h := newHarness(t, nil)
	h.runtime.mu.Lock()
	h.runtime.ready = true
	h.runtime.mu.Unlock()
	base := "/instances/" + h.instance.ID
	j := h.queue(t, base+"/files", map[string]any{"operation": "mkdir", "path": "unsafe-while-running"})
	if j.State != "failed" {
		t.Fatal("changed a running server directory")
	}
	os.Symlink(t.TempDir(), filepath.Join(h.instance.Root, "unsafe-link"))
	j = h.queue(t, base+"/backups", map[string]any{"online": true})
	if j.State != "failed" {
		t.Fatal("unsafe online source was backed up")
	}
	h.runtime.mu.Lock()
	commands := append([]string{}, h.runtime.commands...)
	h.runtime.mu.Unlock()
	if !slices.Contains(commands, "save-off") || !slices.Contains(commands, "save-all flush") || commands[len(commands)-1] != "save-on" {
		t.Fatalf("save sequence did not recover after failure: %v", commands)
	}
}

func TestWorldDiscoveryExposesConfiguredRecoveryPaths(t *testing.T) {
	h := newHarness(t, nil)
	for _, name := range []string{"world/playerdata", "world/region", "mods", "config"} {
		if err := os.MkdirAll(filepath.Join(h.instance.Root, name), 0770); err != nil {
			t.Fatal(err)
		}
	}
	view := decodeResponse[struct {
		Active        string   `json:"active"`
		RecoveryPaths []string `json:"recovery_paths"`
		Worlds        []struct {
			Path          string   `json:"path"`
			Active        bool     `json:"active"`
			Dimensions    []string `json:"dimensions"`
			RecoveryPaths []string `json:"recovery_paths"`
		} `json:"worlds"`
	}](t, h.request(t, http.MethodGet, "/instances/"+h.instance.ID+"/worlds", nil, &h.session, false), http.StatusOK)
	if view.Active != "world" || len(view.Worlds) != 1 || !view.Worlds[0].Active || view.Worlds[0].Path != "world" {
		t.Fatalf("world discovery ignored server.properties level-name: %+v", view)
	}
	if !slices.Contains(view.Worlds[0].Dimensions, "minecraft:overworld") ||
		!slices.Contains(view.Worlds[0].RecoveryPaths, "world/playerdata") ||
		!slices.Contains(view.Worlds[0].RecoveryPaths, "world/region") ||
		!slices.Contains(view.RecoveryPaths, "server.properties") ||
		!slices.Contains(view.RecoveryPaths, "mods") ||
		!slices.Contains(view.RecoveryPaths, "config") {
		t.Fatalf("world and instance recovery paths were not discovered from existing data: %+v", view)
	}
}

func TestPropertiesWorldsPlayersAndEncryptedSettings(t *testing.T) {
	h := newHarness(t, nil)
	base := "/instances/" + h.instance.ID
	response := h.request(t, "PUT", base+"/properties", map[string]any{"properties": map[string]string{"difficulty": "hard"}, "confirm": true}, &h.session, true)
	job := decodeResponse[jobs.Job](t, response, 202)
	mustSucceed(t, h.wait(t, job.ID))
	raw, _ := os.ReadFile(filepath.Join(h.instance.Root, "server.properties"))
	if !bytes.Contains(raw, []byte("# Keep this comment")) || !bytes.Contains(raw, []byte("unknown-key=preserved")) {
		t.Fatal("properties lost unknown keys or comments")
	}
	if r := h.request(t, "PUT", base+"/properties", map[string]any{"properties": map[string]string{"rcon.password": "leak"}, "confirm": true}, &h.session, true); r.Code != 400 {
		t.Fatal("credential change bypassed safe configuration")
	}
	mustSucceed(t, h.queue(t, base+"/worlds", map[string]any{"operation": "create", "name": "new-world", "confirm": true}))
	mustSucceed(t, h.queue(t, base+"/worlds", map[string]any{"operation": "activate", "name": "new-world", "confirm": true}))
	if _, err := playerCommand(playerRequest{Action: "op", Player: "Tester"}, false); err == nil {
		t.Fatal("operator could grant OP")
	}
	if _, err := playerCommand(playerRequest{Action: "kick", Player: "Tester\nstop"}, true); err == nil {
		t.Fatal("multiline player target accepted")
	}
	settings := map[string]any{"storage": map[string]any{"enabled": true, "endpoint": "https://account.r2.cloudflarestorage.com", "region": "auto", "bucket": "fixture-bucket", "access_key": "dummy-access-key", "secret_key": "dummy-secret-key"}}
	decodeResponse[map[string]bool](t, h.request(t, "PUT", "/settings", settings, &h.session, true), 200)
	decodeResponse[map[string]bool](t, h.request(t, "PUT", "/settings", map[string]any{"storage": map[string]bool{"enabled": false}}, &h.session, true), 200)
	var stored []byte
	if err := h.app.DB.QueryRow("SELECT value FROM secrets WHERE key='storage'").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(stored, []byte("dummy-secret-key")) {
		t.Fatal("credential was not encrypted at rest")
	}
	var cfg map[string]any
	if err := h.app.loadSecret(context.Background(), "storage", &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg["secret_key"] != "dummy-secret-key" || cfg["enabled"] != false {
		t.Fatal("partial settings update destroyed credentials")
	}
	r := h.request(t, "GET", "/settings", nil, &h.session, false)
	if strings.Contains(r.Body.String(), "dummy-secret-key") || strings.Contains(r.Body.String(), "dummy-access-key") {
		t.Fatal("settings leaked credentials")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func fixtureContent(t *testing.T) *modrinth.Service {
	t.Helper()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	metadata, err := writer.Create("fabric.mod.json")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{
		"schemaVersion": 1,
		"id":            "fixture_mod",
		"version":       "1.0.0",
		"environment":   "server",
		"depends":       map[string]string{"fabricloader": "*"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := metadata.Write(raw); err != nil {
		t.Fatal(err)
	}
	payload, err := writer.Create("payload.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := payload.Write([]byte("controlled fake JAR bytes")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	jar := archive.Bytes()
	sum := sha512.Sum512(jar)
	hash := hex.EncodeToString(sum[:])
	version := map[string]any{"id": "version1", "project_id": "project1", "version_number": "1.0.0", "version_type": "release", "date_published": "2026-01-01T00:00:00Z", "game_versions": []string{"fixture"}, "loaders": []string{"fabric"}, "environment": "server_only", "dependencies": []any{}, "files": []any{map[string]any{"filename": "fixture.jar", "size": len(jar), "primary": true, "url": "https://cdn.modrinth.com/data/project1/versions/version1/fixture.jar", "hashes": map[string]string{"sha512": hash}}}}
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var payload any
		switch {
		case r.URL.Host == "cdn.modrinth.com":
			return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(jar)), Header: make(http.Header), ContentLength: int64(len(jar)), Request: r}, nil
		case r.URL.Path == "/v2/version_files" || r.URL.Path == "/v2/version_files/update":
			var body struct {
				Hashes []string `json:"hashes"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				return nil, err
			}
			found := map[string]any{}
			if slices.Contains(body.Hashes, hash) {
				found[hash] = version
			}
			payload = found
		case r.URL.Path == "/v2/project/project1":
			payload = map[string]any{"id": "project1", "slug": "fixture", "title": "Controlled fixture mod", "project_type": "mod", "server_side": "required", "environment": []string{"server_only"}, "loaders": []string{"fabric"}}
		case strings.HasSuffix(r.URL.Path, "/version"):
			payload = []any{version}
		case r.URL.Path == "/v2/version/version1":
			payload = version
		case r.URL.Path == "/v2/version/version2":
			next := make(map[string]any, len(version))
			for key, value := range version {
				next[key] = value
			}
			next["id"], next["version_number"] = "version2", "2.0.0"
			next["files"] = []any{map[string]any{"filename": "fixture-next.jar", "size": len(jar), "primary": true, "url": "https://cdn.modrinth.com/data/project1/versions/version2/fixture-next.jar", "hashes": map[string]string{"sha512": hash}}}
			payload = next
		default:
			return nil, fmt.Errorf("unexpected fixture upstream request: %s", r.URL.Path)
		}
		b, _ := json.Marshal(payload)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(b)), Header: make(http.Header), ContentLength: int64(len(b)), Request: r}, nil
	})}
	return modrinth.NewService(modrinth.NewClient(client))
}

func TestReviewedContentFailureRollsBackModsNeverWorlds(t *testing.T) {
	h := newHarness(t, fixtureContent(t))
	base := "/instances/" + h.instance.ID
	os.Mkdir(filepath.Join(h.instance.Root, "mods"), 0770)
	os.WriteFile(filepath.Join(h.instance.Root, "mods", "external.jar"), []byte("unknown external bytes"), 0660)
	plan := decodeResponse[struct {
		Hash    string   `json:"plan_hash"`
		Blocked []string `json:"blocked"`
	}](t, h.request(t, "POST", base+"/mods/plan", map[string]any{"projects": []string{"project1"}}, &h.session, true), 200)
	if len(plan.Blocked) > 0 {
		t.Fatal(plan.Blocked)
	}
	j := h.queue(t, base+"/mods/apply", map[string]any{"projects": []string{"project1"}, "plan_hash": plan.Hash, "confirm": true})
	mustSucceed(t, j)
	if _, err := os.Stat(filepath.Join(h.instance.Root, "mods", "fixture.jar")); err != nil {
		t.Fatal(err)
	}
	h.runtime.mu.Lock()
	h.runtime.failStart = true
	h.runtime.mu.Unlock()
	start := h.queue(t, base+"/actions/start", map[string]any{})
	if start.State != "failed" {
		t.Fatal("controlled startup failure reported success")
	}
	if _, err := os.Stat(filepath.Join(h.instance.Root, "mods", "fixture.jar")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed content was not rolled back")
	}
	unknown, _ := os.ReadFile(filepath.Join(h.instance.Root, "mods", "external.jar"))
	world, _ := os.ReadFile(filepath.Join(h.instance.Root, "world", "level.dat"))
	if string(unknown) != "unknown external bytes" || string(world) != "controlled-world-progress" {
		t.Fatal("rollback touched unknown content or world data")
	}
}

func TestArchiveImportPreviewAndCommitRejectStaleState(t *testing.T) {
	h := newHarness(t, nil)
	base := "/instances/" + h.instance.ID
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	file, _ := writer.Create("config/new.txt")
	file.Write([]byte("imported config"))
	writer.Close()
	req := httptest.NewRequest("POST", "http://127.0.0.1:8080/api/v1/uploads/", nil)
	req.Header.Set("Origin", h.app.Config.PublicURL)
	req.Header.Set("X-CSRF-Token", h.session.CSRF)
	req.Header.Set("Tus-Resumable", "1.0.0")
	req.Header.Set("Upload-Length", strconv.Itoa(archive.Len()))
	req.Header.Set("Upload-Metadata", "filename "+base64.StdEncoding.EncodeToString([]byte("fixture.zip")))
	req.AddCookie(&http.Cookie{Name: "nec_session", Value: h.session.Token})
	response := httptest.NewRecorder()
	h.handler.ServeHTTP(response, req)
	if response.Code != 201 {
		t.Fatalf("tus create: %d %s", response.Code, response.Body.String())
	}
	location := response.Header().Get("Location")
	req = httptest.NewRequest("PATCH", location, bytes.NewReader(archive.Bytes()))
	req.Header.Set("Origin", h.app.Config.PublicURL)
	req.Header.Set("X-CSRF-Token", h.session.CSRF)
	req.Header.Set("Tus-Resumable", "1.0.0")
	req.Header.Set("Upload-Offset", "0")
	req.Header.Set("Content-Type", "application/offset+octet-stream")
	req.AddCookie(&http.Cookie{Name: "nec_session", Value: h.session.Token})
	response = httptest.NewRecorder()
	h.handler.ServeHTTP(response, req)
	if response.Code != 204 {
		t.Fatalf("tus patch: %d %s", response.Code, response.Body.String())
	}
	id := path.Base(location)
	preview := decodeResponse[importPreview](t, h.request(t, "POST", base+"/imports/preview", map[string]string{"upload_id": id}, &h.session, true), 200)
	os.WriteFile(filepath.Join(h.instance.Root, "changed.txt"), []byte("changed after preview"), 0660)
	j := h.queue(t, base+"/imports/apply", map[string]any{"upload_id": id, "preview_hash": preview.PreviewHash, "confirm": true})
	if j.State != "failed" {
		t.Fatal("stale import was committed")
	}
	preview = decodeResponse[importPreview](t, h.request(t, "POST", base+"/imports/preview", map[string]string{"upload_id": id}, &h.session, true), 200)
	mustSucceed(t, h.queue(t, base+"/imports/apply", map[string]any{"upload_id": id, "preview_hash": preview.PreviewHash, "confirm": true}))
	content, err := os.ReadFile(filepath.Join(h.instance.Root, "config", "new.txt"))
	if err != nil || string(content) != "imported config" {
		t.Fatalf("import not committed: %s %v", content, err)
	}
	world, _ := os.ReadFile(filepath.Join(h.instance.Root, "world", "level.dat"))
	if string(world) != "controlled-world-progress" {
		t.Fatal("merge import lost original world")
	}
}
