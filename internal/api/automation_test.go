package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/gabrielpgava/newempire-server-control/internal/scheduler"
)

type scheduledBackupRuntime struct {
	*fakeRuntime
	status model.RuntimeStatus
}

func (r scheduledBackupRuntime) Status(context.Context, model.Instance) (model.RuntimeStatus, error) {
	return r.status, nil
}

func (r scheduledBackupRuntime) Start(context.Context, model.Instance) error {
	return errors.New("scheduled backup attempted to start Minecraft")
}

func (r scheduledBackupRuntime) Stop(ctx context.Context, i model.Instance) error {
	_, err := r.Command(ctx, i, "systemd stop")
	return err
}

func TestScheduledBackupNeverStopsMinecraft(t *testing.T) {
	for _, test := range []struct {
		name   string
		status model.RuntimeStatus
		state  string
		saves  []string
	}{
		{"ready", model.RuntimeStatus{State: "running", Ready: true, PID: 123}, "succeeded", []string{"save-off", "save-all flush", "save-on"}},
		{"stopped", model.RuntimeStatus{State: "stopped"}, "succeeded", nil},
		{"starting", model.RuntimeStatus{State: "running", PID: 123}, "failed", nil},
		{"unknown", model.RuntimeStatus{State: "unknown"}, "failed", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newHarness(t, nil)
			h.app.Wait()
			h.app = New(h.app.Config, h.app.DB, h.app.Vault, scheduledBackupRuntime{h.runtime, test.status}, h.app.Version, nil)
			h.app.Prepare = func(context.Context, model.Instance) error { return nil }
			if err := h.app.Start(t.Context()); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(h.app.Wait)

			job, err := h.app.Jobs.Enqueue(t.Context(), h.instance.ID, "backup", map[string]bool{"scheduled": true}, "", -10)
			if err != nil {
				t.Fatal(err)
			}
			job = h.wait(t, job.ID)
			if job.State != test.state {
				t.Fatalf("job state = %s, want %s: %s", job.State, test.state, job.Error)
			}
			h.runtime.mu.Lock()
			commands := slices.Clone(h.runtime.commands)
			h.runtime.mu.Unlock()
			if !slices.Equal(commands, test.saves) {
				t.Fatalf("commands = %v, want %v", commands, test.saves)
			}
			if test.state == "failed" {
				var alerted bool
				err := h.app.DB.QueryRowContext(t.Context(), "SELECT EXISTS(SELECT 1 FROM notifications WHERE level='backup_failed' AND json_extract(message, '$.job_id')=?)", job.ID).Scan(&alerted)
				if err != nil || !alerted {
					t.Fatalf("missing scheduled backup failure alert: %v", err)
				}
			}
		})
	}
}

func TestManualBackupCannotSelectScheduledPolicy(t *testing.T) {
	h := newHarness(t, nil)
	response := h.request(t, http.MethodPost, "/instances/"+h.instance.ID+"/backups", map[string]bool{"scheduled": true}, &h.session, true)
	decodeResponse[map[string]string](t, response, http.StatusBadRequest)
}

func TestDueScheduleCreatesOneDurableJobAndAdvancesItsRun(t *testing.T) {
	h := newHarness(t, nil)
	now := time.Now().UTC().Truncate(time.Minute)
	saved, err := h.app.Schedules.Save(t.Context(), scheduler.Schedule{
		InstanceID: h.instance.ID,
		Kind:       "backup",
		Hour:       now.Hour(),
		Minute:     now.Minute(),
		Weekdays:   []int{int(now.Weekday())},
		Timezone:   "UTC",
		Enabled:    true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.ExecContext(t.Context(), "UPDATE schedules SET next_run=? WHERE id=?", now.Add(-time.Minute).Unix(), saved.ID); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if err := h.app.Schedules.Tick(t.Context(), now); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := h.app.DB.QueryRowContext(t.Context(), "SELECT count(*) FROM jobs WHERE instance_id=? AND kind='backup'", h.instance.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("repeated scheduler ticks created %d backup jobs, want one", count)
	}
	entries, err := h.app.Schedules.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].ID != saved.ID || entries[0].LastJobID == "" || entries[0].NextRun <= now.Unix() {
		t.Fatalf("due schedule did not persist its next run and job identity: %+v", entries)
	}
	job := h.wait(t, entries[0].LastJobID)
	if job.Kind != "backup" || job.InstanceID != h.instance.ID || job.State != "succeeded" {
		t.Fatalf("scheduled backup job did not finish successfully for its instance: %+v", job)
	}
}

func TestScheduleCreationRequiresAnActiveInstance(t *testing.T) {
	h := newHarness(t, nil)
	now := time.Now().UTC()
	request := func(instanceID string) *httptest.ResponseRecorder {
		return h.request(t, "POST", "/schedules", map[string]any{
			"instance_id": instanceID,
			"kind":        "backup",
			"hour":        now.Hour(),
			"minute":      now.Minute(),
			"weekdays":    []int{int(now.Weekday())},
			"timezone":    "UTC",
			"enabled":     true,
		}, &h.session, true)
	}

	unknown := request(model.NewID())
	if unknown.Code != 404 {
		t.Fatalf("unknown instance schedule returned %d, want 404: %s", unknown.Code, unknown.Body.String())
	}
	active := request(h.instance.ID)
	saved := decodeResponse[scheduler.Schedule](t, active, 201)
	if saved.InstanceID != h.instance.ID {
		t.Fatalf("schedule was attached to %q, want %q", saved.InstanceID, h.instance.ID)
	}
	if _, err := h.app.DB.ExecContext(t.Context(), "UPDATE instances SET archived_at=? WHERE id=?", now.Unix(), h.instance.ID); err != nil {
		t.Fatal(err)
	}
	archived := request(h.instance.ID)
	if archived.Code != 404 {
		t.Fatalf("archived instance schedule returned %d, want 404: %s", archived.Code, archived.Body.String())
	}
}
