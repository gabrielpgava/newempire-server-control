package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/gabrielpgava/newempire-server-control/internal/notifications"
)

func TestNotificationHistoryIsPermissionScopedAndReportsDeliveryState(t *testing.T) {
	h := newHarness(t, nil)
	events := []struct {
		event     notifications.Event
		delivered bool
		attempts  int
		lastError string
	}{
		{
			event: notifications.Event{
				ID:         model.NewID(),
				Kind:       notifications.ServerCrashed,
				InstanceID: h.instance.ID,
				OccurredAt: time.Unix(1_800_000_001, 0).UTC(),
			},
			attempts: 1,
		},
		{
			event: notifications.Event{
				ID:         model.NewID(),
				Kind:       notifications.BackupFailed,
				InstanceID: model.NewID(),
				OccurredAt: time.Unix(1_800_000_002, 0).UTC(),
			},
			attempts:  5,
			lastError: "private-delivery-diagnostic",
		},
		{
			event: notifications.Event{
				ID:         model.NewID(),
				Kind:       notifications.UpdateAvailable,
				OccurredAt: time.Unix(1_800_000_003, 0).UTC(),
			},
			delivered: true,
		},
	}
	for _, item := range events {
		raw, err := json.Marshal(item.event)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.app.DB.Exec(
			"INSERT INTO notifications(id,time,level,message,delivered,attempts,next_attempt,last_error) VALUES(?,?,?,?,?,?,?,?)",
			item.event.ID, item.event.OccurredAt.Unix(), item.event.Kind, string(raw),
			item.delivered, item.attempts, item.event.OccurredAt.Unix(), item.lastError,
		); err != nil {
			t.Fatal(err)
		}
	}

	type notificationView struct {
		ID            string `json:"id"`
		InstanceID    string `json:"instance_id"`
		Summary       string `json:"summary"`
		DeliveryState string `json:"delivery_state"`
	}
	ownerResponse := h.request(t, "GET", "/notifications", nil, &h.session, false)
	var ownerItems []notificationView
	if err := json.Unmarshal(ownerResponse.Body.Bytes(), &ownerItems); err != nil || ownerResponse.Code != 200 {
		t.Fatalf("owner notification response: HTTP %d %s (%v)", ownerResponse.Code, ownerResponse.Body.String(), err)
	}
	if len(ownerItems) != len(events) {
		t.Fatalf("owner saw %d notification events, want %d", len(ownerItems), len(events))
	}
	deliveryStates := map[string]string{}
	for _, item := range ownerItems {
		if item.Summary == "" {
			t.Fatalf("notification %s has no human-readable summary", item.ID)
		}
		deliveryStates[item.ID] = item.DeliveryState
	}
	if deliveryStates[events[0].event.ID] != "pending" ||
		deliveryStates[events[1].event.ID] != "failed" ||
		deliveryStates[events[2].event.ID] != "delivered" {
		t.Fatalf("incorrect notification delivery states: %v", deliveryStates)
	}
	if strings.Contains(ownerResponse.Body.String(), events[1].lastError) {
		t.Fatal("notification history exposed a private delivery diagnostic")
	}

	viewer, err := h.app.Auth.CreateUser(t.Context(), "viewer", "controlled-password", "viewer", false)
	if err != nil {
		t.Fatal(err)
	}
	viewerSession, err := h.app.Auth.Login(t.Context(), viewer.Username, "controlled-password", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.app.DB.Exec("INSERT INTO instance_permissions VALUES(?,?,?)", viewer.ID, h.instance.ID, "viewer"); err != nil {
		t.Fatal(err)
	}
	viewerResponse := h.request(t, "GET", "/notifications", nil, &viewerSession, false)
	var viewerItems []notificationView
	if err := json.Unmarshal(viewerResponse.Body.Bytes(), &viewerItems); err != nil || viewerResponse.Code != 200 {
		t.Fatalf("viewer notification response: HTTP %d %s (%v)", viewerResponse.Code, viewerResponse.Body.String(), err)
	}
	if len(viewerItems) != 1 || viewerItems[0].ID != events[0].event.ID || viewerItems[0].InstanceID != h.instance.ID {
		t.Fatalf("viewer saw notifications outside its instance grant: %+v", viewerItems)
	}
}
