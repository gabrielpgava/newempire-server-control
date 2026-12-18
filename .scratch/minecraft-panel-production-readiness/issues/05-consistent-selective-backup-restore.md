# 05: Make selective backups and restores consistent

**What to build:** Let administrators preserve and restore chosen world, dimension, player, and configuration data without unsafe live copies.

**Blocked by:** 03 Independent instance lifecycle; 04 Durable operation jobs.

**Status:** implemented; supported-host validation pending

- [x] Backup defaults derive actual configured world/dimension/player paths, and admins can select files, folders, exclusions, profiles, retention, and content inspection.
- [x] Live backups use a verified save-coordination or controlled-stop strategy and restore that state after failure, cancellation, or restart.
- [x] Restore previews exact replacements, creates a verified pre-restore recovery point, applies selected content in a safe state, and verifies integrity.
- [x] Path traversal, links, tampering, disk/operation failure, and interrupted restore scenarios fail closed and preserve recoverable data.

**Implementation notes:** Per-instance profiles use the existing SQLite settings table. Backup jobs capture an immutable normalized selection in the manifest. Restore previews add/replace/remove paths and bind confirmation to the current path effects. Selective restore merges selected paths into a staged copy of current data, preserves exclusions, keeps panel-managed ports and RCON credentials current, verifies the merged tree, and commits through the existing journaled directory swap. World, dimension, player-persistence, and root recovery paths are discovered from the configured instance.

**Validation:** Focused backup/API race tests and browser E2E cover selective profiles, exact previews, pre-restore safety backups, stale-preview rejection, unselected/excluded data preservation, interrupted merged-tree reconciliation, and desktop/mobile controls. Native Linux/systemd interruption testing remains NOT_TESTED on this macOS host.
