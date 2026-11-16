# 04: Reconcile durable operation jobs

**What to build:** Make long-running server operations observable, isolated, and safely recoverable across panel restarts.

**Blocked by:** 03 Independent instance lifecycle.

**Status:** ready-for-agent

- [ ] Jobs expose durable IDs, instance/type, state, step/progress, timestamps, structured result/error, retry metadata, and safe cancellation boundaries.
- [ ] Incompatible operations on one instance cannot overlap; work on separate instances remains independent.
- [ ] A restart during controlled work reconciles its real state without blindly replaying restore, delete, or update actions.
- [ ] An online backup records save suspension before `save-off`; panel restart re-enables saving or confirms the server stopped, while the instance queue remains blocked and an admin retry is available on failure.
- [ ] The UI maps active save-recovery work to a visible recovering state and preserves its result after reconnect.
- [ ] The UI can reconnect to a job and show progress, failure, recovery, and completed history.
