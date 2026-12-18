# 09: Complete automation and operator dashboard

**What to build:** Give owners and operators a single clear view of server health and scheduled work, with understandable alerts and operation history.

**Blocked by:** 03 Independent instance lifecycle; 04 Durable operation jobs; 05 Consistent selective backup/restore; 06 Safe Modrinth management; 07 Recoverable runtime updates; 08 Safe file and archive workflows.

**Status:** ready-for-agent

- [ ] The general dashboard reports registered/online/offline servers, reliable CPU/RAM/storage/uptime/player values, active jobs, recent backups, updates, and alerts.
- [ ] Schedules cover approved backups, restarts, and update checks with retention, failure notification, and durable execution history.
- [ ] Checking, downloading, and installing updates remain distinct; installation requires approval unless an owner explicitly selects an automatic policy.
- [ ] Browser tests cover empty/loading/error/success states, mobile layout, destructive confirmations, and live operation feedback.
