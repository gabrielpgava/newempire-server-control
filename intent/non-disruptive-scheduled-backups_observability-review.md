# Observability review — Non-disruptive scheduled backups

2026-11-23 · **Approved for this scope**

The schedule records the last job ID. The job records failure even if notification delivery is unavailable. Scheduled failures request the existing `backup_failed` event; unresolved saving state also surfaces the existing recovery fence and admin action. Job and instance IDs correlate the records. No new credentials or RCON payloads are added to notifications. No additional metrics are required for this correction.

Focused tests cover the scheduled failure event and a failed automatic reconciliation leaving the recovery state visible. External notification delivery was not exercised.
