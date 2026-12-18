# Scheduled backups without planned downtime

Slug: `non-disruptive-scheduled-backups` · Date: 2026-11-23 · Author: Agent · Intent confirmed by owner.

## Problem and evidence

Scheduled backups can disconnect players without warning: the scheduler identifies the job as scheduled, but the backup worker treats it as a manual offline backup. The owner wants unattended backups without scheduling an interruption.

## Users, scope and benefits

Owners and administrators need predictable backups; operators and players need the server to stay available. This affects backup scheduling, runtime coordination, recovery and operator notifications in the Linux/systemd Minecraft Java/Fabric panel. Unchanged: manually requested backups, retention, restore and deployment procedures.

## Outcome and constraints

A scheduled backup runs online when Minecraft can safely coordinate it; when Minecraft is already stopped, it backs up offline. If neither is safe, the job fails and alerts rather than stopping Minecraft. Preserve the world and recovery safeguards, with no production data used in verification.

## Risks and success measures

Uncertain runtime state or failed save reactivation may leave no new usable backup. Operators must see the cause and any pending remediation. Success: scheduled jobs never issue a stop or restart, inactive servers remain inactive, healthy online backups complete and re-enable saving, and failures are visible. Doing nothing leaves unscheduled disconnects as routine backup behavior.
