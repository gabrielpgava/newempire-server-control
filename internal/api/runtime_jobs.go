package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/gabrielpgava/newempire-server-control/internal/modrinth"
)

func (a *App) registerRuntimeJobs() {
	a.Jobs.Register("runtime", 0, func(ctx context.Context, t *jobs.Task, raw json.RawMessage) (any, error) {
		var body runtimeRequest
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, err
		}
		i, err := a.Instances.Get(ctx, t.Job.InstanceID)
		if err != nil {
			return nil, err
		}
		p, err := a.runtimePlan(ctx, i, body)
		if err != nil {
			return nil, err
		}
		if etagJSON(p) != body.PlanHash {
			return nil, errors.New("runtime migration plan changed; review it again")
		}
		if len(p.Content.Blockers) > 0 {
			return runtimeWire(p), errors.New("runtime migration is blocked by content compatibility")
		}
		root, err := a.Instances.OpenRoot(i.Root)
		if err != nil {
			return nil, err
		}
		defer root.Close()
		if err := contentSettled(root); err != nil {
			return nil, err
		}
		props, err := files.ReadText(ctx, root, "server.properties", 1<<20)
		if err != nil {
			return nil, err
		}
		if err := t.Progress(ctx, 5, "Staging authoritative runtime and compatible mod downloads"); err != nil {
			return nil, err
		}
		staged, err := a.Fabric.Stage(ctx, p.Runtime.Selection, filepath.Join(a.Config.DataDir, "staging"), []byte(props))
		if err != nil {
			return nil, err
		}
		if etagJSON(staged.Plan) != etagJSON(p.Runtime) {
			return nil, errors.New("runtime upstream metadata changed during staging")
		}
		newRuntime, err := os.OpenRoot(staged.Directory)
		if err != nil {
			return nil, err
		}
		defer newRuntime.Close()
		_, contentStage, err := a.contentStage()
		if err != nil {
			return nil, err
		}
		defer contentStage.Close()
		if err := a.Content.Stage(ctx, contentStage, p.Content); err != nil {
			return nil, err
		}
		status, err := a.runtimeStatus(ctx, i)
		if err != nil {
			return nil, err
		}
		wasRunning := status.PID > 0 || status.Ready
		if wasRunning {
			if err := a.stopMinecraft(ctx, i); err != nil {
				return nil, err
			}
		}
		backup, err := a.safetyBackup(ctx, t, i, "Before Minecraft/Fabric runtime migration")
		if err != nil {
			return nil, err
		}
		parent, err := os.OpenRoot(filepath.Join(a.Config.DataDir, "staging"))
		if err != nil {
			return nil, err
		}
		defer parent.Close()
		oldName := "runtime-recovery-" + model.NewID()
		if err := parent.Mkdir(oldName, 0700); err != nil {
			return nil, err
		}
		old, err := parent.OpenRoot(oldName)
		if err != nil {
			return nil, err
		}
		defer old.Close()
		if err := atomicBinary(ctx, root, i.Jar, old, "launcher.jar", fabric.MaxLauncherBytes); err != nil {
			return nil, err
		}
		if err := files.WriteText(ctx, old, "server.properties", props, 1<<20); err != nil {
			return nil, err
		}
		previous := i
		updated := i
		updated.MinecraftVersion = p.Runtime.MinecraftVersion
		updated.LoaderVersion = p.Runtime.LoaderVersion
		updated.JavaPath = p.JavaPath
		recovery := runtimeRecovery{Directory: oldName, Previous: previous, State: "prepared", BackupID: backup.ID, ContentTransaction: p.Content.ID, JobID: t.Job.ID}
		if err := a.saveSetting(ctx, "runtime-pending:"+i.ID, recovery); err != nil {
			return nil, err
		}
		if err := t.CommitBarrier(ctx); err != nil {
			return nil, err
		}
		if err := atomicBinary(ctx, newRuntime, "launcher.jar", root, i.Jar, fabric.MaxLauncherBytes); err != nil {
			return nil, err
		}
		tx, err := modrinth.Apply(ctx, root, contentStage, p.Content)
		if err != nil {
			return map[string]any{"recovery": recovery, "content_transaction": tx}, err
		}
		if err := a.provision(ctx, updated, true); err != nil {
			return nil, err
		}
		if err := a.Instances.Update(ctx, updated); err != nil {
			return nil, err
		}
		recovery.State = "applied"
		if err := a.saveSetting(ctx, "runtime-pending:"+i.ID, recovery); err != nil {
			return nil, err
		}
		result := map[string]any{"instance": updated, "pre_upgrade_backup_id": backup.ID, "recovery": recovery, "world_data": "never automatically rolled back"}
		if !wasRunning {
			result["health"] = "startup verification pending; start the instance to verify or restore the previous runtime"
			if err := t.Progress(ctx, 90, jobs.AwaitingVerificationStep); err != nil {
				return result, err
			}
			return result, jobs.ErrAwaitingVerification
		}
		var logSummary map[string]any
		healthErr := a.Runtime.Start(ctx, updated)
		if healthErr == nil {
			_, healthErr = a.awaitReady(ctx, i.ID, 3*time.Minute)
		}
		if healthErr == nil {
			var logErr error
			logSummary, logErr = a.verifyStartupLogs(ctx, updated)
			if logErr != nil {
				healthErr = logErr
			}
		}
		if healthErr != nil {
			recoveryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Minute)
			defer cancel()
			rollbackErr := a.completeRuntimeStart(recoveryCtx, updated, false)
			return result, errors.Join(errors.New("new runtime failed readiness; inspect retained recovery data and world compatibility before retrying"), healthErr, rollbackErr)
		}
		if err := modrinth.Finalize(root, tx); err != nil {
			return result, err
		}
		if err := a.completeRuntimeStart(ctx, updated, true); err != nil {
			return result, err
		}
		result["health"] = "ready"
		result["startup_logs"] = logSummary
		return result, nil
	})
}

var fatalStartupLogMarkers = []string{
	"mixinapplyerror",
	"uncaught exception in thread",
	"failed to start the minecraft server",
	"could not execute entrypoint",
	"encountered an unexpected exception",
	"incompatible mods found",
	"crash report saved to",
}

func (a *App) verifyStartupLogs(ctx context.Context, i model.Instance) (map[string]any, error) {
	lines, err := a.Runtime.Logs(ctx, i, 100)
	if err != nil {
		return nil, fmt.Errorf("failed to verify startup logs after runtime update: %w", err)
	}
	messages := make([]string, 0, len(lines))
	for _, line := range lines {
		msg := line.Message
		if i.RCONSecret != "" {
			msg = strings.ReplaceAll(msg, i.RCONSecret, "[REDACTED]")
		}
		messages = append(messages, msg)
		lower := strings.ToLower(msg)
		for _, marker := range fatalStartupLogMarkers {
			if strings.Contains(lower, marker) {
				return nil, fmt.Errorf("startup log verification detected fatal error: %s", msg)
			}
		}
	}
	start := max(0, len(messages)-10)
	return map[string]any{
		"checked":    true,
		"line_count": len(messages),
		"tail":       messages[start:],
	}, nil
}
