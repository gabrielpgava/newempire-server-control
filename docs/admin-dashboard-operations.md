# Administration overview

The panel opens on the global Overview. It lists only active instances returned for the signed-in user, their service and readiness state, the latest backup record, active jobs, recent notifications, and application update state where the role permits it. Open an instance from its row to reach the detailed dashboard and operational pages.

## Reading instance measurements

The detailed instance dashboard reports service state and Minecraft readiness separately. Readiness requires a valid authenticated RCON response; a running systemd process alone is not proof that Minecraft accepts connections.

Memory and CPU time are shown only when systemd reports those counters. CPU time is cumulative service CPU time, not a utilization percentage. Uptime is shown only when the process start timestamp is available. A stopped instance displays `Not running`; a live process with missing accounting displays `Not reported`. Player count is shown only after a valid RCON player-list response. Free storage is measured from the instance root; a missing measurement is `Not reported`.

The latest-backup column describes the newest recorded backup. `Verified local backup` means its stored archive passed creation-time verification; it is not evidence that a restore was tested. Offsite copies are identified separately.

Historical metric rows created before availability tracking retain their recorded values in the database, but memory and CPU are exposed as unavailable. The earlier schema could not distinguish a reported zero from an unreported systemd counter.

The instance metrics API includes `memory_available` and `cpu_available`; unavailable values are returned as JSON `null`. A measured zero remains `0` when its availability flag is true.

## Jobs and notifications

The Overview shows active durable jobs. Open a job to follow its persisted step, result, and recovery details; closing the browser does not cancel it.

Recent notifications use the same instance permissions as the instance list. Panel-level events are visible only to administrators and the owner. The delivery column describes outbound notification delivery (`pending`, `delivered`, or `failed`); it does not replace the job or service state. Delivery diagnostics and credentials are not exposed in the overview.

## Automation and updates

Use an instance's Automation page for scheduled backups, graceful restarts, and mod-update checks. These schedules create traceable jobs. Backup retention is configured in Settings, outbound notification destinations in Settings, and application update checks in Application updates. Update checking, staging, and application remain distinct; only the owner can change or apply the panel update policy.

If the panel host has no administrator-configured Java executable allowlist, instance creation stays disabled and the Add an instance page reports that prerequisite. Linux/systemd service lifecycle and Minecraft startup must be validated on a supported Linux host before relying on those operations in production.
