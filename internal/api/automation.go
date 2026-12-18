package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/scheduler"
	"github.com/gabrielpgava/newempire-server-control/internal/updates"
)

type ContentPolicy struct {
	Mode            string `json:"mode"`
	IntervalHours   int    `json:"interval_hours"`
	WindowStart     string `json:"window_start"`
	WindowEnd       string `json:"window_end"`
	Timezone        string `json:"timezone"`
	PostponePlayers bool   `json:"postpone_players"`
}

func defaultContentPolicy() ContentPolicy {
	return ContentPolicy{Mode: "manual", IntervalHours: 24, WindowStart: "02:00", WindowEnd: "04:00", Timezone: "UTC", PostponePlayers: true}
}
func (p ContentPolicy) Validate() error {
	if p.Mode != "manual" && p.Mode != "notify" && p.Mode != "automatic-safe" {
		return errors.New("invalid content update policy")
	}
	if p.IntervalHours < 1 || p.IntervalHours > 168 {
		return errors.New("check interval must be between 1 and 168 hours")
	}
	_, err := scheduler.InWindow(time.Now(), p.Timezone, p.WindowStart, p.WindowEnd)
	return err
}

func (a *App) pollPolicies(ctx context.Context, now time.Time) error {
	all, err := a.Instances.ListActive(ctx)
	if err != nil {
		return err
	}
	for _, i := range all {
		if _, pending, err := a.backupSaveRecoveryState(ctx, i.ID); err != nil {
			return err
		} else if pending {
			continue
		}
		retention := retentionPolicy{KeepLast: 7}
		if err := a.setting(ctx, "backup-retention", &retention); err != nil {
			return err
		}
		if retention.Enabled {
			var next int64
			if err := a.setting(ctx, "retention-next:"+i.ID, &next); err != nil {
				return err
			}
			if next <= now.Unix() {
				if _, err := a.Jobs.Enqueue(ctx, i.ID, "retention", map[string]any{}, fmt.Sprintf("retention:%s:%d", i.ID, now.Unix()/86400), -40); err != nil {
					return err
				}
				if err := a.saveSetting(ctx, "retention-next:"+i.ID, now.Add(24*time.Hour).Unix()); err != nil {
					return err
				}
			}
		}
		p := defaultContentPolicy()
		if err := a.setting(ctx, "mods-policy:"+i.ID, &p); err != nil {
			return err
		}
		if err := p.Validate(); err != nil {
			return err
		}
		if p.Mode == "manual" {
			continue
		}
		var checked int64
		if err := a.setting(ctx, "mods-next:"+i.ID, &checked); err != nil {
			return err
		}
		inside, err := scheduler.InWindow(now, p.Timezone, p.WindowStart, p.WindowEnd)
		if err != nil {
			return err
		}
		var pending bool
		if err := a.setting(ctx, "mods-pending:"+i.ID, &pending); err != nil {
			return err
		}
		maintenance := p.Mode == "automatic-safe" && inside && pending
		if checked > now.Unix() && !maintenance {
			continue
		}
		key := fmt.Sprintf("policy-mods:%s:%d", i.ID, now.Unix()/int64(p.IntervalHours*3600))
		if maintenance {
			key = fmt.Sprintf("maintenance-mods:%s:%d", i.ID, now.Unix()/900)
		}
		if _, err := a.Jobs.Enqueue(ctx, i.ID, "mod_check", map[string]any{"scheduled": true}, key, -20); err != nil {
			return err
		}
		if err := a.saveSetting(ctx, "mods-next:"+i.ID, now.Add(time.Duration(p.IntervalHours)*time.Hour).Unix()); err != nil {
			return err
		}
	}
	updatePolicy := defaultPanelPolicy()
	if err := a.setting(ctx, "updates-policy", &updatePolicy); err != nil {
		return err
	}
	if err := updatePolicy.Validate(); err != nil {
		return err
	}
	if updatePolicy.Mode != "" && updatePolicy.Mode != "disabled" {
		if _, err := a.updateManager(); err != nil {
			return nil
		}
		var next int64
		if err := a.setting(ctx, "updates-next", &next); err != nil {
			return err
		}
		var available updates.CheckResult
		if err := a.setting(ctx, "updates-available", &available); err != nil {
			return err
		}
		inside, err := scheduler.InWindow(now, updatePolicy.Timezone, updatePolicy.WindowStart, updatePolicy.WindowEnd)
		if err != nil {
			return err
		}
		maintenance := updatePolicy.Mode == "automatic" && inside && now.Unix() >= updatePolicy.PostponeUntil && available.Available != nil
		if next <= now.Unix() || maintenance {
			key := fmt.Sprintf("panel-check:%d", now.Unix()/int64(max(updatePolicy.IntervalHours, 1)*3600))
			if maintenance {
				key = fmt.Sprintf("panel-maintenance:%d", now.Unix()/900)
			}
			if _, err := a.Jobs.Enqueue(ctx, "", "panel_check", map[string]any{"scheduled": true}, key, -30); err != nil {
				return err
			}
			if err := a.saveSetting(ctx, "updates-next", now.Add(time.Duration(max(updatePolicy.IntervalHours, 1))*time.Hour).Unix()); err != nil {
				return err
			}
		}
	}
	return nil
}
