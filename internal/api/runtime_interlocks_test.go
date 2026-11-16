package api

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func TestRuntimePlanRejectsPendingRestoreBeforeUpstreamAccess(t *testing.T) {
	h := newHarness(t, nil)
	requests := 0
	h.app.Fabric = fabric.NewClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		requests++
		return nil, errors.New("unexpected Fabric request")
	})})
	if err := h.app.saveSetting(t.Context(), "restore-pending:"+h.instance.ID, map[string]bool{"pending": true}); err != nil {
		t.Fatal(err)
	}

	_, err := h.app.runtimePlan(t.Context(), h.instance, runtimeRequest{})
	if err == nil || !strings.Contains(err.Error(), "interrupted restore") || requests != 0 {
		t.Fatalf("runtime planning bypassed pending restore state: err=%v upstream_requests=%d", err, requests)
	}
}

func TestVerifiedRestoreResolvesPendingRuntimeJobAsSuperseded(t *testing.T) {
	h := newHarness(t, nil)
	jobID := model.NewID()
	if _, err := h.app.DB.ExecContext(t.Context(),
		"INSERT INTO jobs(id,instance_id,kind,payload,state,step,cancellable,created_at) VALUES(?,?,?,?,?,?,?,?)",
		jobID, h.instance.ID, "runtime", `{}`, "interrupted", jobs.AwaitingVerificationStep, false, time.Now().Unix(),
	); err != nil {
		t.Fatal(err)
	}
	if err := h.app.saveSetting(t.Context(), "runtime-pending:"+h.instance.ID, runtimeRecovery{JobID: jobID}); err != nil {
		t.Fatal(err)
	}
	current := h.instance
	current.MinecraftVersion = "migrated-fixture"
	current.LoaderVersion = "0.99.0"
	backupID := model.NewID()

	if err := h.app.finishBackupRestore(t.Context(), current, h.instance, backupID); err != nil {
		t.Fatal(err)
	}
	job, err := h.app.Jobs.Get(t.Context(), jobID)
	if err != nil {
		t.Fatal(err)
	}
	if job.State != "failed" || !strings.Contains(job.Error, "runtime update") {
		t.Fatalf("restore did not resolve the superseded runtime job: %+v", job)
	}
	var pending bool
	if err := h.app.DB.QueryRowContext(t.Context(), "SELECT EXISTS(SELECT 1 FROM settings WHERE key=?)", "runtime-pending:"+h.instance.ID).Scan(&pending); err != nil || pending {
		t.Fatalf("runtime pending marker remained after verified restore: pending=%t err=%v", pending, err)
	}
}
