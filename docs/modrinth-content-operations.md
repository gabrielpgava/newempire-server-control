# Modrinth content operations

The Fabric Mods page manages server-side Fabric mods for one Minecraft instance. It does not manage Paper plugins or arbitrary download URLs. Search results and plans use the instance's Minecraft version; the selected versions, required dependencies, compatibility, and file hashes are checked again by the server before changes are applied.

## Install or update content

1. Open the instance's **Fabric Mods** page and search for a project.
2. Select the project or choose **Plan managed updates**. Review every planned install, update, dependency, warning, and blocker. A plan does not change files.
3. Apply only an unblocked plan you have reviewed. The server re-creates the plan and rejects it if the reviewed plan changed.
4. The operation creates a verified restore point, stops a running Minecraft service, verifies staged downloads from the official Modrinth CDN, and commits the content transaction. Follow the durable job result.

When Minecraft was already offline, a successful content transaction is not yet a startup-health check. The next start verifies the new content or enters recovery. Content rollback restores mod and approved configuration files; it does not roll back world progress.

## Managed, pinned, and external files

- **Managed** means the file matches the project's content lock and the exact Modrinth version. Managed files can be planned for updates, pinned, disabled, or removed.
- **Pinned** means automatic planning retains the exact recorded version. Unpin before planning a newer version; pinned mods cannot be removed by the managed removal workflow.
- **External** means the file is recognized or present locally but is not owned by the content lock. It is preserved and excluded from managed updates. An administrator can adopt only a recognized exact Modrinth file after compatibility checks, a verified backup, and a stopped-server check.
- **Locally changed** means a file at a locked mod path no longer matches the recorded managed file. The panel preserves it, blocks the managed plan, and does not offer adoption while the stale lock entry remains.
- Unknown JARs, nested JARs, and files without verifiable Modrinth identity are never adopted implicitly. Automatic-safe maintenance is postponed when any installed mod is unmanaged.

For a locally changed mod, keep the file in place while reviewing the plan blocker. To resume managed updates, use the backup restore preview to restore the expected mod file and its matching `.newempire-content-lock.json` from the same verified recovery point. If no such recovery point exists, leave the file unmanaged and do not apply a managed update plan. Do not edit or delete the lock file to bypass the blocker.

## Disable, remove, and automatic-safe policy

**Disable** makes a preserved copy under `disabled-mods/` and removes the managed JAR from the active `mods/` directory through the content transaction. **Remove** removes the selected managed JAR. Both actions are confirmed operations with a verified restore point; required-dependency conflicts block removal.

Manual and notify policies do not apply changes unattended. Automatic-safe maintenance is opt-in and is limited to managed, compatible content during the configured maintenance window. It can be postponed while players are online. Unknown, external, or locally changed files prevent automatic application.

## Failed or interrupted operations

The content transaction keeps a recovery receipt until the resulting server state is verified or the rollback completes. If a job reports a pending content recovery, keep Minecraft stopped and follow the job and recovery status before starting another file or configuration mutation. The panel blocks conflicting operations while a transaction is unsettled. Do not remove `.newempire-content-*` recovery files manually.
