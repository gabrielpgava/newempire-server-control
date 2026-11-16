package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"
)

func (a *App) sampleMetrics(ctx context.Context, now time.Time) error {
	all, err := a.Instances.ListActive(ctx)
	if err != nil {
		return fmt.Errorf("list instances for metrics: %w", err)
	}
	var failures []error
	for _, i := range all {
		instance, err := a.Instances.Get(ctx, i.ID)
		if err != nil {
			failures = append(failures, fmt.Errorf("load instance %s for metrics: %w", i.ID, err))
			continue
		}
		sampleCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		status, err := a.runtimeStatus(sampleCtx, instance)
		cancel()
		if err != nil {
			failures = append(failures, fmt.Errorf("read instance %s metrics: %w", i.ID, err))
			continue
		}
		var previous string
		if err := a.DB.QueryRowContext(ctx, "SELECT state FROM metrics WHERE instance_id=? ORDER BY time DESC LIMIT 1", i.ID).Scan(&previous); err != nil && !errors.Is(err, sql.ErrNoRows) {
			failures = append(failures, fmt.Errorf("read previous instance %s state: %w", i.ID, err))
		}
		if _, err := a.DB.ExecContext(ctx, "INSERT OR REPLACE INTO metrics(instance_id,time,state,memory_bytes,cpu_seconds,memory_available,cpu_available) VALUES(?,?,?,?,?,?,?)", i.ID, now.Unix(), status.State, status.MemoryBytes, status.CPUSeconds, status.MemoryAvailable, status.CPUAvailable); err != nil {
			failures = append(failures, fmt.Errorf("save instance %s metrics: %w", i.ID, err))
			continue
		}
		root, err := a.Instances.OpenRoot(i.Root)
		if err != nil {
			failures = append(failures, fmt.Errorf("open instance %s for disk metrics: %w", i.ID, err))
		} else {
			available, diskErr := freeDisk(root)
			closeErr := root.Close()
			if err := errors.Join(diskErr, closeErr); err != nil {
				failures = append(failures, fmt.Errorf("read instance %s free storage: %w", i.ID, err))
			} else {
				var warned bool
				if err := a.setting(ctx, "disk-alert:"+i.ID, &warned); err != nil {
					failures = append(failures, fmt.Errorf("read instance %s storage alert state: %w", i.ID, err))
				} else {
					low := available < a.Config.DiskWarningBytes
					if low && !warned {
						a.notify(ctx, "storage_threshold", i.ID, "")
					}
					if err := a.saveSetting(ctx, "disk-alert:"+i.ID, low); err != nil {
						failures = append(failures, fmt.Errorf("save instance %s storage alert state: %w", i.ID, err))
					}
				}
			}
		}
		if previous == "ready" && (status.State == "crashed" || status.State == "offline") {
			var running int
			if err := a.DB.QueryRowContext(ctx, "SELECT count(*) FROM jobs WHERE instance_id=? AND state='running'", i.ID).Scan(&running); err != nil {
				failures = append(failures, fmt.Errorf("read instance %s running jobs: %w", i.ID, err))
			} else if running == 0 {
				a.notify(ctx, "server_crashed", i.ID, "")
			}
		}
	}
	if _, err := a.DB.ExecContext(ctx, "DELETE FROM metrics WHERE time<?", now.Add(-time.Duration(max(a.Config.MetricsRetentionDays, 1))*24*time.Hour).Unix()); err != nil {
		failures = append(failures, fmt.Errorf("prune metric history: %w", err))
	}
	return errors.Join(failures...)
}

func (a *App) metrics(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.QueryContext(r.Context(), "SELECT time,state,memory_bytes,cpu_seconds,memory_available,cpu_available FROM metrics WHERE instance_id=? ORDER BY time DESC LIMIT 288", instance(r).ID)
	if err != nil {
		fail(w, 500, errors.New("could not read metric history"))
		return
	}
	defer rows.Close()
	all := []map[string]any{}
	for rows.Next() {
		var at, memory int64
		var cpu float64
		var state string
		var memoryAvailable, cpuAvailable bool
		if err := rows.Scan(&at, &state, &memory, &cpu, &memoryAvailable, &cpuAvailable); err != nil {
			fail(w, 500, errors.New("could not read metric history"))
			return
		}
		var memoryValue, cpuValue any
		if memoryAvailable {
			memoryValue = memory
		}
		if cpuAvailable {
			cpuValue = cpu
		}
		all = append(all, map[string]any{
			"time": at, "state": state,
			"memory_bytes": memoryValue, "memory_available": memoryAvailable,
			"cpu_seconds": cpuValue, "cpu_available": cpuAvailable,
		})
	}
	if err := rows.Err(); err != nil {
		fail(w, 500, errors.New("could not read metric history"))
		return
	}
	respond(w, 200, all)
}
