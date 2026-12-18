package api

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/importer"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

type restoreEffect struct {
	Path      string `json:"path"`
	Action    string `json:"action"`
	Directory bool   `json:"directory"`
	Size      int64  `json:"size"`
}

type restorePlanEffect struct {
	Path      string `json:"path"`
	Action    string `json:"action"`
	Directory bool   `json:"directory"`
}

func restoreEffects(snapshot, current backups.Manifest) []restoreEffect {
	currentByPath := make(map[string]importer.Entry, len(current.Entries))
	snapshotPaths := make(map[string]bool, len(snapshot.Entries))
	for _, entry := range current.Entries {
		currentByPath[entry.Path] = entry
	}
	effects := make([]restoreEffect, 0, len(snapshot.Entries))
	for _, entry := range snapshot.Entries {
		snapshotPaths[entry.Path] = true
		previous, exists := currentByPath[entry.Path]
		if entry.Directory && exists && previous.Directory {
			continue
		}
		action := "add"
		if exists {
			action = "replace"
		}
		effects = append(effects, restoreEffect{Path: entry.Path, Action: action, Directory: entry.Directory, Size: entry.Size})
	}
	for _, entry := range current.Entries {
		if snapshot.Selection.Covers(entry.Path) && !snapshotPaths[entry.Path] {
			effects = append(effects, restoreEffect{Path: entry.Path, Action: "remove", Directory: entry.Directory, Size: entry.Size})
		}
	}
	sort.Slice(effects, func(i, j int) bool {
		if effects[i].Path == effects[j].Path {
			return effects[i].Action < effects[j].Action
		}
		return effects[i].Path < effects[j].Path
	})
	return effects
}

func restorePlanHash(backup backups.Backup, snapshot, current backups.Manifest) string {
	effects := restoreEffects(snapshot, current)
	paths := make([]restorePlanEffect, len(effects))
	for index, effect := range effects {
		paths[index] = restorePlanEffect{Path: effect.Path, Action: effect.Action, Directory: effect.Directory}
	}
	return etagJSON(struct {
		BackupID       string
		ArchiveSHA256  string
		ManifestSHA256 string
		Effects        []restorePlanEffect
	}{
		BackupID:       backup.ID,
		ArchiveSHA256:  backup.ArchiveSHA256,
		ManifestSHA256: backup.ManifestSHA256,
		Effects:        paths,
	})
}

func restorePreviewResponse(backup backups.Backup, snapshot, current backups.Manifest) map[string]any {
	warnings := []string{"Restore stops Minecraft and creates a verified safety backup before changing instance data."}
	if snapshot.Selection.Selective() {
		warnings = append(warnings, "Only paths in this backup's selection are replaced; excluded and unselected current paths are preserved.")
	} else {
		warnings = append(warnings, "Paths present only in the current instance are removed by this full restore.")
	}
	if snapshot.Selection.Covers("server.properties") {
		warnings = append(warnings, "The current Minecraft ports and RCON credential are preserved in server.properties.")
	}
	return map[string]any{
		"files":        snapshot.Entries,
		"file_count":   len(snapshot.Entries),
		"total_bytes":  snapshot.Bytes,
		"selection":    snapshot.Selection,
		"effects":      restoreEffects(snapshot, current),
		"preview_hash": restorePlanHash(backup, snapshot, current),
		"warnings":     warnings,
	}
}

// PreviewBackupRestore computes the current affected paths from an existing instance backup root.
func (a *App) PreviewBackupRestore(ctx context.Context, storage *os.Root, instance model.Instance, backupID string) (map[string]any, error) {
	archive, backup, err := backups.Open(storage, backupID)
	if err != nil {
		return nil, err
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	snapshot, err := backups.Verify(ctx, storage, backupID, nil)
	if err != nil {
		return nil, err
	}
	if _, err := a.backupInstance(ctx, storage, backupID, instance); err != nil {
		return nil, err
	}
	currentRoot, err := a.Instances.OpenRoot(instance.Root)
	if err != nil {
		return nil, err
	}
	defer currentRoot.Close()
	current, err := treeStatManifest(ctx, currentRoot, "")
	if err != nil {
		return nil, err
	}
	return restorePreviewResponse(backup, snapshot, current), nil
}

func mergeSelectiveRestore(ctx context.Context, parent, currentRoot *os.Root, stage backups.Stage, current backups.Manifest) (_ backups.Stage, resultErr error) {
	if !stage.Manifest.Selection.Selective() {
		return stage, nil
	}
	outer := path.Dir(stage.Name)
	stageRoot, err := parent.OpenRoot(outer)
	if err != nil {
		return backups.Stage{}, err
	}
	complete := false
	defer func() {
		closeErr := stageRoot.Close()
		if !complete {
			resultErr = errors.Join(resultErr, closeErr, parent.RemoveAll(outer))
		} else {
			resultErr = errors.Join(resultErr, closeErr)
		}
	}()

	if err := stageRoot.Rename("data", "snapshot"); err != nil {
		return backups.Stage{}, err
	}
	if err := stageRoot.Mkdir("data", 0700); err != nil {
		return backups.Stage{}, err
	}
	snapshotRoot, err := stageRoot.OpenRoot("snapshot")
	if err != nil {
		return backups.Stage{}, err
	}
	defer snapshotRoot.Close()
	dataRoot, err := stageRoot.OpenRoot("data")
	if err != nil {
		return backups.Stage{}, err
	}
	defer dataRoot.Close()
	if err := copyTree(ctx, currentRoot, dataRoot, false); err != nil {
		return backups.Stage{}, err
	}

	entries := append([]importer.Entry(nil), current.Entries...)
	sort.Slice(entries, func(i, j int) bool {
		if len(entries[i].Path) == len(entries[j].Path) {
			return entries[i].Path > entries[j].Path
		}
		return len(entries[i].Path) > len(entries[j].Path)
	})
	for _, entry := range entries {
		if !stage.Manifest.Selection.Covers(entry.Path) || entry.Directory && exclusionHasDescendant(entry.Path, stage.Manifest.Selection.Exclude) {
			continue
		}
		if err := dataRoot.RemoveAll(entry.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return backups.Stage{}, err
		}
	}
	for _, entry := range stage.Manifest.Entries {
		if !entry.Directory {
			continue
		}
		info, err := dataRoot.Lstat(entry.Path)
		if err == nil && !info.IsDir() {
			if err := dataRoot.RemoveAll(entry.Path); err != nil {
				return backups.Stage{}, err
			}
		} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return backups.Stage{}, err
		}
	}
	if err := copyTreeWithOptions(ctx, snapshotRoot, dataRoot, treeCopyOptions{allowReplace: true}); err != nil {
		return backups.Stage{}, err
	}
	if err := stageRoot.RemoveAll("snapshot"); err != nil {
		return backups.Stage{}, err
	}

	merged, err := treeManifest(ctx, dataRoot, stage.BackupID)
	if err != nil {
		return backups.Stage{}, err
	}
	raw, err := json.Marshal(merged)
	if err != nil {
		return backups.Stage{}, err
	}
	if err := files.WriteText(ctx, stageRoot, "manifest.json", string(raw), 32<<20); err != nil {
		return backups.Stage{}, err
	}
	if err := syncRestoreRoot(dataRoot); err != nil {
		return backups.Stage{}, err
	}
	if err := syncRestoreRoot(stageRoot); err != nil {
		return backups.Stage{}, err
	}
	stage.Manifest = merged
	complete = true
	return stage, nil
}

func exclusionHasDescendant(name string, excluded []string) bool {
	for _, path := range excluded {
		if strings.HasPrefix(path, name+"/") {
			return true
		}
	}
	return false
}

func syncRestoreRoot(root *os.Root) error {
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

func preserveRestoreRuntimeProperties(ctx context.Context, parent *os.Root, stage backups.Stage, instance model.Instance) (_ backups.Stage, resultErr error) {
	outer := path.Dir(stage.Name)
	stageRoot, err := parent.OpenRoot(outer)
	if err != nil {
		return backups.Stage{}, err
	}
	complete := false
	defer func() {
		closeErr := stageRoot.Close()
		if !complete {
			resultErr = errors.Join(resultErr, closeErr, parent.RemoveAll(outer))
		} else {
			resultErr = errors.Join(resultErr, closeErr)
		}
	}()
	dataRoot, err := parent.OpenRoot(stage.Name)
	if err != nil {
		return backups.Stage{}, err
	}
	defer dataRoot.Close()
	properties, err := files.ReadText(ctx, dataRoot, "server.properties", fabric.MaxPropertiesBytes)
	if err != nil {
		return backups.Stage{}, errors.New("restore cannot preserve runtime credentials because server.properties is unavailable")
	}
	managed, err := fabric.ManagedProperties(instance, []byte(properties))
	if err != nil {
		return backups.Stage{}, err
	}
	if err := files.WriteText(ctx, dataRoot, "server.properties", string(managed), fabric.MaxPropertiesBytes); err != nil {
		return backups.Stage{}, err
	}
	merged, err := treeManifest(ctx, dataRoot, stage.BackupID)
	if err != nil {
		return backups.Stage{}, err
	}
	raw, err := json.Marshal(merged)
	if err != nil {
		return backups.Stage{}, err
	}
	if err := files.WriteText(ctx, stageRoot, "manifest.json", string(raw), 32<<20); err != nil {
		return backups.Stage{}, err
	}
	if err := syncRestoreRoot(dataRoot); err != nil {
		return backups.Stage{}, err
	}
	if err := syncRestoreRoot(stageRoot); err != nil {
		return backups.Stage{}, err
	}
	stage.Manifest = merged
	complete = true
	return stage, nil
}
