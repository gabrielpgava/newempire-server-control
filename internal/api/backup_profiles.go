package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gabrielpgava/newempire-server-control/internal/backups"
	"github.com/gabrielpgava/newempire-server-control/internal/files"
	"github.com/gabrielpgava/newempire-server-control/internal/model"
	"github.com/go-chi/chi/v5"
)

type backupProfile struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Selection backups.Selection `json:"selection"`
}

func backupProfilesKey(instanceID string) string {
	return "backup-profiles:" + instanceID
}

func (a *App) loadBackupProfiles(ctx context.Context, instanceID string) ([]backupProfile, error) {
	profiles := []backupProfile{}
	if err := a.setting(ctx, backupProfilesKey(instanceID), &profiles); err != nil {
		return nil, err
	}
	if profiles == nil {
		profiles = []backupProfile{}
	}
	return profiles, nil
}

func (a *App) listBackupProfiles(w http.ResponseWriter, r *http.Request) {
	profiles, err := a.loadBackupProfiles(r.Context(), instance(r).ID)
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not load backup profiles"))
		return
	}
	respond(w, http.StatusOK, profiles)
}

func (a *App) validateBackupProfile(instance model.Instance, profile backupProfile) (backupProfile, error) {
	profile.Name = strings.TrimSpace(profile.Name)
	if profile.Name == "" || len(profile.Name) > 100 {
		return profile, errors.New("backup profile name must contain 1 to 100 bytes")
	}
	selection, err := profile.Selection.Normalize()
	if err != nil {
		return profile, err
	}
	if !selection.Selective() {
		return profile, errors.New("backup profiles must include or exclude at least one path")
	}
	if len(selection.Include) > 0 {
		root, err := a.Instances.OpenRoot(instance.Root)
		if err != nil {
			return profile, err
		}
		defer root.Close()
		for _, name := range selection.Include {
			if _, err := files.Check(root, name); err != nil {
				return profile, errors.New("every included backup profile path must exist and be safe")
			}
		}
	}
	profile.Selection = selection
	return profile, nil
}

func (a *App) saveBackupProfile(w http.ResponseWriter, r *http.Request) {
	var profile backupProfile
	if err := decode(r, &profile); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	profile, err := a.validateBackupProfile(instance(r), profile)
	if err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	isNew := profile.ID == ""
	if isNew {
		profile.ID = model.NewID()
	} else if !model.ValidID(profile.ID) {
		fail(w, http.StatusBadRequest, errors.New("invalid backup profile identifier"))
		return
	}

	tx, err := a.DB.BeginTx(r.Context(), nil)
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not save backup profile"))
		return
	}
	defer tx.Rollback()
	key := backupProfilesKey(instance(r).ID)
	var raw string
	err = tx.QueryRowContext(r.Context(), "SELECT value FROM settings WHERE key=?", key).Scan(&raw)
	profiles := []backupProfile{}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		fail(w, http.StatusInternalServerError, errors.New("could not load existing backup profiles"))
		return
	}
	if err == nil {
		if err := json.Unmarshal([]byte(raw), &profiles); err != nil {
			fail(w, http.StatusInternalServerError, errors.New("stored backup profiles are invalid"))
			return
		}
	}

	index := slices.IndexFunc(profiles, func(existing backupProfile) bool { return existing.ID == profile.ID })
	for i, existing := range profiles {
		if i != index && strings.EqualFold(existing.Name, profile.Name) {
			fail(w, http.StatusConflict, errors.New("a backup profile already uses this name"))
			return
		}
	}
	if index >= 0 {
		profiles[index] = profile
	} else {
		if !isNew {
			fail(w, http.StatusNotFound, errors.New("backup profile not found"))
			return
		}
		if len(profiles) >= 50 {
			fail(w, http.StatusBadRequest, errors.New("at most 50 backup profiles may be saved for an instance"))
			return
		}
		profiles = append(profiles, profile)
	}
	rawBytes, err := json.Marshal(profiles)
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not encode backup profile"))
		return
	}
	if _, err := tx.ExecContext(r.Context(), "INSERT INTO settings(key,value) VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, string(rawBytes)); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not persist backup profile"))
		return
	}
	if _, err := tx.ExecContext(r.Context(), "INSERT INTO audit(time,user_id,action,instance_id,detail) VALUES(?,?,?,?,?)", time.Now().Unix(), session(r).User.ID, "backup.profile_saved", instance(r).ID, profile.Name); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not record backup profile change"))
		return
	}
	if err := tx.Commit(); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not commit backup profile"))
		return
	}
	a.Jobs.Revision.Add(1)
	respond(w, http.StatusOK, profile)
}

func (a *App) deleteBackupProfile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "profileID")
	if !model.ValidID(id) {
		fail(w, http.StatusBadRequest, errors.New("invalid backup profile identifier"))
		return
	}
	tx, err := a.DB.BeginTx(r.Context(), nil)
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not delete backup profile"))
		return
	}
	defer tx.Rollback()
	key := backupProfilesKey(instance(r).ID)
	var raw string
	err = tx.QueryRowContext(r.Context(), "SELECT value FROM settings WHERE key=?", key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, http.StatusNotFound, errors.New("backup profile not found"))
		return
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not load existing backup profiles"))
		return
	}
	var profiles []backupProfile
	if err := json.Unmarshal([]byte(raw), &profiles); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("stored backup profiles are invalid"))
		return
	}
	index := slices.IndexFunc(profiles, func(profile backupProfile) bool { return profile.ID == id })
	if index < 0 {
		fail(w, http.StatusNotFound, errors.New("backup profile not found"))
		return
	}
	name := profiles[index].Name
	profiles = slices.Delete(profiles, index, index+1)
	encoded, err := json.Marshal(profiles)
	if err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not encode backup profiles"))
		return
	}
	if _, err := tx.ExecContext(r.Context(), "UPDATE settings SET value=? WHERE key=?", string(encoded), key); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not persist backup profile removal"))
		return
	}
	if _, err := tx.ExecContext(r.Context(), "INSERT INTO audit(time,user_id,action,instance_id,detail) VALUES(?,?,?,?,?)", time.Now().Unix(), session(r).User.ID, "backup.profile_deleted", instance(r).ID, name); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not record backup profile removal"))
		return
	}
	if err := tx.Commit(); err != nil {
		fail(w, http.StatusInternalServerError, errors.New("could not commit backup profile removal"))
		return
	}
	a.Jobs.Revision.Add(1)
	respond(w, http.StatusOK, map[string]bool{"ok": true})
}
