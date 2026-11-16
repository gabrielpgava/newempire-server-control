package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/fabric"
	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/importer"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

func (a *App) previewDuplicateInstance(w http.ResponseWriter, r *http.Request) {
	var body duplicateInstanceRequest
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	if err := validateDuplicateRequest(body, false); err != nil {
		fail(w, 400, err)
		return
	}
	source := instance(r)
	if err := a.checkRestorePending(r.Context(), source.ID); err != nil {
		fail(w, 409, err)
		return
	}
	if err := a.assertStopped(r.Context(), source); err != nil {
		fail(w, 409, err)
		return
	}
	targetID := model.NewID()
	target := duplicateTarget(source, body, targetID, a.Config.InstanceDir)
	if err := a.Instances.ValidateForRecovery(target); err != nil {
		fail(w, 400, err)
		return
	}
	if err := a.Instances.CheckCollisions(r.Context(), target.Root, target.Port, target.RCONPort); err != nil {
		fail(w, 409, err)
		return
	}
	review, snapshot, err := a.duplicateReview(r.Context(), source, body, targetID)
	if err != nil {
		fail(w, 400, err)
		return
	}
	if err := targetDirectoryAbsent(a, target.Root); err != nil {
		fail(w, 409, err)
		return
	}
	preview := duplicateInstancePreview{
		SourceID:       source.ID,
		SourceName:     source.Name,
		TargetID:       targetID,
		ServiceAccount: "nec-mc-" + targetID[:24],
		PreviewHash:    etagJSON(review),
		FileCount:      snapshot.FileCount,
		TotalBytes:     snapshot.TotalBytes,
		TopLevelPaths:  snapshot.TopLevelPaths,
		GeneratedPaths: []string{},
		IncludedWorlds: []string{},
		ExcludedWorlds: []string{},
	}
	if !slices.Contains(snapshot.TopLevelPaths, "eula.txt") {
		preview.GeneratedPaths = append(preview.GeneratedPaths, "eula.txt")
	}
	if body.IncludeWorlds {
		preview.IncludedWorlds = review.WorldPaths
	} else {
		preview.ExcludedWorlds = review.WorldPaths
	}
	respond(w, 200, preview)
}

func (a *App) duplicateInstance(w http.ResponseWriter, r *http.Request) {
	var body duplicateInstanceRequest
	if err := decode(r, &body); err != nil {
		fail(w, 400, err)
		return
	}
	if err := validateDuplicateRequest(body, true); err != nil {
		fail(w, 400, err)
		return
	}
	body.Owner = session(r).User.ID
	a.enqueue(w, r, instance(r).ID, "instance_duplicate", body)
}

func (a *App) duplicateReview(ctx context.Context, source model.Instance, body duplicateInstanceRequest, targetID string) (duplicatePlan, duplicateSourceSnapshot, error) {
	var empty duplicatePlan
	root, err := a.Instances.OpenRoot(source.Root)
	if err != nil {
		return empty, duplicateSourceSnapshot{}, err
	}
	defer root.Close()
	if err := contentSettled(root); err != nil {
		return empty, duplicateSourceSnapshot{}, err
	}
	worlds, err := a.duplicateWorldPaths(ctx, source, root)
	if err != nil {
		return empty, duplicateSourceSnapshot{}, err
	}
	snapshot, err := snapshotDuplicateSource(ctx, root, worlds, body.IncludeWorlds)
	if err != nil {
		return empty, duplicateSourceSnapshot{}, err
	}
	review := duplicatePlan{
		Source:             source,
		TargetID:           targetID,
		Name:               body.Name,
		MemoryMB:           body.MemoryMB,
		Port:               body.Port,
		RCONPort:           body.RCONPort,
		IncludeWorlds:      body.IncludeWorlds,
		EULA:               body.EULA,
		SourceSnapshotHash: etagJSON(snapshot.Entries),
		WorldPaths:         worlds,
	}
	return review, snapshot, nil
}

func (a *App) duplicateWorldPaths(ctx context.Context, source model.Instance, root *os.Root) ([]string, error) {
	_, properties, err := readProperties(ctx, root)
	if err != nil {
		return nil, err
	}
	active := activeWorld(properties)
	if err := fabric.ValidateProperty("level-name", active); err != nil {
		return nil, fmt.Errorf("active world path is unsafe: %w", err)
	}
	known := []string{}
	if err := a.setting(ctx, "worlds:"+source.ID, &known); err != nil {
		return nil, err
	}
	entries, err := files.List(ctx, root, ".")
	if err != nil {
		return nil, err
	}
	worlds := []string{}
	for _, entry := range entries {
		if !entry.Directory {
			continue
		}
		_, levelErr := root.Lstat(path.Join(entry.Path, "level.dat"))
		if levelErr != nil && !errors.Is(levelErr, fs.ErrNotExist) {
			return nil, levelErr
		}
		if levelErr == nil || entry.Name == active || slices.Contains(known, entry.Name) {
			worlds = append(worlds, entry.Name)
		}
	}
	slices.Sort(worlds)
	return worlds, nil
}

func targetDirectoryAbsent(a *App, target string) error {
	parent, name, err := a.Instances.OpenParent(target)
	if err != nil {
		return err
	}
	defer parent.Close()
	if _, err := parent.Lstat(name); err == nil {
		return errors.New("duplicate target directory already exists")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func snapshotDuplicateSource(ctx context.Context, root *os.Root, worlds []string, includeWorlds bool) (duplicateSourceSnapshot, error) {
	snapshot := duplicateSourceSnapshot{Entries: []duplicateSnapshotEntry{}, TopLevelPaths: []string{}}
	topLevelPaths := map[string]bool{}
	err := files.Walk(ctx, root, ".", func(name string, info fs.FileInfo) error {
		if name == "." || !includeWorlds && excludedTreePath(name, worlds) {
			return nil
		}
		if len(snapshot.Entries) >= 100000 {
			return files.ErrTooLarge
		}
		entry := duplicateSnapshotEntry{Path: name, Directory: info.IsDir(), ModifiedAt: info.ModTime().UnixNano()}
		if !info.IsDir() {
			if info.Size() < 0 || info.Size() > 32<<30 {
				return files.ErrTooLarge
			}
			entry.Size = info.Size()
			snapshot.FileCount++
			snapshot.TotalBytes += info.Size()
			if snapshot.TotalBytes > 128<<30 {
				return files.ErrTooLarge
			}
		}
		snapshot.Entries = append(snapshot.Entries, entry)
		topLevelPaths[strings.SplitN(name, "/", 2)[0]] = true
		return nil
	})
	if err != nil {
		return duplicateSourceSnapshot{}, err
	}
	for name := range topLevelPaths {
		snapshot.TopLevelPaths = append(snapshot.TopLevelPaths, name)
	}
	slices.Sort(snapshot.TopLevelPaths)
	return snapshot, nil
}

func duplicateWorldExclusions(plan duplicatePlan) []string {
	if plan.IncludeWorlds {
		return nil
	}
	return plan.WorldPaths
}

func duplicatePlanMatches(plan duplicatePlan, body duplicateInstanceRequest) bool {
	return etagJSON(plan) == body.PreviewHash
}

func duplicateFiles(manifest backups.Manifest, plan duplicatePlan) []importer.Entry {
	selected := make([]importer.Entry, 0, len(manifest.Entries))
	for _, entry := range manifest.Entries {
		if !plan.IncludeWorlds && excludedTreePath(entry.Path, plan.WorldPaths) {
			continue
		}
		selected = append(selected, entry)
	}
	return selected
}
