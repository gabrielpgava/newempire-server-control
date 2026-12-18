# Job and transaction recovery

Administrative jobs persist across browser refreshes and panel restarts. Open **Jobs** to inspect the current state, last step, progress, result, and recovery details. Closing the page does not cancel an operation. Cancellation is available only before the job crosses its non-cancellable commit barrier.

## Interrupted operations

After a panel restart, a job that was running is marked interrupted and is not blindly replayed. Review its saved step and result before retrying. If the job reports **Recovering**, the panel has a durable recovery record that still needs verification or rollback; wait for the recorded recovery action before submitting conflicting changes.

Content and runtime transactions retain their recovery receipts until the resulting files and service state are verified or rollback finishes. Do not delete `.newempire-content-*` or `runtime-recovery-*` records manually. A runtime update applied while Minecraft was offline remains Recovering until an explicit start passes health checks; see [runtime update operations](runtime-update-operations.md).

## Online backup save recovery

An online backup temporarily suspends Minecraft saving. If the panel cannot confirm `save-on`, it preserves a recovery marker and exposes **Online backup recovery** on the Backups page. Other mutations for that instance remain blocked until the recovery job re-enables saving or confirms Minecraft is stopped; independent instances remain available.

Scheduled backups run online on a ready server, offline only on a confirmed stopped server, and fail if neither mode is safe. Neither the scheduled backup nor its automatic save recovery stops the server. If automatic recovery fails, check the failed job promptly: saving may still be disabled even while players remain connected. Confirmed recovery by an administrator can stop Minecraft if RCON cannot re-enable saving.

1. Open the recovery job linked from the Backups page and review its step and result.
2. If automatic recovery is still pending, an administrator can use **Recover Minecraft saving** to retry it explicitly.
3. If RCON cannot confirm saving and the service cannot be stopped, keep the instance blocked and review the diagnostics before retrying. Do not start another online backup or mutate the instance.
4. Once the marker clears, review the failed backup job. A failed or interrupted backup is not a usable restore point; create a new backup if one is needed.

Save recovery restores the server's saving state; it does not complete or validate the interrupted backup. The job history records both the backup outcome and its recovery result.

## Restore preview confirmation

The CLI restore command requires the hash returned by a fresh preview. Review the affected paths first:

```sh
new-empire-control backup preview INSTANCE_ID BACKUP_ID
```

Then pass that response's `preview_hash` with the restore confirmation. Add `--offline` when the panel service is stopped:

```sh
new-empire-control backup --confirm --preview-hash HASH restore INSTANCE_ID BACKUP_ID
new-empire-control backup --offline --confirm --preview-hash HASH restore INSTANCE_ID BACKUP_ID
```

The hash binds the selected snapshot to the exact paths the restore will add, replace, or remove. If those paths change after preview, the restore job fails before staging; inspect a new preview and confirm its hash. A successful restore leaves Minecraft stopped for review.
