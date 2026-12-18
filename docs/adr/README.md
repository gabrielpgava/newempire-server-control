# ADR Index

This file is the single source of truth for which ADR numbers are already in use.

Before creating a new ADR, the agent must:

1. Check the **next available number** below.
2. Create `docs/adr/ADR-XXXX-<slug>.md` using `.ai/templates/adr_template.md` (major decisions) or the lightweight format from `.agents/skills/domain-modeling/ADR-FORMAT.md` (small, reversible decisions).
3. Add a new row to the table below, within the same delivery that creates the ADR.

Never reuse an already listed number, even if the work was performed in an isolated thread/context of another ongoing Intent. When in doubt about the most current number, check `docs/adr/` directly in addition to this index.

## Next available number

`ADR-0008`

## Registered ADRs

| ADR | Title | Related |
|---|---|---|
| ADR-0001 | [Configure project-wide quality gates](ADR-0001-project-quality-gates.md) | `gui-quality-gates` |
| ADR-0002 | [Recoverable instance archival](ADR-0002-recoverable-instance-archive.md) | `minecraft-panel-production-readiness` |
| ADR-0003 | [Durable online backup save recovery](ADR-0003-durable-online-backup-save-recovery.md) | `minecraft-panel-production-readiness` |
| ADR-0004 | [Do not stop Minecraft during scheduled backup recovery](ADR-0004-scheduled-backup-save-recovery.md) | `non-disruptive-scheduled-backups` |
| ADR-0005 | [Capture managed online backups as the instance user](ADR-0005-online-backup-instance-identity.md) | `non-disruptive-scheduled-backups` |
| ADR-0006 | [Per-instance recovery policy, startup log verification, and installer hosting defaults](ADR-0006-instance-recovery-and-installer-hosting-defaults.md) | `automated-hosting-readiness` |
| ADR-0007 | [Panel-owned same-filesystem restore/trash workspaces and privileged restore-commit](ADR-0007-managed-restore-staging-and-privileged-commit.md) | `automated-hosting-readiness` |
