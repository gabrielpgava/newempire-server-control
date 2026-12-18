# 07: Make runtime updates recoverable

**What to build:** Let administrators plan and apply Minecraft, Fabric Loader, Fabric API, and Java changes only after compatibility and recovery checks.

**Blocked by:** 04 Durable operation jobs; 05 Consistent selective backup/restore; 06 Safe Modrinth management.

**Status:** ready-for-agent

- [ ] The version plan lists Java requirements, mod incompatibilities, downloads, file replacements, and required administrator approval.
- [ ] Verified artifacts are staged before apply; a safety backup and previous runtime files remain recoverable.
- [ ] The server is stopped safely, updated, started, and checked through real process/log state before success is reported.
- [ ] Failed startup, incompatible mods, or configuration errors are distinguished and use a tested recovery path without replacing world/player data.
