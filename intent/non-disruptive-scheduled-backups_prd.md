# PRD — Non-disruptive scheduled backups

Slug: `non-disruptive-scheduled-backups` · 2026-11-23 · [Intent](non-disruptive-scheduled-backups.md)

| ID | Requirement and acceptance |
| --- | --- |
| FR001 | A scheduled job checks live runtime status when it runs. A ready instance uses existing authenticated online coordination; a confirmed stopped instance uses the existing offline path without starting it. |
| FR002 | Unready live or ambiguous status, status errors and unsuccessful scheduled backups fail visibly, with the existing backup failure notification attempted. No scheduled job initiates stop or restart. |
| FR003 | If `save-on` cannot be verified after scheduled save suspension, preserve the durable marker and block unsafe work. Automatic cleanup and automatic repair must not stop Minecraft; explicit, confirmed administrative recovery retains the existing safety stop. |
| FR004 | Manual backups retain their existing behavior. Externally supplied manual backup input cannot select the internal scheduling policy. |
| FR005 | Managed online capture includes private files owned by the Minecraft instance without changing filesystem permissions or giving the panel root access. The capture is complete and verified before catalog publication; failure or cancellation leaves no published archive. |

BR001: Offline capture requires a stopped runtime, not merely a missing PID. BR002: Interrupted backups are not replayed. BR003: Notification delivery depends on configured integrations; the failed job remains visible independently.

Security: use the existing instance job lock, authorization, authenticated RCON and durable save fences; never expose secrets. Compatibility: legacy queued scheduled jobs must adopt the policy; old save-recovery markers retain their existing semantics. Operational logs identify the failed phase via job error, without requiring new endpoints or UI. Performance: no new runtime polling. Single integration slice; host recovery, runtime upgrade and release tooling belong to separate slices.
