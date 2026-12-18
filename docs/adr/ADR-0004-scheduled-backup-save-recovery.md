# Do not stop Minecraft during scheduled backup recovery

2026-11-23 · Accepted · [Scheduled backup intent](../../intent/non-disruptive-scheduled-backups.md)

As a refinement of [ADR-0003](ADR-0003-durable-online-backup-save-recovery.md), scheduled backups persist that their automatic cleanup and restart-time reconciliation may not stop Minecraft. If authenticated `save-on` fails and the server is still running, keep the recovery fence and report the failure. A confirmed administrative recovery may still stop the server as a last resort. This preserves operator control over downtime without falsely reporting saving as safe.
