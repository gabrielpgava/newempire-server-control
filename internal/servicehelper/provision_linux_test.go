//go:build linux

package servicehelper

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProvisionWithPolicyRejectsInvalidInputBeforeSystemChanges(t *testing.T) {
	if os.Getuid() != 0 || os.Geteuid() != 0 {
		t.Skip("requires root identity in an isolated Linux test container")
	}
	if err := provisionWithPolicy(context.Background(), testPolicy(), bytes.NewReader([]byte("{")), request{op: "provision"}); err == nil {
		t.Fatal("malformed instance input accepted")
	}

	instance := testInstance()
	instance.JavaPath = "/usr/bin/true"
	p := testPolicy()
	p.JavaPaths = []string{instance.JavaPath}
	data, err := json.Marshal(instance)
	if err != nil {
		t.Fatal(err)
	}
	err = provisionWithPolicy(context.Background(), p, bytes.NewReader(data), request{op: "reconfigure", id: "11111111111111111111111111111111"})
	if err == nil || err.Error() != "reconfiguration ID differs from its registered instance" {
		t.Fatalf("reconfiguration identity mismatch was not rejected first: %v", err)
	}

	instance.JavaPath = "/servicehelper-test-missing-java"
	p.JavaPaths = []string{instance.JavaPath}
	data, err = json.Marshal(instance)
	if err != nil {
		t.Fatal(err)
	}
	if err := provisionWithPolicy(context.Background(), p, bytes.NewReader(data), request{op: "provision"}); err == nil {
		t.Fatal("provisioning continued with a missing approved Java executable")
	}
}

func TestValidateProvisionPrerequisitesWithChecksExecutablesAndRoots(t *testing.T) {
	base := rootOwnedTestDir(t)
	managedRoot := filepath.Join(base, "managed")
	adoptRoot := filepath.Join(base, "adopt")
	for _, root := range []string{managedRoot, adoptRoot} {
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
	}
	p := policy{ManagedRoot: managedRoot, AdoptRoots: []string{adoptRoot}}
	instance := testInstance()
	instance.JavaPath = "/approved/java"
	var executablePaths, openedRoots []string
	checkExecutable := func(path string) error {
		executablePaths = append(executablePaths, path)
		return nil
	}
	openTrustedDir := func(path string) (*os.File, error) {
		openedRoots = append(openedRoots, path)
		return trustedDir(path)
	}
	if err := validateProvisionPrerequisitesWith(p, instance, checkExecutable, openTrustedDir); err != nil {
		t.Fatal(err)
	}
	wantExecutables := []string{instance.JavaPath, controlPath, systemctl}
	if strings.Join(executablePaths, "\x00") != strings.Join(wantExecutables, "\x00") {
		t.Fatalf("executable checks = %v, want %v", executablePaths, wantExecutables)
	}
	wantRoots := []string{managedRoot, adoptRoot}
	if strings.Join(openedRoots, "\x00") != strings.Join(wantRoots, "\x00") {
		t.Fatalf("trusted roots = %v, want %v", openedRoots, wantRoots)
	}

	checkErr := errors.New("executable rejected")
	executablePaths = nil
	openedRoots = nil
	if err := validateProvisionPrerequisitesWith(p, instance, func(path string) error {
		executablePaths = append(executablePaths, path)
		if path == controlPath {
			return checkErr
		}
		return nil
	}, openTrustedDir); err != checkErr {
		t.Fatalf("executable failure = %v, want %v", err, checkErr)
	}
	if len(executablePaths) != 2 || len(openedRoots) != 0 {
		t.Fatalf("validation continued after executable failure: executables=%v roots=%v", executablePaths, openedRoots)
	}

	rootErr := errors.New("trusted root rejected")
	openedRoots = nil
	if err := validateProvisionPrerequisitesWith(p, instance, checkExecutable, func(path string) (*os.File, error) {
		openedRoots = append(openedRoots, path)
		if path == adoptRoot {
			return nil, rootErr
		}
		return trustedDir(path)
	}); err != rootErr {
		t.Fatalf("trusted-root failure = %v, want %v", err, rootErr)
	}
	if strings.Join(openedRoots, "\x00") != strings.Join(wantRoots, "\x00") {
		t.Fatalf("trusted roots checked before failure = %v, want %v", openedRoots, wantRoots)
	}
}

func TestProvisionRegistrationStopsOnPanelLookupFailure(t *testing.T) {
	p := testPolicy()
	p.PanelUser = "servicehelper-test-no-such-panel"
	r := &fakeRunner{}
	if err := provisionRegistration(context.Background(), r, p, request{op: "provision"}, testInstance()); err == nil {
		t.Fatal("provisioning continued without the configured panel account")
	}
	if len(r.calls) != 0 {
		t.Fatalf("system account command ran after panel lookup failure: %+v", r.calls)
	}
}

func TestProvisionUnderRegistryLockRejectsUnregisteredInstanceBeforeAudit(t *testing.T) {
	if _, err := os.Lstat(manifestDir); err == nil {
		t.Skip("refusing to inspect an installed service registry")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	r := &fakeRunner{}
	err := provisionUnderRegistryLock(context.Background(), r, testPolicy(), request{op: "reconfigure", id: testID}, testInstance())
	if err == nil || err.Error() != "instance is not root-registered; run install-service from an administrator shell" {
		t.Fatalf("missing registration was not rejected before audit: %v", err)
	}
	if len(r.calls) != 0 {
		t.Fatalf("system commands ran before registration validation: %+v", r.calls)
	}
}

func TestPersistProvisionedManifestWritesFixtureRegistration(t *testing.T) {
	for _, tc := range []struct {
		name        string
		reconfigure bool
		autoStart   bool
		wantArgs    []string
	}{
		{name: "register", reconfigure: false, autoStart: false, wantArgs: []string{"daemon-reload"}},
		{name: "reconfigure-disable", reconfigure: true, autoStart: false, wantArgs: []string{"daemon-reload", "disable " + unitName(testID)}},
		{name: "reconfigure-autostart", reconfigure: true, autoStart: true, wantArgs: []string{"daemon-reload"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := rootOwnedTestDir(t)
			unitDir := filepath.Join(dir, "systemd")
			manifestDir := filepath.Join(dir, "instances")
			if err := os.Mkdir(unitDir, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(manifestDir, 0700); err != nil {
				t.Fatal(err)
			}
			instance := testInstance()
			instance.AutoStart = tc.autoStart
			m := manifest{Instance: instance, Device: 1, Inode: 2, UID: 1001, GID: 1002}
			unitPath := filepath.Join(unitDir, unitName(instance.ID))
			manifestPath := filepath.Join(manifestDir, instance.ID+".json")
			if tc.reconfigure {
				if err := os.WriteFile(unitPath, []byte("old unit"), 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(manifestPath, []byte("old manifest"), 0600); err != nil {
					t.Fatal(err)
				}
			}

			r := &fakeRunner{}
			op := "provision"
			if tc.reconfigure {
				op = "reconfigure"
			}
			if err := persistProvisionedManifestAt(context.Background(), r, request{op: op}, m, unitDir, manifestDir); err != nil {
				t.Fatal(err)
			}
			unit, err := os.ReadFile(unitPath)
			if err != nil || string(unit) != string(renderUnit(instance)) {
				t.Fatalf("unit write = %q, %v", unit, err)
			}
			data, err := os.ReadFile(manifestPath)
			var written manifest
			if err != nil || json.Unmarshal(data, &written) != nil || written != m {
				t.Fatalf("manifest write = %q, %v", data, err)
			}
			for path, wantMode := range map[string]os.FileMode{unitPath: 0644, manifestPath: 0600} {
				info, err := os.Stat(path)
				if err != nil || info.Mode().Perm() != wantMode {
					t.Fatalf("file %s mode = %v, %v", path, info, err)
				}
			}
			if len(r.calls) != len(tc.wantArgs) {
				t.Fatalf("unexpected systemctl calls: %+v", r.calls)
			}
			for idx, want := range tc.wantArgs {
				if r.calls[idx].path != systemctl || strings.Join(r.calls[idx].args, " ") != want {
					t.Fatalf("call %d = %+v, want %q", idx, r.calls[idx], want)
				}
			}
		})
	}
}

type provisionAuditRecorder struct {
	notices []string
	failAt  int
	failure error
}

func (j *provisionAuditRecorder) Notice(message string) error {
	j.notices = append(j.notices, message)
	if j.failAt == len(j.notices) {
		return j.failure
	}
	return nil
}

func TestAuditProvisionRegistrationPreservesRequestAndOutcome(t *testing.T) {
	operationError := errors.New("fixture failed\nwith another line")
	for _, tc := range []struct {
		name        string
		operation   error
		journalFail bool
		want        []string
	}{
		{name: "success", want: []string{"requested registration " + testID, "succeeded registration " + testID}},
		{name: "operation failure", operation: operationError, want: []string{"requested registration " + testID, "failed " + safeDiagnostic(operationError) + " registration " + testID}},
		{name: "request audit failure", journalFail: true, want: []string{"requested registration " + testID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			journalErr := errors.New("audit write failed")
			journal := &provisionAuditRecorder{failure: journalErr}
			if tc.journalFail {
				journal.failAt = 1
			}
			operationCalled := false
			err := auditProvisionRegistration(journal, testID, func() error {
				operationCalled = true
				return tc.operation
			})
			if strings.Join(journal.notices, "\n") != strings.Join(tc.want, "\n") {
				t.Fatalf("audit notices = %q, want %q", journal.notices, tc.want)
			}
			if tc.journalFail {
				if err != journalErr || operationCalled {
					t.Fatalf("request audit failure = %v, operationCalled=%v", err, operationCalled)
				}
				return
			}
			if err != tc.operation || !operationCalled {
				t.Fatalf("operation result = %v, operationCalled=%v", err, operationCalled)
			}
		})
	}
}

func TestPrepareProvisionedManifestAtPreservesAdoptedRoot(t *testing.T) {
	if _, err := os.Stat("/usr/bin/true"); err != nil {
		t.Skip("trusted test executable is unavailable")
	}
	panel, err := lookupAccount("nobody")
	if err != nil {
		t.Skipf("test panel account unavailable: %v", err)
	}
	for _, existingUnit := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing unit", true: "existing stopped unit"}[existingUnit], func(t *testing.T) {
			m := testDataManifest(t)
			m.Instance.Adopted = true
			m.UID, m.GID = ^uint32(0), ^uint32(0)
			if err := os.Chmod(m.Instance.Root, 0777); err != nil {
				t.Fatal(err)
			}
			base := rootOwnedTestDir(t)
			unitDir := filepath.Join(base, "units")
			if err := os.Mkdir(unitDir, 0700); err != nil {
				t.Fatal(err)
			}
			unitPath := filepath.Join(unitDir, unitName(m.Instance.ID))
			if existingUnit {
				if err := os.WriteFile(unitPath, []byte("fixture unit"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			r := &fakeRunner{handle: func(c runCall) ([]byte, error) {
				if len(c.args) > 1 && c.args[1] == "--property=MainPID" {
					return []byte("0\n"), nil
				}
				if len(c.args) > 1 && c.args[1] == "--property=ActiveState" {
					return []byte("inactive\n"), nil
				}
				return nil, nil
			}}
			p := testPolicy()
			p.PanelUser = "nobody"
			mc := account{uid: m.UID, gid: m.GID, groups: map[uint32]bool{m.GID: true}}
			prepared, err := prepareProvisionedManifestAt(context.Background(), r, p, m.Instance, panel, mc, unitDir)
			if err != nil {
				t.Fatal(err)
			}
			if prepared.Instance.Root != m.Instance.Root || prepared.Device != m.Device || prepared.Inode != m.Inode {
				t.Fatalf("adopted registration identity changed: %+v", prepared)
			}
			wantCalls := 0
			if existingUnit {
				wantCalls = 2
			}
			if len(r.calls) != wantCalls {
				t.Fatalf("stopped-unit checks = %d calls, want %d", len(r.calls), wantCalls)
			}
			info, err := os.Stat(m.Instance.Root)
			if err != nil || info.Mode().Perm() != 0777 {
				t.Fatalf("adopted root permissions changed: %v, %v", info, err)
			}
		})
	}
}
