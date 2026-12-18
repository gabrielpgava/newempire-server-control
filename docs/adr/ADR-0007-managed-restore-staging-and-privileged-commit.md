# ADR-0007 — Panel-owned same-filesystem restore/trash workspaces and privileged restore-commit

2026-12-17 · Approved for implementation · Owner and agent

[Intent](../../intent/automated-hosting-readiness.md) · [PRD](../../intent/automated-hosting-readiness_prd.md) · [Impact](../../intent/automated-hosting-readiness_impact.md)

## Context and alternatives

1. **Parent directory trust invariant (`trustedDir`)**: `deploy/install.py` creates `/srv/new-empire/instances` as `root:root` mode `0755`, and `internal/servicehelper/trusted_linux.go` (`checkTrusted`) strictly enforces `st.Uid == 0 && st.Mode&0022 == 0` on every ancestor of managed instance roots so an unprivileged or compromised panel process cannot swap an instance root symlink/directory before root runs `prepare` or `backup-capture`.
2. **Unprivileged panel operations inside `filepath.Dir(i.Root)`**: Restore (`internal/api/backups.go`), archive import (`internal/api/files.go`), and file trash/recovery (`internal/api/files.go`) all run as the unprivileged `new-empire-control` user and need same-filesystem atomic rename directories. On Linux hosts following `deploy/install.py`, calling `Mkdir(".nesc-restore-*")`, `Mkdir(".nesc-recovery-*")`, or `RenameNoReplace` directly inside `/srv/new-empire/instances` fails with `EACCES`.
3. **Rejected alternatives**:
   - Making `/srv/new-empire/instances` group-writable or adding POSIX ACLs for `new-empire-control` would set `st.Mode&0022 != 0` and violate `checkTrusted` (`security_linux_test.go`), weakening the root boundary.
   - Moving archive extraction into the privileged helper would violate the principle that untrusted archive parsing stays unprivileged.

## Decision

1. **Panel-owned same-filesystem workspaces under `/srv/new-empire/instances`**:
   - Preserve `/srv/new-empire/instances` as `root:root 0755`.
   - `deploy/install.py` provisions `/srv/new-empire/instances/.nesc-staging` (`new-empire-control:new-empire-control 0700`).
   - `servicehelper`'s `provisionDataRoot` ensures both `.nesc-staging` (owned by `panel.uid:panel.gid`, `0700`) and `.nesc-recovery-<instance-id>` (owned by `panel.uid:panel.gid`, `0700`) on the same device inside `/srv/new-empire/instances`.
   - Unprivileged restore/import jobs extract and validate staging trees inside `.nesc-staging/.nesc-restore-<id>` (while retaining compatibility with directly writable parent directories in tests/local setups), and `recoveryRoot` opens an existing `.nesc-recovery-<id>` before attempting `Mkdir`.
2. **Audited, stopped-only privileged `restore-commit`**:
   - Add `new-empire-runtime restore-commit <instance-id> <stage-id>` (permitted via `deploy/sudoers/new-empire-control`).
   - Under `lockRegistry()`, `restore-commit` loads the root-owned manifest, rejects adopted instances, proves the systemd unit is stopped with zero orphan processes (`proveStopped`), verifies parent/root identity (`(m.Device, m.Inode)` and same `st.Dev`), validates `.nesc-staging` (`0700` panel-owned) and the staged `data` tree via `prepareManaged(..., apply=false)` (rejecting links, special files, and unexpected owners before any swap), executes `backups.CommitRestore` (`parent = /srv/new-empire/instances`, `stage = ".nesc-staging/.nesc-restore-<stage-id>/data"`), streams `backups.RestoreResult` JSON to stdout even on partial failure when recovery/journal artifacts were written, normalizes permissions/ACLs on the newly restored tree via `prepareManagedInstance`, and persists the refreshed `(Device, Inode)` to the root-owned instance manifest via `savePreparedIdentity`.

## Consequences and rollback

- `checkTrusted` (`st.Uid == 0 && st.Mode&0022 == 0`) remains completely intact on `/srv/new-empire/instances`, and archive parsing/decompression remains completely unprivileged.
- Backup/restore, file trash/recovery, and archive import work end-to-end as `new-empire-control` on Linux systemd hosts without `EACCES`.
- Rollback requires reverting the commits and regenerating `deploy/bootstrap.py` / `install.sh` hashes; no database schema change is involved.
