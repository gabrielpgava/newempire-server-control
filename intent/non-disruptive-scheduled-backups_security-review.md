# Security review — Non-disruptive scheduled backups

ADR-0005 follow-up: capture is opt-in through a separate sudoers drop-in, independently validated with `visudo` in the disposable VM. The helper verifies the root registration and launches a fixed binary with the instance UID/GID and no supplementary groups. Tree reads use the pinned root, refuse links and mount crossings, and reject unexpected owners and special entries. The Linux test exercised symlink, hardlink and FIFO rejection; the guest sudoers rule denied extra arguments. This is not a production authorization or a complete isolation test.

2026-11-23 · **Approved for this scope** · Medium operational risk (world data).

The public backup request remains strict and rejects the internal `scheduled` field. The scheduler uses the existing admin-created, instance-scoped queue. Manual save recovery still requires administrator permission and confirmation; startup reconciliation cannot opt into stopping a scheduled instance. The existing worker fence protects the instance while its saving state is uncertain. No new external integration, permissions, secrets, or tenant boundary; the installation remains a single administrative domain.

Evidence: `TestScheduledBackup`, `TestScheduledBackupSaveRecovery` scenarios in `internal/api`, the full race suite, and `make security` (exit 0; no reachable Go advisories or production npm advisories; an advisory in an uncalled required module was reported).
