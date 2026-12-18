package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/gabrielpgava/newempire-server-control/internal/modrinth"
)

type runtimeRecovery struct {
	Directory          string         `json:"directory"`
	Previous           model.Instance `json:"previous"`
	State              string         `json:"state"`
	BackupID           string         `json:"backup_id"`
	ContentTransaction string         `json:"content_transaction"`
	JobID              string         `json:"job_id,omitempty"`
}

func (a *App) restoreRuntime(ctx context.Context, i model.Instance, recovery runtimeRecovery) error {
	if err := a.assertStopped(ctx, i); err != nil {
		return err
	}
	root, err := a.Instances.OpenRoot(i.Root)
	if err != nil {
		return err
	}
	defer root.Close()
	stageBase, err := os.OpenRoot(filepath.Join(a.Config.DataDir, "staging"))
	if err != nil {
		return err
	}
	defer stageBase.Close()
	if err := validRuntimeRecoveryDirectory(recovery.Directory); err != nil {
		return err
	}
	old, err := stageBase.OpenRoot(recovery.Directory)
	if err != nil {
		return err
	}
	defer old.Close()
	if recovery.Previous.MinecraftVersion != i.MinecraftVersion {
		if err := a.saveSetting(ctx, "runtime-world-review:"+i.ID, recovery.BackupID); err != nil {
			return err
		}
	}
	if err := atomicBinary(ctx, old, "launcher.jar", root, recovery.Previous.Jar, fabric.MaxLauncherBytes); err != nil {
		return err
	}
	props, err := files.ReadText(ctx, old, "server.properties", 1<<20)
	if err != nil {
		return err
	}
	if err := files.WriteText(ctx, root, "server.properties", props, 1<<20); err != nil {
		return err
	}
	if recovery.ContentTransaction != "" {
		tx, err := modrinth.LoadTransaction(root, recovery.ContentTransaction)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if tx != nil && tx.State != "rolled_back" {
			if err := modrinth.Rollback(ctx, root, tx); err != nil {
				return err
			}
		}
		if tx != nil {
			if err := modrinth.Finalize(root, tx); err != nil {
				return err
			}
		}
	}
	previous := recovery.Previous
	previous.RCONSecret = i.RCONSecret
	if err := a.provision(ctx, previous, true); err != nil {
		return err
	}
	if err := a.Instances.Update(ctx, previous); err != nil {
		return err
	}
	if recovery.JobID != "" {
		if err := a.Jobs.ResolveAwaitingVerification(ctx, recovery.JobID, jobs.VerificationResolution{
			Step: "Previous runtime restored after startup verification failed",
			Result: map[string]any{
				"health":                    "failed",
				"previous_runtime_restored": true,
				"pre_upgrade_backup_id":     recovery.BackupID,
				"world_data":                "not automatically rolled back",
			},
			Failure: errors.New("new runtime failed startup verification; previous runtime was restored"),
		}); err != nil {
			return err
		}
	}
	_, err = a.DB.ExecContext(ctx, "DELETE FROM settings WHERE key=?", "runtime-pending:"+i.ID)
	return err
}

func validRuntimeRecoveryDirectory(name string) error {
	if !strings.HasPrefix(name, "runtime-recovery-") || !model.ValidID(strings.TrimPrefix(name, "runtime-recovery-")) {
		return errors.New("invalid retained runtime recovery directory")
	}
	return nil
}

func (a *App) prepareRuntimeStart(ctx context.Context, i model.Instance) error {
	if err := a.checkRestorePending(ctx, i.ID); err != nil {
		return err
	}
	var review string
	if err := a.setting(ctx, "runtime-world-review:"+i.ID, &review); err != nil {
		return err
	}
	if review != "" {
		return fmt.Errorf("the prior Minecraft runtime may not understand the upgraded world; explicitly restore pre-upgrade backup %s before starting the restored runtime", review)
	}
	var recovery runtimeRecovery
	if err := a.setting(ctx, "runtime-pending:"+i.ID, &recovery); err != nil {
		return err
	}
	if recovery.Directory != "" && recovery.State == "prepared" {
		return errors.Join(errors.New("an interrupted runtime commit was recovered; inspect the instance and retry start"), a.restoreRuntime(ctx, i, recovery))
	}
	return nil
}

func (a *App) completeRuntimeStart(ctx context.Context, i model.Instance, healthy bool) error {
	var recovery runtimeRecovery
	if err := a.setting(ctx, "runtime-pending:"+i.ID, &recovery); err != nil {
		return err
	}
	if recovery.Directory == "" {
		return nil
	}
	if !healthy {
		if err := a.stopMinecraft(ctx, i); err != nil {
			return err
		}
		return a.restoreRuntime(ctx, i, recovery)
	}
	if recovery.JobID != "" {
		if err := a.Jobs.ResolveAwaitingVerification(ctx, recovery.JobID, jobs.VerificationResolution{
			Step: "Runtime startup verification passed",
			Result: map[string]any{
				"health":                "ready",
				"pre_upgrade_backup_id": recovery.BackupID,
			},
		}); err != nil {
			return err
		}
	}
	_, err := a.DB.ExecContext(ctx, "DELETE FROM settings WHERE key IN (?,?)", "runtime-pending:"+i.ID, "runtime-world-review:"+i.ID)
	return err
}
