package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (a *App) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(a.headers)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/internal/health", a.localHealth)
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/setup", a.setupStatus)
		r.Post("/setup", a.setup)
		r.Post("/auth/login", a.login)
		r.Group(func(r chi.Router) {
			r.Use(a.authenticate)
			r.Get("/auth/session", func(w http.ResponseWriter, r *http.Request) { respond(w, 200, session(r)) })
			r.Post("/auth/logout", a.logout)
			r.Get("/health", a.health)
			r.Get("/events", a.events)
			r.Get("/notifications", a.listNotifications)
			r.Get("/instances", a.listInstances)
			r.With(a.require("admin")).Get("/instances/archived", a.listArchivedInstances)
			r.With(a.require("admin")).Post("/archives/{instanceID}/restore", a.restoreArchivedInstance)
			r.With(a.require("admin")).Post("/instances", a.createInstance)
			r.With(a.require("admin")).Get("/adoptions", func(w http.ResponseWriter, r *http.Request) {
				respond(w, 200, map[string]any{"roots": a.Config.AdoptRoots})
			})
			r.With(a.require("admin")).Post("/adoptions/preview", a.previewAdoption)
			r.With(a.require("admin")).Post("/imports/preview", a.previewUpload)
			r.With(a.require("admin")).Get("/java", a.javaInstallations)
			r.With(a.require("admin")).Get("/fabric/versions", a.fabricVersions)
			r.Get("/jobs", a.listJobs)
			r.Get("/jobs/{jobID}", a.getJob)
			r.Post("/jobs/{jobID}/cancel", a.cancelJob)
			r.Get("/schedules", a.listSchedules)
			r.With(a.require("admin")).Post("/schedules", a.saveSchedule)
			r.With(a.require("admin")).Delete("/schedules/{scheduleID}", a.deleteSchedule)
			r.With(a.require("admin")).Get("/audit", a.auditList)
			r.With(a.require("owner")).Get("/users", a.users)
			r.With(a.require("owner")).Post("/users", a.createUser)
			r.With(a.require("owner")).Delete("/users/{userID}", a.revokeUser)
			r.Post("/auth/totp", a.enableTOTP)
			r.Delete("/auth/totp", a.disableTOTP)
			r.Post("/auth/password", a.changePassword)
			r.Get("/settings", a.settings)
			r.With(a.require("admin")).Put("/settings", a.saveSettings)
			r.With(a.require("admin")).Get("/mods/search", a.searchMods)
			r.With(a.require("admin")).Get("/updates", a.updatesStatus)
			r.With(a.require("owner")).Put("/updates/policy", a.updatePolicy)
			r.With(a.require("owner")).Post("/updates/{action}", a.updateAction)
			if a.UploadHandler != nil {
				r.With(a.require("admin")).Mount("/uploads", a.UploadHandler)
			}
			r.Route("/instances/{instanceID}", func(r chi.Router) {
				r.Use(a.loadInstance)
				r.Get("/", a.getInstance)
				r.Get("/status", a.status)
				r.Get("/logs", a.logs)
				r.Get("/metrics", a.metrics)
				r.With(a.require("admin")).Post("/archive", a.archiveInstance)
				r.With(a.require("admin")).Post("/duplicate/preview", a.previewDuplicateInstance)
				r.With(a.require("admin")).Post("/duplicate", a.duplicateInstance)
				r.With(a.require("operator")).Post("/actions/{action}", a.lifecycle)
				r.With(a.require("operator")).Post("/console", a.console)
				r.With(a.require("admin")).Get("/files", a.listFiles)
				r.With(a.require("admin")).Get("/file", a.downloadFile)
				r.With(a.require("admin")).Post("/files", a.mutateFiles)
				r.With(a.require("admin")).Get("/export", a.exportFiles)
				r.With(a.require("admin")).Post("/imports/preview", a.previewInstanceImport)
				r.With(a.require("admin")).Post("/imports/apply", a.applyInstanceImport)
				r.Get("/backups", a.listBackups)
				r.Get("/backups/profiles", a.listBackupProfiles)
				r.With(a.require("admin")).Post("/backups/profiles", a.saveBackupProfile)
				r.With(a.require("admin")).Delete("/backups/profiles/{profileID}", a.deleteBackupProfile)
				r.Get("/backups/save-recovery", a.backupSaveRecoveryStatus)
				r.With(a.require("admin")).Post("/backups/recover-save", a.recoverBackupSaving)
				r.With(a.require("admin")).Get("/recovery", a.listRecovery)
				r.With(a.require("operator")).Post("/backups", a.createBackup)
				r.With(a.require("admin")).Get("/backups/{backupID}/download", a.downloadBackup)
				r.With(a.require("admin")).Get("/backups/{backupID}/preview", a.previewBackup)
				r.With(a.require("operator")).Post("/backups/{backupID}/verify", a.verifyBackup)
				r.With(a.require("admin")).Post("/backups/{backupID}/fetch-offsite", a.fetchOffsite)
				r.With(a.require("admin")).Post("/backups/{backupID}/restore", a.restoreBackup)
				r.Get("/properties", a.properties)
				r.With(a.require("admin")).Put("/properties", a.saveProperties)
				r.Get("/worlds", a.worlds)
				r.With(a.require("admin")).Post("/worlds", a.mutateWorlds)
				r.Get("/players", a.players)
				r.With(a.require("operator")).Post("/players", a.playerAction)
				r.Get("/mods", a.mods)
				r.With(a.require("admin")).Post("/mods/plan", a.planMods)
				r.With(a.require("admin")).Post("/mods/apply", a.applyMods)
				r.With(a.require("admin")).Post("/mods/manage", a.manageMods)
				r.With(a.require("admin")).Post("/modpacks/preview", a.previewModpack)
				r.With(a.require("admin")).Post("/modpacks/apply", a.applyModpack)
				r.With(a.require("admin")).Get("/modpacks/export", a.exportModpack)
				r.Get("/mods/policy", a.modPolicy)
				r.With(a.require("admin")).Put("/mods/policy", a.saveModPolicy)
				r.With(a.require("admin")).Post("/runtime/plan", a.planRuntime)
				r.With(a.require("admin")).Post("/runtime/apply", a.applyRuntime)
				r.With(a.require("admin")).Put("/recovery-policy", a.updateRecoveryPolicy)
			})
		})
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			fail(w, 404, errors.New("API endpoint not found"))
			return
		}
		if a.UI == nil {
			fail(w, 503, errors.New("frontend is not built"))
			return
		}
		a.UI.ServeHTTP(w, r)
	})
	return r
}
