package api

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func (a *App) registerLifecycleJobs() {
	for _, kind := range []string{"start", "stop", "restart"} {
		kind := kind
		a.Jobs.Register(kind, 0, func(ctx context.Context, t *jobs.Task, _ json.RawMessage) (any, error) {
			i, err := a.Instances.Get(ctx, t.Job.InstanceID)
			if err != nil {
				return nil, err
			}
			if err := t.Progress(ctx, 10, "Validating the instance runtime"); err != nil {
				return nil, err
			}
			if err := t.CommitBarrier(ctx); err != nil {
				return nil, err
			}
			if kind == "stop" || kind == "restart" {
				if err := a.stopMinecraft(ctx, i); err != nil {
					return nil, err
				}
			}
			if kind != "stop" {
				if err := a.prepareRuntimeStart(ctx, i); err != nil {
					return nil, err
				}
				if err := a.recoverPreparedContent(ctx, i); err != nil {
					return nil, err
				}
				err = a.Runtime.Start(ctx, i)
			}
			if err != nil {
				a.notify(ctx, "job_failed", i.ID, t.Job.ID)
				return nil, a.recoverFailedStart(ctx, i, err)
			}
			if kind == "stop" {
				a.notify(ctx, "server_stopped", i.ID, t.Job.ID)
				return map[string]any{"state": "offline"}, nil
			}
			if err := t.Progress(ctx, 40, "Process launched; waiting for Minecraft readiness"); err != nil {
				return nil, err
			}
			status, err := a.awaitReady(ctx, i.ID, 3*time.Minute)
			if err != nil {
				return status, a.recoverFailedStart(ctx, i, err)
			}
			if err := a.pendingContent(ctx, i, false); err != nil {
				return status, err
			}
			if err := a.completeRuntimeStart(ctx, i, true); err != nil {
				return status, err
			}
			if err := a.saveSetting(ctx, "properties-dirty:"+i.ID, false); err != nil {
				return status, err
			}
			a.notify(ctx, "server_started", i.ID, t.Job.ID)
			return status, err
		})
	}
	a.Jobs.Register("console", 0, func(ctx context.Context, t *jobs.Task, payload json.RawMessage) (any, error) {
		var body struct {
			Command string `json:"command"`
		}
		if err := json.Unmarshal(payload, &body); err != nil {
			return nil, err
		}
		i, err := a.Instances.Get(ctx, t.Job.InstanceID)
		if err != nil {
			return nil, err
		}
		if err := t.CommitBarrier(ctx); err != nil {
			return nil, err
		}
		output, err := a.runtimeCommand(ctx, i, body.Command)
		return map[string]string{"output": output}, err
	})
}

func (a *App) recoverFailedStart(ctx context.Context, i model.Instance, startErr error) error {
	recoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
	defer cancel()
	runtimeErr := a.completeRuntimeStart(recoveryCtx, i, false)
	root, openErr := a.Instances.OpenRoot(i.Root)
	if openErr != nil {
		return errors.Join(startErr, runtimeErr, openErr)
	}
	transactions, scanErr := contentTransactions(root)
	root.Close()
	if scanErr != nil {
		return errors.Join(startErr, runtimeErr, scanErr)
	}
	if len(transactions) > 0 {
		if err := a.stopMinecraft(recoveryCtx, i); err != nil {
			return errors.Join(startErr, runtimeErr, err)
		}
		return errors.Join(startErr, runtimeErr, a.pendingContent(recoveryCtx, i, true))
	}
	return errors.Join(startErr, runtimeErr)
}

func (a *App) awaitReady(ctx context.Context, id string, timeout time.Duration) (any, error) {
	i, err := a.Instances.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	timer := time.NewTicker(2 * time.Second)
	defer timer.Stop()
	for {
		status, err := a.runtimeStatus(ctx, i)
		if err == nil && status.Ready {
			return status, nil
		}
		if err == nil && status.State == "crashed" {
			return status, errors.New("Minecraft exited before readiness; inspect the console and restore point")
		}
		select {
		case <-ctx.Done():
			return nil, errors.New("Minecraft did not become ready within the health-check window; inspect its logs")
		case <-timer.C:
		}
	}
}
