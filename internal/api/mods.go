package api

import (
	"net/http"
	"strings"
)

func (a *App) mods(w http.ResponseWriter, r *http.Request) {
	i := instance(r)
	root, err := a.Instances.OpenRoot(i.Root)
	if err != nil {
		fail(w, 400, err)
		return
	}
	defer root.Close()
	inventory, err := a.Content.Inventory(r.Context(), root)
	if err != nil {
		fail(w, 502, err)
		return
	}
	var cached struct {
		Versions map[string]string `json:"versions"`
	}
	if err := a.setting(r.Context(), "mod-updates:"+i.ID, &cached); err != nil {
		fail(w, 500, err)
		return
	}
	lockedNames := make(map[string]struct{}, len(inventory.Lock.Files))
	for _, file := range inventory.Lock.Files {
		lockedNames[strings.ToLower(file.Filename)] = struct{}{}
	}
	out := make([]map[string]any, 0, len(inventory.Files))
	for _, file := range inventory.Files {
		projectID, versionID, reason := file.ProjectID, file.VersionID, file.Diagnostic
		_, hasLock := lockedNames[strings.ToLower(file.Filename)]
		locallyChanged := hasLock && !file.Managed
		if locallyChanged {
			projectID = ""
			versionID = ""
			reason = "Locally changed since the managed lock; restore the verified file before managing it."
		}
		out = append(out, map[string]any{
			"filename":        file.Filename,
			"sha512":          file.SHA512,
			"project_id":      projectID,
			"name":            file.Filename,
			"version":         versionID,
			"version_id":      versionID,
			"managed":         file.Managed,
			"locally_changed": locallyChanged,
			"pinned":          inventory.Lock.Policy.Pins[projectID] != "",
			"update_available": cached.Versions[projectID] != "" &&
				cached.Versions[projectID] != versionID,
			"reason": reason,
		})
	}
	respond(w, http.StatusOK, out)
}
