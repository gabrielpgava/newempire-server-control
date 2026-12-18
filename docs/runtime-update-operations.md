# Minecraft runtime update operations

The instance **Settings** page plans Minecraft, Fabric Loader, and Java changes against authoritative metadata. It checks the selected Java path against the administrator allowlist and evaluates each managed mod against the target Minecraft and Fabric versions. Review the target, warnings, incompatible mods, and planned changes before approving. Planning does not change instance files.

## Apply and verify

1. Select the Minecraft version, Fabric Loader version, and allowlisted Java executable.
2. Review the exact plan and explicitly approve it. The server recomputes the plan and rejects it if metadata or instance state changed.
3. The operation stages and validates the runtime and managed content, creates a verified pre-migration backup, and preserves the previous launcher and configuration for rollback.
4. A running instance is stopped gracefully, updated, restarted, and checked for Minecraft readiness. The update job succeeds only after that verification.
5. An instance that was already offline stays offline. Its update job remains **Recovering** until an administrator explicitly starts the instance. A successful startup completes the update; a failed startup restores the prior runtime and marks the update failed.

While verification is pending, the panel blocks ordinary file, configuration, Modrinth, and duplication mutations. Lifecycle controls, explicit runtime recovery, verified restore reconciliation, and backup-save recovery remain available; read-only and retention work can continue. A panel restart preserves the pending record and recovery step; the job remains visible as **Recovering** instead of being reported as success.

Do not run partial content or generic filesystem recovery against the pending runtime transaction. Use the runtime recovery or verified restore path so launcher metadata, managed mods, and the recovery record are resolved together.

## World-version recovery

Runtime rollback restores the previous launcher, approved configuration, and managed content. It never rolls back world or player data. If Minecraft itself was upgraded and startup fails, the panel blocks the old runtime until an administrator restores the pre-upgrade world backup. Follow the job result and restore preview before starting again.

An administrator's completed verified full restore supersedes a pending runtime update. The panel resolves that update job as failed with the selected restore backup recorded in its result.

This workflow supports local Fabric instances and administrator-allowlisted Java executables. Browser fixtures and unit tests do not prove Linux/systemd control or real Minecraft startup; validate those behaviors on a disposable supported Linux host before making a production-readiness claim.
