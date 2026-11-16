package api

import (
	"context"
	"log/slog"
	"time"
)

func (a *App) background(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	lastMetrics := time.Time{}
	for {
		now := time.Now()
		a.reconcileUpdates(ctx)
		if err := a.Schedules.Tick(ctx, now); err != nil && ctx.Err() == nil {
			slog.Error("scheduler tick", "error", err)
		}
		if now.Sub(lastMetrics) >= time.Duration(max(a.Config.MetricsIntervalSeconds, 30))*time.Second {
			if err := a.sampleMetrics(ctx, now); err != nil && ctx.Err() == nil {
				slog.Warn("runtime metrics sample incomplete", "error", err)
			}
			lastMetrics = now
		}
		if err := a.pollPolicies(ctx, now); err != nil && ctx.Err() == nil {
			slog.Error("automation policy check", "error", err)
		}
		if err := a.deliverNotifications(ctx, now); err != nil && ctx.Err() == nil {
			slog.Warn("notification delivery deferred", "error", err)
		}
		if a.Uploads != nil {
			if err := a.Uploads.Prune(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("upload expiry cleanup deferred", "error", err)
			}
		}
		if _, err := a.DB.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<?", now.Unix()); err != nil && ctx.Err() == nil {
			slog.Warn("expire sessions", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
