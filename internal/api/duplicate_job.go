package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

	"github.com/gabrielpgava/newempire-server-control/internal/auth"
	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/importer"
	"github.com/gabrielpgava/newempire-server-control/internal/jobs"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func (a *App) registerDuplicateJobs() {
	a.Jobs.Register("instance_duplicate", 0, a.runDuplicateJob)
}

func (a *App) runDuplicateJob(ctx context.Context, task *jobs.Task, raw json.RawMessage) (result any, resultErr error) {
	var body duplicateInstanceRequest
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, err
	}
	if err := validateDuplicateRequest(body, true); err != nil {
		return nil, err
	}
	source, err := a.Instances.Get(ctx, task.Job.InstanceID)
	if err != nil {
		return nil, err
	}
	if err := a.checkRestorePending(ctx, source.ID); err != nil {
		return nil, err
	}
	if err := a.assertStopped(ctx, source); err != nil {
		return nil, err
	}
	if err := task.Progress(ctx, 5, "Rechecking source state and duplicate preview"); err != nil {
		return nil, err
	}
	review, _, err := a.duplicateReview(ctx, source, body, body.TargetID)
	if err != nil {
		return nil, err
	}
	if !duplicatePlanMatches(review, body) {
		return nil, errors.New("duplicate preview is stale; inspect the source and review the content again")
	}
	if runtime.GOOS != "linux" && a.Provision == nil {
		return nil, errors.New("managed instance duplication requires the supported Linux/systemd host")
	}
	if err := task.Progress(ctx, 15, "Hashing source files for staging"); err != nil {
		return nil, err
	}

	target, err := a.duplicateTargetAvailable(ctx, source, body)
	if err != nil {
		return nil, err
	}
	target.RCONSecret = auth.Token()
	if _, err := fabric.InspectJava(ctx, target.JavaPath, a.Config.JavaPaths); err != nil {
		return nil, fmt.Errorf("source Java runtime is no longer available: %w", err)
	}
	if err := task.Progress(ctx, 5, "Copying the reviewed source into private staging"); err != nil {
		return nil, err
	}
	sourceRoot, err := a.Instances.OpenRoot(source.Root)
	if err != nil {
		return nil, err
	}
	defer sourceRoot.Close()
	sourceManifest, err := treeManifest(ctx, sourceRoot, "")
	if err != nil {
		return nil, err
	}
	currentSnapshot, err := snapshotDuplicateSource(ctx, sourceRoot, review.WorldPaths, body.IncludeWorlds)
	if err != nil {
		return nil, err
	}
	if etagJSON(currentSnapshot.Entries) != review.SourceSnapshotHash {
		return nil, errors.New("source metadata changed during duplication; inspect the source and review again")
	}
	if err := task.Progress(ctx, 30, "Copying reviewed content into private staging"); err != nil {
		return nil, err
	}
	stagingParent, err := os.OpenRoot(filepath.Join(a.Config.DataDir, "staging"))
	if err != nil {
		return nil, err
	}
	defer stagingParent.Close()
	stageName := "duplicate-" + target.ID
	if err := stagingParent.Mkdir(stageName, 0700); err != nil {
		return nil, err
	}
	stageRoot, err := stagingParent.OpenRoot(stageName)
	if err != nil {
		_ = stagingParent.RemoveAll(stageName)
		return nil, err
	}
	stageRootOpen := true
	stageRemoveOnExit := true
	defer func() {
		if stageRootOpen {
			if closeErr := stageRoot.Close(); closeErr != nil {
				resultErr = errors.Join(resultErr, closeErr)
			}
		}
		if stageRemoveOnExit {
			if removeErr := stagingParent.RemoveAll(stageName); removeErr != nil {
				if resultErr != nil {
					resultErr = errors.Join(resultErr, removeErr)
				} else {
					slog.Error("remove completed duplicate staging", "instance", target.ID, "error", removeErr)
					if resultMap, ok := result.(map[string]any); ok {
						resultMap["staging_cleanup_warning"] = removeErr.Error()
					}
				}
			}
		}
	}()

	excludedWorlds := duplicateWorldExclusions(review)
	if err := copyTreeWithOptions(ctx, sourceRoot, stageRoot, treeCopyOptions{excludedRoots: excludedWorlds}); err != nil {
		return nil, fmt.Errorf("copy reviewed source into staging: %w", err)
	}
	properties, err := files.ReadText(ctx, stageRoot, "server.properties", 1<<20)
	if err != nil {
		return nil, err
	}
	managed, err := fabric.ManagedProperties(target, []byte(properties))
	if err != nil {
		return nil, err
	}
	if err := files.WriteText(ctx, stageRoot, "server.properties", string(managed), 1<<20); err != nil {
		return nil, err
	}
	if err := files.WriteText(ctx, stageRoot, "eula.txt", "# Accepted explicitly by the administrator through New Empire Server Control\neula=true\n", 1024); err != nil {
		return nil, err
	}
	stagedManifest, err := treeManifest(ctx, stageRoot, "")
	if err != nil {
		return nil, err
	}
	if err := verifyDuplicateStage(sourceManifest, stagedManifest, review); err != nil {
		return nil, err
	}
	if err := task.Progress(ctx, 55, "Verifying staged files and port availability"); err != nil {
		return nil, err
	}
	if err := a.Instances.CheckCollisions(ctx, target.Root, target.Port, target.RCONPort); err != nil {
		return nil, err
	}
	if err := targetDirectoryAbsent(a, target.Root); err != nil {
		return nil, err
	}
	if err := a.Instances.ValidateForRecovery(target); err != nil {
		return nil, err
	}
	if err := task.CommitBarrier(ctx); err != nil {
		return nil, err
	}
	stageRemoveOnExit = false
	if err := task.Progress(ctx, 70, "Provisioning the separate stopped service"); err != nil {
		return nil, err
	}
	if err := a.provision(ctx, target, false); err != nil {
		return nil, fmt.Errorf("duplicate target %s may need offline recovery after provisioning failed: %w", target.ID, err)
	}
	targetRoot, err := a.Instances.OpenRoot(target.Root)
	if err != nil {
		return nil, fmt.Errorf("open provisioned duplicate %s: %w", target.ID, err)
	}
	defer targetRoot.Close()
	if err := ensureSpace(targetRoot, stagedManifest.Bytes); err != nil {
		return nil, err
	}
	if err := copyTree(ctx, stageRoot, targetRoot, false); err != nil {
		return nil, fmt.Errorf("populate provisioned duplicate %s; staged files remain at %s: %w", target.ID, stageName, err)
	}
	registered, err := treeManifest(ctx, targetRoot, "")
	if err != nil {
		return nil, err
	}
	if manifestHash(registered) != manifestHash(stagedManifest) {
		return nil, fmt.Errorf("duplicate target %s did not match its verified staging manifest", target.ID)
	}
	if err := task.Progress(ctx, 90, "Registering the verified duplicate"); err != nil {
		return nil, err
	}
	if err := a.Instances.Save(ctx, target); err != nil {
		return nil, fmt.Errorf("register provisioned duplicate %s: %w", target.ID, err)
	}
	if err := a.audit(ctx, body.Owner, "instance.duplicate", target.ID, "Created a stopped duplicate of "+source.ID); err != nil {
		return nil, err
	}
	stageRemoveOnExit = true
	result = map[string]any{"instance": target, "source_instance_id": source.ID, "state": "offline"}
	return result, nil
}

func (a *App) duplicateTargetAvailable(ctx context.Context, source model.Instance, body duplicateInstanceRequest) (model.Instance, error) {
	target, err := a.Instances.Get(ctx, body.TargetID)
	if err == nil {
		return model.Instance{}, errors.New("duplicate target identity is already registered")
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return model.Instance{}, err
	}
	target = duplicateTarget(source, body, body.TargetID, a.Config.InstanceDir)
	if err := a.Instances.ValidateForRecovery(target); err != nil {
		return model.Instance{}, err
	}
	if err := a.Instances.CheckCollisions(ctx, target.Root, target.Port, target.RCONPort); err != nil {
		return model.Instance{}, err
	}
	if err := targetDirectoryAbsent(a, target.Root); err != nil {
		return model.Instance{}, err
	}
	return target, nil
}

func verifyDuplicateStage(source, staged backups.Manifest, plan duplicatePlan) error {
	expected := make(map[string]importer.Entry)
	for _, entry := range duplicateFiles(source, plan) {
		expected[entry.Path] = entry
	}
	expected["eula.txt"] = importer.Entry{Path: "eula.txt"}
	for _, entry := range staged.Entries {
		original, ok := expected[entry.Path]
		if !ok {
			return fmt.Errorf("staged duplicate contains unreviewed path %q", entry.Path)
		}
		if entry.Directory != original.Directory {
			return fmt.Errorf("staged duplicate path type changed for %q", entry.Path)
		}
		if entry.Path != "server.properties" && entry.Path != "eula.txt" &&
			(entry.Size != original.Size || entry.SHA256 != original.SHA256) {
			return fmt.Errorf("staged duplicate content changed for %q", entry.Path)
		}
		delete(expected, entry.Path)
	}
	if len(expected) != 0 {
		return errors.New("staged duplicate is missing reviewed content")
	}
	return nil
}
