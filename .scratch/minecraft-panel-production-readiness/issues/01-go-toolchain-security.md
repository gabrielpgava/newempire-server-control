# 01: Pin a secure Go toolchain

**What to build:** Keep the local build and security commands on a Go patch release that fixes the observed standard-library vulnerability.

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] The supported toolchain pin and its matching architecture documentation identify Go 1.27.4 or a later verified secure patch release.
- [ ] `GOTOOLCHAIN=go1.27.4 make build && GOTOOLCHAIN=go1.27.4 make security` completes locally against disposable state with exit code 0 and captured logs.
- [ ] No thresholds or unrelated quality-gate work are changed to obtain a pass.
