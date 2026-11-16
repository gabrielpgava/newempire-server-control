# 06: Complete safe Modrinth mod management

**What to build:** Let administrators discover, review, install, update, disable, and remove compatible mods while protecting unmanaged server files.

**Blocked by:** 03 Independent instance lifecycle; 04 Durable operation jobs; 05 Consistent selective backup/restore.

**Status:** ready-for-agent

- [ ] Search supports Minecraft/Fabric filters and shows useful project, author, description, version, and change-history details.
- [ ] Plans resolve required dependencies and blockers before approval; downloads are verified by trusted source and hash.
- [ ] Unmanaged, pinned, locally changed, or manually installed mods remain untouched unless an administrator explicitly reviews the change.
- [ ] Failed install/update restores the prior files or leaves a durable recovery state; changes appear in history.
