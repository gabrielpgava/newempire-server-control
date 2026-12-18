# Architecture review — Non-disruptive scheduled backups

Acceptance follow-up: sequence the existing probe in the shared RCON transport, not in the backup job. This keeps the same trust boundary and avoids new protocol fallbacks or command retries.

**Approved for implementation and disposable local testing.** Reuse scheduler payload, job fences, RCON and notifications; keep manual input separate from scheduled origin at the HTTP boundary. [ADR-0004](../docs/adr/ADR-0004-scheduled-backup-save-recovery.md) governs save recovery. [ADR-0005](../docs/adr/ADR-0005-online-backup-instance-identity.md) is the only privilege-boundary change: the helper pins the registered root and launches an instance-identity reader rather than reading as root. Keep archive verification in the panel and existing archive formats and limits. Medium complexity for coordination, high risk for the new trust boundary; test it with distinct real UIDs. No schema migration or new dependency.
