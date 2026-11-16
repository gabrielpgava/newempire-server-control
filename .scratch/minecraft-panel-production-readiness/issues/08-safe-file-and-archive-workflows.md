# 08: Complete safe file and archive workflows

**What to build:** Let administrators browse and change each instance's files through reviewed, recoverable operations.

**Blocked by:** 02 Browser E2E foundation; 03 Independent instance lifecycle; 04 Durable operation jobs; 05 Consistent selective backup/restore.

**Status:** ready-for-agent

- [ ] File browsing, text edits, rename/move/delete, downloads, folder upload, and resumable upload are isolated to the selected instance.
- [ ] ZIP/TAR.GZ preview and extraction reject traversal, unsafe links, oversized entries, collisions, and archive bombs before writes.
- [ ] Overwrites show the affected paths and preserve a recovery copy; failed operations can be reconciled safely.
- [ ] Browser scenarios prove successful and rejected file/archive flows without production data.
