# 03: Complete independent instance lifecycle

**What to build:** Let an administrator create, import/adopt, duplicate, configure, operate, and recoverably archive independent local Minecraft instances safely. Archive after a verified local safety backup, retain the registered identity and files, and provide restore without starting Minecraft. Permanent purge and automatic expiry remain out of scope until a retention policy is chosen.

**Blocked by:** None; 02 Browser E2E foundation passed locally.

**Status:** in-progress

- [ ] A duplicate receives its own identity, service account, paths, secrets, and conflict-free ports while preserving reviewed server content.
- [ ] Archiving requires a stopped instance and verified backup; failure leaves the instance active, while success excludes it from active operations and retains its files for restoration.
- [ ] Restoring an archived instance verifies the retained root and safety archive, reuses its identity and ports, and leaves Minecraft stopped.
- [ ] Port, path, process, and resource conflicts are rejected before any destructive side effect.
- [ ] Starting, stopping, restarting, or failing one test instance leaves another instance manageable and its data unchanged.
- [ ] Role and instance permissions are enforced by the server for every lifecycle operation.
