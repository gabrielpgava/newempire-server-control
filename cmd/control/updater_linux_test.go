package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/config"
	"github.com/gabrielpgava/newempire-server-control/internal/database"
	"github.com/gabrielpgava/newempire-server-control/internal/panelupdate"
	"github.com/gabrielpgava/newempire-server-control/internal/updates"
	"golang.org/x/sys/unix"
)

func updaterMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func panelDataFixture(t *testing.T) config.Config {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("two-UID updater fixture requires isolated root")
	}
	c := config.Default()
	c.DataDir = t.TempDir()
	updaterMust(t, os.Chmod(c.DataDir, 0700))
	updaterMust(t, os.Chown(c.DataDir, 1000, 1000))
	c.InstallDir = t.TempDir()
	updaterMust(t, os.Mkdir(filepath.Join(c.InstallDir, "updates"), 0700))
	c.SourcePath = filepath.Join(t.TempDir(), "config.json")
	updaterMust(t, os.WriteFile(c.SourcePath, []byte(`{"listen":"127.0.0.1:8080"}`), 0640))
	return c
}

func TestPanelSnapshotLockNeverCreatesRootOwnedStartupBlocker(t *testing.T) {
	c := panelDataFixture(t)
	dest := t.TempDir()
	for _, operation := range []func(context.Context, config.Config, string) error{snapshotPanel, restorePanel} {
		if err := operation(context.Background(), c, dest); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("missing existing lock was not rejected", err)
		}
		if _, err := os.Lstat(filepath.Join(c.DataDir, "panel.lock")); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("root updater created a lock", err)
		}
	}
	for p := filepath.Dir(c.DataDir); p != filepath.Clean(os.TempDir()); p = filepath.Dir(p) {
		updaterMust(t, os.Chmod(p, 0755))
	}
	command := exec.Command("/usr/bin/touch", filepath.Join(c.DataDir, "panel.lock"))
	command.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + c.DataDir, "TMPDIR=" + os.TempDir()}
	command.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 1000, Gid: 1000}}
	updaterMust(t, command.Run())
	root, err := os.OpenRoot(c.DataDir)
	updaterMust(t, err)
	defer root.Close()
	release, err := lockPanelData(root)
	updaterMust(t, err)
	if _, err := lockPanelData(root); err == nil {
		t.Fatal("updater ignored the held data lock")
	}
	release()
	info, err := root.Stat("panel.lock")
	updaterMust(t, err)
	if info.Sys().(*syscall.Stat_t).Uid != 1000 {
		t.Fatal("root updater changed ownership of the panel's lock")
	}
}

func TestPanelSnapshotLockRejectsLinksSpecialFilesAndWrongOwner(t *testing.T) {
	for _, kind := range []string{"symlink", "hardlink", "fifo", "wrong owner"} {
		t.Run(kind, func(t *testing.T) {
			c := panelDataFixture(t)
			path := filepath.Join(c.DataDir, "panel.lock")
			switch kind {
			case "symlink":
				updaterMust(t, os.WriteFile(filepath.Join(c.DataDir, "other"), nil, 0600))
				updaterMust(t, os.Symlink("other", path))
			case "fifo":
				updaterMust(t, unix.Mkfifo(path, 0600))
			default:
				updaterMust(t, os.WriteFile(path, nil, 0600))
				if kind == "hardlink" {
					updaterMust(t, os.Chown(path, 1000, 1000))
					updaterMust(t, os.Link(path, path+".linked"))
				}
			}
			root, err := os.OpenRoot(c.DataDir)
			updaterMust(t, err)
			defer root.Close()
			if release, err := lockPanelData(root); err == nil {
				release()
				t.Fatal("unsafe lock was accepted")
			}
		})
	}
}

func TestPanelSnapshotRestoreKeepsUnprivilegedFileOwners(t *testing.T) {
	c := panelDataFixture(t)
	dbPath := filepath.Join(c.DataDir, "panel.db")
	db, err := database.Open(dbPath)
	updaterMust(t, err)
	_, err = db.Exec(`INSERT INTO settings(key,value) VALUES('fixture','"original"')`)
	updaterMust(t, err)
	updaterMust(t, db.Close())
	for name, value := range map[string]string{"master.key": "dummy encryption fixture", "health-token": strings.Repeat("a", 43), "panel.lock": ""} {
		updaterMust(t, os.WriteFile(filepath.Join(c.DataDir, name), []byte(value), 0600))
	}
	for _, name := range []string{"panel.db", "master.key", "health-token", "panel.lock"} {
		updaterMust(t, os.Chown(filepath.Join(c.DataDir, name), 1000, 1000))
	}
	dest := t.TempDir()
	updaterMust(t, os.Chmod(dest, 0700))
	updaterMust(t, snapshotPanel(context.Background(), c, dest))
	_, err = os.Stat(filepath.Join(dest, "panel.db"))
	updaterMust(t, err)
	db, err = database.Open(dbPath)
	updaterMust(t, err)
	_, err = db.Exec(`UPDATE settings SET value='"changed"' WHERE key='fixture'`)
	updaterMust(t, err)
	updaterMust(t, db.Close())
	updaterMust(t, os.WriteFile(filepath.Join(c.DataDir, "master.key"), []byte("changed fixture"), 0600))
	updaterMust(t, os.WriteFile(c.SourcePath, []byte(`{"listen":"127.0.0.1:9090"}`), 0640))
	updaterMust(t, restorePanel(context.Background(), c, dest))
	for _, name := range []string{"panel.db", "master.key", "health-token", "panel.lock"} {
		info, err := os.Stat(filepath.Join(c.DataDir, name))
		updaterMust(t, err)
		if info.Sys().(*syscall.Stat_t).Uid != 1000 || info.Mode().Perm() != 0600 {
			t.Fatal("restored panel file lost its owner or permissions", name, info)
		}
	}
	db, err = database.Open(dbPath)
	updaterMust(t, err)
	defer db.Close()
	var value string
	updaterMust(t, db.QueryRow("SELECT value FROM settings WHERE key='fixture'").Scan(&value))
	if value != `"original"` {
		t.Fatal("snapshot did not restore panel state", value)
	}
	configBytes, err := os.ReadFile(c.SourcePath)
	updaterMust(t, err)
	if string(configBytes) != `{"listen":"127.0.0.1:8080"}` {
		t.Fatal("root configuration was not restored")
	}
}

func TestPanelSnapshotRestoreWithoutConfigPath(t *testing.T) {
	c := schemaPanel(t)
	c.SourcePath = ""
	schemaDatabase(t, c.DataDir, database.SchemaVersion, false, 1000)
	snapshot := t.TempDir()
	updaterMust(t, os.Chmod(snapshot, 0700))

	updaterMust(t, snapshotPanel(t.Context(), c, snapshot))
	updaterMust(t, os.WriteFile(filepath.Join(c.DataDir, "master.key"), []byte("changed"), 0600))
	updaterMust(t, restorePanel(t.Context(), c, snapshot))

	key, err := os.ReadFile(filepath.Join(c.DataDir, "master.key"))
	updaterMust(t, err)
	if string(key) != "dummy fixture key" {
		t.Fatal("restore without a configuration path did not restore panel data")
	}
}

func TestValidateUpdaterPathsRejectsUnsafeComponents(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*testing.T, *config.Config)
		want   string
	}{
		{"missing config path", func(_ *testing.T, c *config.Config) { c.SourcePath = "" }, "explicit root-owned configuration"},
		{"relative config path", func(_ *testing.T, c *config.Config) { c.SourcePath = "config.json" }, "canonical absolute paths"},
		{"noncanonical config path", func(_ *testing.T, c *config.Config) { c.SourcePath += "/../config.json" }, "canonical absolute paths"},
		{"missing config file", func(_ *testing.T, c *config.Config) { c.SourcePath = filepath.Join(c.InstallDir, "missing.json") }, "path is unavailable"},
		{"symlink ancestor", func(t *testing.T, c *config.Config) {
			link := filepath.Join(filepath.Dir(c.SourcePath), "linked")
			updaterMust(t, os.Symlink(".", link))
			c.SourcePath = filepath.Join(link, "config.json")
		}, "must not contain links"},
		{"writable ancestor", func(t *testing.T, c *config.Config) { updaterMust(t, os.Chmod(filepath.Dir(c.SourcePath), 0777)) }, "group/world-writable"},
		{"non-directory ancestor", func(t *testing.T, c *config.Config) {
			ancestor := filepath.Join(filepath.Dir(c.SourcePath), "not-a-directory")
			updaterMust(t, os.WriteFile(ancestor, nil, 0600))
			c.SourcePath = filepath.Join(ancestor, "config.json")
		}, "ancestor is not a directory"},
		{"install directory owner", func(t *testing.T, c *config.Config) { updaterMust(t, os.Chown(c.InstallDir, 1000, 1000)) }, "must be root-owned"},
		{"data directory owner", func(t *testing.T, c *config.Config) { updaterMust(t, os.Chown(c.DataDir, 0, 0)) }, "must belong to the unprivileged"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := independentUpdateConfigFixture(t)
			tt.mutate(t, &c)
			if err := validateUpdaterPaths(c); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected path validation error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestPanelServiceHealthValidatesLocalIdentityAndRetriesUnhealthyResponse(t *testing.T) {
	t.Run("invalid listen address", func(t *testing.T) {
		if err := (panelService{config: config.Config{Listen: "invalid"}}).Health(t.Context()); err == nil || !strings.Contains(err.Error(), "listen address") {
			t.Fatal("invalid local health address was accepted", err)
		}
	})

	t.Run("missing installed version", func(t *testing.T) {
		c := independentUpdateConfigFixture(t)
		c.InstallDir = t.TempDir()
		if err := (panelService{config: c}).Health(t.Context()); err == nil {
			t.Fatal("health check accepted a missing current installation")
		}
	})

	t.Run("missing token", func(t *testing.T) {
		c := independentUpdateConfigFixture(t)
		if err := (panelService{config: c}).Health(t.Context()); err == nil || !strings.Contains(err.Error(), "token is unavailable") {
			t.Fatal("health check accepted a missing authentication token", err)
		}
	})

	t.Run("invalid token and unhealthy response", func(t *testing.T) {
		c := independentUpdateConfigFixture(t)
		updaterMust(t, os.WriteFile(filepath.Join(c.DataDir, "health-token"), []byte("short"), 0600))
		if err := (panelService{config: c}).Health(t.Context()); err == nil || !strings.Contains(err.Error(), "invalid format") {
			t.Fatal("health check accepted a malformed authentication token", err)
		}

		updaterMust(t, os.WriteFile(filepath.Join(c.DataDir, "health-token"), []byte(strings.Repeat("a", 43)), 0600))
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/internal/health" || r.Header.Get("Authorization") != "Bearer "+strings.Repeat("a", 43) {
				t.Errorf("health request lost its path or authentication: %s %q", r.URL.Path, r.Header.Get("Authorization"))
			}
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"status":"ok"}`)
		}))
		defer server.Close()
		_, port, err := net.SplitHostPort(server.Listener.Addr().String())
		updaterMust(t, err)
		c.Listen = net.JoinHostPort("127.0.0.1", port)
		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		if err := (panelService{config: c}).Health(ctx); err == nil || !strings.Contains(err.Error(), "failed its authenticated local") {
			t.Fatal("unhealthy local response was accepted or lost the bounded retry error", err)
		}
	})
}

func TestWaitForPanelHealthRequiresMatchingVersionSchemaAndExecutable(t *testing.T) {
	responseBody := func(version string, schema int) string {
		body, err := json.Marshal(struct {
			Status  string `json:"status"`
			Version string `json:"version"`
			Schema  int    `json:"schema"`
		}{"ok", version, schema})
		updaterMust(t, err)
		return string(body)
	}
	tests := []struct {
		name    string
		body    string
		verify  func(context.Context) error
		wantErr bool
	}{
		{"matching identity", responseBody("1.0.0", database.SchemaVersion), func(context.Context) error { return nil }, false},
		{"wrong version", responseBody("1.1.0", database.SchemaVersion), func(context.Context) error { return nil }, true},
		{"wrong schema", responseBody("1.0.0", database.SchemaVersion+1), func(context.Context) error { return nil }, true},
		{"wrong executable", responseBody("1.0.0", database.SchemaVersion), func(context.Context) error { return errors.New("different process") }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &http.Client{Transport: updaterRoundTripper(func(request *http.Request) (*http.Response, error) {
				if request.URL.Path != "/internal/health" || request.Header.Get("Authorization") != "Bearer fixture" {
					t.Errorf("health request changed its endpoint or authorization: %s %q", request.URL.Path, request.Header.Get("Authorization"))
				}
				return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(tt.body)), Request: request}, nil
			})}
			ctx := t.Context()
			cancel := func() {}
			if tt.wantErr {
				ctx, cancel = context.WithTimeout(ctx, 50*time.Millisecond)
			}
			defer cancel()
			err := waitForPanelHealth(ctx, client, "8080", "fixture", "1.0.0", tt.verify)
			if (err != nil) != tt.wantErr {
				t.Fatal("unexpected health verification result", err)
			}
		})
	}
}

func TestPanelMainPIDRejectsCancelledCommand(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := panelMainPID(ctx); err == nil || !strings.Contains(err.Error(), "PID is unavailable") {
		t.Fatal("cancelled systemctl lookup lost its failure", err)
	}
}

func TestVerifyPanelExecutableMatchesRunningProcess(t *testing.T) {
	executable, err := os.Executable()
	updaterMust(t, err)
	install := t.TempDir()
	current := filepath.Join(install, "current")
	updaterMust(t, os.Mkdir(current, 0700))
	binary := filepath.Join(current, "new-empire-control")
	updaterMust(t, os.Symlink(executable, binary))
	if err := verifyPanelExecutable(os.Getpid(), install); err != nil {
		t.Fatal("current process executable was not accepted", err)
	}
	updaterMust(t, os.Remove(binary))
	updaterMust(t, os.WriteFile(binary, []byte("different executable"), 0500))
	if err := verifyPanelExecutable(os.Getpid(), install); err == nil || !strings.Contains(err.Error(), "does not belong") {
		t.Fatal("different panel executable was accepted", err)
	}
}

func TestReplaceSnapshotFileRejectsMissingAndUnsafeInputs(t *testing.T) {
	for _, kind := range []string{"missing destination", "missing source", "symlink destination"} {
		t.Run(kind, func(t *testing.T) {
			sourceDir, destDir := schemaDirectory(t), schemaDirectory(t)
			sourcePath, destPath := filepath.Join(sourceDir, "snapshot"), filepath.Join(destDir, "target")
			if kind != "missing source" {
				updaterMust(t, os.WriteFile(sourcePath, []byte("replacement"), 0600))
			}
			if kind != "missing destination" {
				if kind == "symlink destination" {
					updaterMust(t, os.WriteFile(filepath.Join(destDir, "original"), []byte("preserved"), 0600))
					updaterMust(t, os.Symlink("original", destPath))
				} else {
					updaterMust(t, os.WriteFile(destPath, []byte("preserved"), 0600))
				}
			}
			source, err := os.OpenRoot(sourceDir)
			updaterMust(t, err)
			defer source.Close()
			dest, err := os.OpenRoot(destDir)
			updaterMust(t, err)
			defer dest.Close()
			if err := replaceSnapshotFile(t.Context(), source, "snapshot", dest, "target"); err == nil {
				t.Fatal("unsafe snapshot replacement was accepted")
			}
			if kind == "missing source" {
				data, err := os.ReadFile(destPath)
				updaterMust(t, err)
				if string(data) != "preserved" {
					t.Fatal("failed replacement changed the destination")
				}
			}
		})
	}
}

func TestIndependentStageReusesMatchingTrustedTransactionWithoutNetwork(t *testing.T) {
	dir := t.TempDir()
	updaterMust(t, os.Mkdir(filepath.Join(dir, "updates"), 0700))
	tx := &updates.Transaction{ID: strings.Repeat("a", 32), Version: "1.1.0", PreviousVersion: "1.0.0", Schema: database.SchemaVersion, Channel: updates.Stable, State: updates.Staged, BinarySHA256: strings.Repeat("b", 64)}
	b, err := json.Marshal(updates.Journal{Transaction: tx, History: []updates.Event{}})
	updaterMust(t, err)
	updaterMust(t, os.WriteFile(filepath.Join(dir, "updates", "journal.json"), b, 0600))
	m, err := updates.New(updates.Options{InstallDir: dir, CurrentVersion: "1.0.0", Schema: database.SchemaVersion, PublicKey: strings.Repeat("A", 43) + "="})
	updaterMust(t, err)
	for range 2 {
		got, err := stagePanelUpdate(context.Background(), m, "1.0.0", "1.1.0", updates.Stable)
		updaterMust(t, err)
		if got.ID != tx.ID || got.State != updates.Staged {
			t.Fatal("matching stage was replaced", got)
		}
	}
	if _, err := stagePanelUpdate(context.Background(), m, "1.0.0", "", updates.Stable); err == nil {
		t.Fatal("staging without an explicit version was accepted")
	}
	if err := runPanelUpdateAction(context.Background(), m, "1.0.0", "stage", "1.1.0", updates.Stable); err != nil {
		t.Fatal("matching stage action should reuse the trusted transaction", err)
	}
}

type updaterRoundTripper func(*http.Request) (*http.Response, error)

func (roundTrip updaterRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

func TestPanelUpdateActionCheckUsesItsHTTPClient(t *testing.T) {
	c := independentUpdateConfigFixture(t)
	current, err := installedVersion(c)
	updaterMust(t, err)
	manager, err := updates.New(updates.Options{
		InstallDir: c.InstallDir, CurrentVersion: current, Schema: database.SchemaVersion,
		PublicKey: c.ReleasePublicKey,
		Client: &http.Client{Transport: updaterRoundTripper(func(request *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader("[]")), Request: request}, nil
		})},
	})
	updaterMust(t, err)
	if err := runPanelUpdateAction(t.Context(), manager, current, "check", "", updates.Stable); err != nil {
		t.Fatal("empty release list should produce a successful check", err)
	}
}

func independentUpdateConfigFixture(t *testing.T) config.Config {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Skip("independent updater validation requires isolated root")
	}
	root, err := os.MkdirTemp("/", "newempire-updater-test-")
	updaterMust(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(root) })

	c := config.Default()
	c.SourcePath = filepath.Join(root, "config.json")
	updaterMust(t, os.WriteFile(c.SourcePath, []byte(`{"listen":"127.0.0.1:8080"}`), 0600))
	c.InstallDir = filepath.Join(root, "install")
	versionDir := filepath.Join(c.InstallDir, "versions", "1.0.0")
	updaterMust(t, os.MkdirAll(filepath.Join(c.InstallDir, "updates"), 0700))
	updaterMust(t, os.MkdirAll(versionDir, 0700))
	updaterMust(t, os.Symlink("versions/1.0.0", filepath.Join(c.InstallDir, "current")))
	c.DataDir = filepath.Join(root, "data")
	updaterMust(t, os.Mkdir(c.DataDir, 0700))
	updaterMust(t, os.Chown(c.DataDir, 1000, 1000))
	c.ReleasePublicKey = strings.Repeat("A", 43) + "="
	return c
}

func TestIndependentUpdateRecoversWhenNoTransactionIsPending(t *testing.T) {
	c := independentUpdateConfigFixture(t)
	if err := independentUpdate(c, []string{"recover"}); err != nil {
		t.Fatal("empty update journal should recover without changes", err)
	}
	if _, err := os.Lstat(filepath.Join(c.InstallDir, "updates", "journal.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("empty recovery created an update journal", err)
	}
}

func TestIndependentUpdateRejectsUnsupportedActionWithoutChangingJournal(t *testing.T) {
	c := independentUpdateConfigFixture(t)
	if err := independentUpdate(c, []string{"unsupported"}); err == nil || !strings.Contains(err.Error(), "unsupported independent updater action") {
		t.Fatal("unsupported update action was accepted", err)
	}
	if _, err := os.Lstat(filepath.Join(c.InstallDir, "updates", "journal.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("unsupported update action changed the journal", err)
	}
}

func TestIndependentUpdateRejectsOperationsWithoutValidTransaction(t *testing.T) {
	for _, action := range []struct{ name, version string }{{"stage", ""}, {"apply", ""}, {"apply", "1.1.0"}, {"rollback", ""}} {
		t.Run(action.name+"/"+action.version, func(t *testing.T) {
			c := independentUpdateConfigFixture(t)
			args := []string{action.name}
			if action.version != "" {
				args = append(args, action.version)
			}
			if err := independentUpdate(c, args); err == nil {
				t.Fatal("operation without a valid transaction was accepted")
			}
			if _, err := os.Lstat(filepath.Join(c.InstallDir, "updates", "journal.json")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("rejected operation changed the update journal", err)
			}
		})
	}
}

func TestIndependentUpdateRejectsMissingActionAndUntrustedRepository(t *testing.T) {
	c := independentUpdateConfigFixture(t)
	if err := independentUpdate(c, nil); err == nil || !strings.Contains(err.Error(), "action is required") {
		t.Fatal("missing update action was accepted", err)
	}
	c.ReleaseRepository = "untrusted/example"
	if err := independentUpdate(c, []string{"recover"}); err == nil || !strings.Contains(err.Error(), "official identity") {
		t.Fatal("untrusted release repository was accepted", err)
	}
}

func TestIndependentUpdateDispatchReportsSuccessfulRecovery(t *testing.T) {
	c := independentUpdateConfigFixture(t)
	root, err := os.OpenRoot(c.DataDir)
	updaterMust(t, err)
	request := panelupdate.Request{ID: strings.Repeat("a", 32), JobID: strings.Repeat("b", 32), Action: "recover", Channel: updates.Stable}
	updaterMust(t, panelupdate.WriteRequest(t.Context(), root, request))
	updaterMust(t, root.Close())
	if err := independentUpdate(c, []string{"dispatch"}); err != nil {
		t.Fatal("empty dispatched recovery should succeed", err)
	}
	root, err = os.OpenRoot(c.DataDir)
	updaterMust(t, err)
	defer root.Close()
	report, err := panelupdate.ReadReport(t.Context(), root)
	updaterMust(t, err)
	if report.RequestID != request.ID || report.JobID != request.JobID || report.Action != request.Action || report.State != "succeeded" {
		t.Fatal("dispatched recovery report does not match its request", report)
	}
}

func TestRecoverInterruptedPanelUpdatePreservesActionOnStatusError(t *testing.T) {
	c := independentUpdateConfigFixture(t)
	manager, _, err := newIndependentUpdateManager(c)
	updaterMust(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	action, selected := "check", "1.2.0"
	if err := recoverInterruptedPanelUpdate(ctx, manager, &action, &selected); !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled status check lost its error", err)
	}
	if action != "check" || selected != "1.2.0" {
		t.Fatal("failed status check changed the requested action", action, selected)
	}
}

func TestRecoverInterruptedPanelUpdateMarksAbandonedDownloadFailed(t *testing.T) {
	c := independentUpdateConfigFixture(t)
	manager, _, err := newIndependentUpdateManager(c)
	updaterMust(t, err)
	transaction := &updates.Transaction{
		ID: strings.Repeat("a", 32), Version: "1.1.0", PreviousVersion: "1.0.0",
		Schema: database.SchemaVersion, Channel: updates.Stable, State: updates.Downloading,
	}
	journal, err := json.Marshal(updates.Journal{Transaction: transaction, History: []updates.Event{}})
	updaterMust(t, err)
	updaterMust(t, os.WriteFile(filepath.Join(c.InstallDir, "updates", "journal.json"), journal, 0600))

	action, selected := "check", ""
	err = recoverInterruptedPanelUpdate(t.Context(), manager, &action, &selected)
	if err == nil || !strings.Contains(err.Error(), "interrupted panel update recovered") {
		t.Fatal("interrupted download was not recovered before dispatch", err)
	}
	if action != "recover" || selected != transaction.Version {
		t.Fatal("recovery did not update the reported action/version", action, selected)
	}
	got, err := manager.Status(t.Context())
	updaterMust(t, err)
	if got.Transaction == nil || got.Transaction.State != updates.Failed {
		t.Fatal("interrupted download was not recorded as failed", got.Transaction)
	}
}
