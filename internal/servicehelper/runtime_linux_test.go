//go:build linux

package servicehelper

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
)

func TestRunRuntimeOperationDispatchesPanelUpdateWithInjectedExecutableCheck(t *testing.T) {
	r := &fakeRunner{handle: func(runCall) ([]byte, error) { return []byte("started"), nil }}
	var output bytes.Buffer
	checks := 0
	checkExecutables := func(operation string) error {
		checks++
		if operation != "panel-update" {
			return errors.New("unexpected executable check")
		}
		return nil
	}
	if err := runRuntimeOperationWithExecutableCheck(context.Background(), policy{}, request{op: "panel-update"}, &output, r, checkExecutables); err != nil {
		t.Fatal(err)
	}
	if checks != 1 || output.String() != "started" || len(r.calls) != 1 {
		t.Fatalf("unexpected runtime result: checks=%d output=%q calls=%#v", checks, output.String(), r.calls)
	}
	wantArgs := []string{"start", "--no-block", "new-empire-update.service"}
	if r.calls[0].path != systemctl || len(r.calls[0].args) != len(wantArgs) {
		t.Fatalf("unexpected panel-update command: %#v", r.calls[0])
	}
	for i, want := range wantArgs {
		if r.calls[0].args[i] != want {
			t.Fatalf("panel-update argument %d = %q, want %q", i, r.calls[0].args[i], want)
		}
	}
}

func TestRunRuntimeOperationFailsBeforeCommandsWithoutRegistrationOrExecutable(t *testing.T) {
	if _, err := os.Lstat(manifestDir); err == nil {
		t.Skip("refusing to inspect an installed service registry")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	r := &fakeRunner{}
	if err := runRuntimeOperation(context.Background(), testPolicy(), request{op: "status", id: testID}, &bytes.Buffer{}, r); err == nil || err.Error() != "instance is not root-registered; run install-service from an administrator shell" {
		t.Fatalf("unregistered operation did not fail closed: %v", err)
	}
	if len(r.calls) != 0 {
		t.Fatalf("system command ran before registration validation: %+v", r.calls)
	}

	executableErr := checkRuntimeExecutables("panel-update")
	if executableErr == nil {
		t.Skip("systemctl is available; missing-executable case does not apply")
	}
	if _, err := os.Lstat(configPath); err == nil {
		t.Skip("refusing to inspect an installed runtime policy")
	}
	r = &fakeRunner{}
	err := runRuntimeOperation(context.Background(), testPolicy(), request{op: "panel-update"}, &bytes.Buffer{}, r)
	if err == nil || err.Error() != executableErr.Error() {
		t.Fatalf("missing executable error changed: got %v want %v", err, executableErr)
	}
	if len(r.calls) != 0 {
		t.Fatalf("system command ran without its executable: %+v", r.calls)
	}
}

func TestRunRuntimePlatformRejectsMissingControlBeforeSyslog(t *testing.T) {
	if _, err := os.Lstat(controlPath); err == nil {
		t.Skip("control executable exists; refusing to open the audit socket in this test")
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := runRuntimePlatform(context.Background(), testPolicy(), request{op: "panel-update"}, nil, &output); err == nil {
		t.Fatal("runtime operation proceeded without the trusted control executable")
	}
	if output.Len() != 0 {
		t.Fatal("runtime output was written before the control executable check")
	}
}
