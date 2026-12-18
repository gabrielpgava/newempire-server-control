# Changelog

All entries are in English. Published releases use Semantic Versioning.

## [Unreleased]

### Added

- Recoverable instance duplication and archive/restore workflows, durable job recovery, selective backup profiles, runtime and content recovery records, and a global operational overview.
- Current availability flags for systemd metrics, persisted scheduling checks, authenticated local health reporting, and an operator runbook.
- Reproducible Chromium E2E workflows for setup, sign-in, administration, responsive layouts, file safety, schedules, and update policies.

### Fixed

- Require current preview hashes for offline and remote CLI restore; keep backup preview read-only when the requested store is absent.
- Restrict the panel's HTTP listener to loopback, reject new schedules for inactive instances, and keep administrator-only file routes out of viewer UI requests.
- Show inline validation for unsafe folder names, preserve touch-sized upload controls, and keep browser E2E discovery out of active Stryker sandboxes.

### Readiness

Local tests, builds, and the security command have executed; the supported Linux/systemd two-Fabric acceptance scenario and mandatory quality gates remain unresolved. See [PRODUCTION_READINESS.md](PRODUCTION_READINESS.md). No release is claimed.

## [0.1.0] - 2026-11-03

### Added

- Go modular-monolith foundation with SQLite migrations, durable jobs, audit history, and a versioned HTTP API.
- Protected first-owner bootstrap, password sessions, CSRF/origin validation, roles, instance grants, and TOTP enrollment.
- Protected self-service password changes and TOTP disablement with all-session revocation, plus owner-only non-owner account revocation.
- Native systemd runtime integration, Java/Fabric metadata and compatibility planning, logs, readiness, and Minecraft console operations.
- Confined file operations, resumable staged uploads, import previews, recoverable deletion, verified backup archives, and explicit restore workflows.
- Modrinth hash inventory, dependency-aware content plans, managed-content policies, pins, and modpack domain support.
- Player moderation, world selection, safe property editing, schedules, metrics, and notification/offsite-storage integration modules.
- Embedded React/TypeScript interface, administrative CLI, deployment assets, and signed panel-release/update infrastructure.
- Locked offline backup, retained-data recovery and emergency owner access without a running HTTP panel; existing-state-only loading and targeted durable jobs prevent accidental bootstrap or unrelated queued execution.
- English public-product guides, OpenAPI 3.1 schemas, upstream references, and an acceptance-evidence matrix.
- Native installer access summary with the configured dashboard URL, informational private interface addresses, service-resolved data paths, and protected first-owner code display only on an interactive terminal; redirected output never reads the code.
- Short `curl | bash` Linux installer with latest-stable release selection and trusted installed-Java discovery. The initial GitHub script is explicitly trusted; its subsequent bootstrap and nine immutable-source deployment files are checksum-verified before signed-release/systemd installation.
- `make dist VERSION=... OUT=...` for unsigned embedded-UI Linux amd64/arm64 packages and a source-bound SBOM, plus read-only `make release-plan`.
- Entirely local release signing/publication with protected-main identity checks, deterministic signed source-bound provenance covering all payloads/checksums, and draft asset read-back before publication. No workflow or cloud runner is used.

### Fixed

- Reject ambiguous or automatic workflow triggers before local publication, pin GitHub operations to the official host, and abort/reap stalled draft downloads without modifying candidates or publishing.
- Validate portable backup instance metadata before stopping Minecraft or replacing world data; restore archived service memory settings as well as Java/launcher choices.
- Keep interrupted full-tree restores blocked until explicitly selected data and runtime metadata are reconciled against a verified snapshot; never automatically replace a world during reconciliation.
- Verify retained runtime recovery against the original snapshot, preserve displaced data, and latch world-format review before metadata replacement.
- Normalize reviewed imported server roots and preserve adoption identities across permission-preparation retries, with static launcher identity and authoritative Java preflight.
- Keep updater state root-private, publish umask-safe operation reports, preserve panel-lock ownership, reuse staged releases, and reconcile only final interrupted operations.
- Preserve local editor drafts through failed refreshes and require confirmation across navigation, instance changes, sign-out and supported browser unloads.
- Preserve notification deadline errors when a socket timeout precedes context-timer publication, without exposing SMTP diagnostics or changing active-context retry rules.
- Preserve panel-update postponements during ordinary/concurrent policy edits, and display refreshed server deadlines instead of stale action responses.
- Use pinned Go 1.27-compatible vulnerability tooling without disabling symbol/callgraph analysis after the initial Linux CI scanner crash.
- Validate actual SQLite schema on protected stopped-panel copies, including committed WAL, before updater snapshot/restore/restart; refuse initialization or migrations and keep unsafe state stopped for manual recovery.
- Block conflicting edits while content readiness/recovery is pending, reject duplicate mod adoption, and preserve unmanaged mods during automatic-safe maintenance.
- Redact known RCON credentials from console/player job output and errors.
- Include older conventional commit subjects in release planning even when the newest commit is documentation or a smaller repair.
- Consolidate TypeScript 7 and React plugin 6 updates with Vite client declarations and a compatible Vite 8 toolchain, without bypassing peer dependency checks.
- Synchronize the owner's explicitly selected initial Ed25519 trust root across the CLI, installer and release tooling. Unreleased old-key builds require a reviewed manual migration/reinstallation; automatic cross-key trust is not supported.

### Removed

- Automatic GitHub Actions CI/release triggers and their Dependabot update entry to avoid runner costs. Local validation, signing, and publication are used; the preserved manual workflow remains unused.

### Project policy

- PolyForm Shield 1.0.0 source-available licensing; not described as OSI-approved open source.
- Linux/systemd is the primary server runtime. Compose is panel-only; no tested Docker or Paper/Purpur runtime provider is claimed.
- Significant completed features require a checked, versioned GitHub Release; `v0.1.0` is the initial signed stable release.

### Verification still required

- Real Linux/systemd installation, Minecraft readiness, firewall, Proxmox LXC, provider delivery, and disaster-recovery acceptance. Existing host/Linux checks and their limits are recorded in the acceptance ledger; this release is not a production-readiness claim.
- Application self-updater discovery/staging, panel-only restart, and post-update rollback on a real host. See [acceptance](docs/acceptance.md) for the evidence boundary.
