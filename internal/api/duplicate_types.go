package api

import (
	"errors"
	"path/filepath"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/model"
)

type duplicateInstanceRequest struct {
	Name          string `json:"name"`
	MemoryMB      int    `json:"memory_mb"`
	Port          int    `json:"port"`
	RCONPort      int    `json:"rcon_port"`
	IncludeWorlds bool   `json:"include_worlds"`
	EULA          bool   `json:"eula"`
	TargetID      string `json:"target_id,omitempty"`
	PreviewHash   string `json:"preview_hash,omitempty"`
	Confirm       bool   `json:"confirm,omitempty"`
	Owner         string `json:"owner,omitempty"`
}

type duplicatePlan struct {
	Source             model.Instance `json:"source"`
	TargetID           string         `json:"target_id"`
	Name               string         `json:"name"`
	MemoryMB           int            `json:"memory_mb"`
	Port               int            `json:"port"`
	RCONPort           int            `json:"rcon_port"`
	IncludeWorlds      bool           `json:"include_worlds"`
	EULA               bool           `json:"eula"`
	SourceSnapshotHash string         `json:"source_snapshot_hash"`
	WorldPaths         []string       `json:"world_paths"`
}

type duplicateSnapshotEntry struct {
	Path       string `json:"path"`
	Size       int64  `json:"size"`
	Directory  bool   `json:"directory"`
	ModifiedAt int64  `json:"modified_at"`
}

type duplicateSourceSnapshot struct {
	Entries       []duplicateSnapshotEntry
	TopLevelPaths []string
	FileCount     int
	TotalBytes    int64
}

type duplicateInstancePreview struct {
	SourceID       string   `json:"source_id"`
	SourceName     string   `json:"source_name"`
	TargetID       string   `json:"target_id"`
	ServiceAccount string   `json:"service_account"`
	PreviewHash    string   `json:"preview_hash"`
	FileCount      int      `json:"file_count"`
	TotalBytes     int64    `json:"total_bytes"`
	TopLevelPaths  []string `json:"top_level_paths"`
	GeneratedPaths []string `json:"generated_paths"`
	IncludedWorlds []string `json:"included_worlds"`
	ExcludedWorlds []string `json:"excluded_worlds"`
}

func validateDuplicateRequest(body duplicateInstanceRequest, apply bool) error {
	if !validCreationName(body.Name) || body.MemoryMB < 512 || body.MemoryMB > 1048576 ||
		body.Port < 1024 || body.Port > 65535 || body.RCONPort < 1024 || body.RCONPort > 65535 || body.Port == body.RCONPort {
		return errors.New("invalid duplicate name, memory, or port configuration")
	}
	if !body.EULA {
		return errors.New("Minecraft EULA acceptance must be explicit for the duplicate")
	}
	if !apply && (body.TargetID != "" || body.PreviewHash != "" || body.Confirm) {
		return errors.New("duplicate preview does not accept target identifiers or confirmation")
	}
	if apply && (!model.ValidID(body.TargetID) || body.PreviewHash == "" || !body.Confirm) {
		return errors.New("review the duplicate preview and confirm the exact target before continuing")
	}
	return nil
}

func duplicateTarget(source model.Instance, body duplicateInstanceRequest, targetID, instanceDir string) model.Instance {
	return model.Instance{
		ID:               targetID,
		Name:             body.Name,
		Root:             filepath.Join(instanceDir, targetID),
		JavaPath:         source.JavaPath,
		Jar:              source.Jar,
		MinecraftVersion: source.MinecraftVersion,
		LoaderVersion:    source.LoaderVersion,
		MemoryMB:         body.MemoryMB,
		Port:             body.Port,
		RCONPort:         body.RCONPort,
		EULA:             body.EULA,
		CreatedAt:        time.Now().UTC(),
	}
}
