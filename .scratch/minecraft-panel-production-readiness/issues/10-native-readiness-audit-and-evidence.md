# 10: Validate native deployment and production readiness

**What to build:** Give operators accurate native Linux/systemd installation and recovery guidance, and give maintainers an evidence-based readiness decision.

**Blocked by:** 01 Secure Go toolchain; 02 Browser E2E foundation; 03 Independent instance lifecycle; 04 Durable operation jobs; 05 Consistent selective backup/restore; 06 Safe Modrinth management; 07 Recoverable runtime updates; 08 Safe file and archive workflows; 09 Automation and operator dashboard.

**Status:** ready-for-agent

- [ ] README, CHANGELOG, architecture, native install/upgrade, API/jobs, backup/restore, and troubleshooting documentation match tested behavior and supported Linux/systemd boundaries.
- [ ] Required local test, build, security, and configured quality gates are executed with preserved evidence; existing quality-gate remediation remains a separate workstream.
- [ ] Isolated E2E uses disposable data and proves two independent real Fabric instances, mod/update operations, selective backup/restore, and recovery when the supported environment is available.
- [ ] `PRODUCTION_READINESS.md` reports all 20 requirement areas as PASS/FAIL/BLOCKED/NOT_TESTED with exact evidence and residual risks.
- [ ] The report ends PRODUCTION READY only when all critical gates and real E2E pass; otherwise it ends NOT PRODUCTION READY with concrete blockers.
