package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/auth"
	"github.com/gabrielpgava/newempire-server-control/internal/notifications"
)

type notificationView struct {
	ID            string    `json:"id"`
	Kind          string    `json:"kind"`
	Summary       string    `json:"summary"`
	InstanceID    string    `json:"instance_id,omitempty"`
	JobID         string    `json:"job_id,omitempty"`
	OccurredAt    time.Time `json:"occurred_at"`
	DeliveryState string    `json:"delivery_state"`
}

func (a *App) listNotifications(w http.ResponseWriter, r *http.Request) {
	user := session(r).User
	admin := auth.Permitted(user.Role, "admin")
	visibleInstances := map[string]struct{}{}
	if !admin {
		permissions, err := a.DB.QueryContext(r.Context(), "SELECT instance_id,role FROM instance_permissions WHERE user_id=?", user.ID)
		if err != nil {
			fail(w, 500, errors.New("could not read notification permissions"))
			return
		}
		for permissions.Next() {
			var instanceID, role string
			if err := permissions.Scan(&instanceID, &role); err != nil {
				permissions.Close()
				fail(w, 500, errors.New("could not read notification permissions"))
				return
			}
			if auth.Permitted(role, "viewer") {
				visibleInstances[instanceID] = struct{}{}
			}
		}
		if err := permissions.Err(); err != nil {
			permissions.Close()
			fail(w, 500, errors.New("could not read notification permissions"))
			return
		}
		if err := permissions.Close(); err != nil {
			fail(w, 500, errors.New("could not read notification permissions"))
			return
		}
	}
	rows, err := a.DB.QueryContext(r.Context(), "SELECT id,message,delivered,attempts FROM notifications ORDER BY time DESC LIMIT 100")
	if err != nil {
		fail(w, 500, errors.New("could not read notification history"))
		return
	}
	defer rows.Close()
	items := []notificationView{}
	for rows.Next() {
		var id, raw string
		var delivered bool
		var attempts int
		if err := rows.Scan(&id, &raw, &delivered, &attempts); err != nil {
			fail(w, 500, errors.New("could not read notification history"))
			return
		}
		var event notifications.Event
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			fail(w, 500, errors.New("notification history contains an invalid event"))
			return
		}
		if event.InstanceID == "" && !admin {
			continue
		}
		if _, visible := visibleInstances[event.InstanceID]; !admin && !visible {
			continue
		}
		if event.Validate() != nil || event.ID != id {
			fail(w, 500, errors.New("notification history contains an invalid event"))
			return
		}
		state := "pending"
		if delivered {
			state = "delivered"
		} else if attempts >= 5 {
			state = "failed"
		}
		items = append(items, notificationView{
			ID:            event.ID,
			Kind:          event.Kind,
			Summary:       event.Summary(),
			InstanceID:    event.InstanceID,
			JobID:         event.JobID,
			OccurredAt:    event.OccurredAt,
			DeliveryState: state,
		})
	}
	if err := rows.Err(); err != nil {
		fail(w, 500, errors.New("could not read notification history"))
		return
	}
	respond(w, 200, items)
}
