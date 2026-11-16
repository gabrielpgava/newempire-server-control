package api

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/gabrielpgava/newempire-server-control/internal/scheduler"
)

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
