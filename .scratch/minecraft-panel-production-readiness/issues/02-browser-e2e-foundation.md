# 02: Establish browser E2E foundation

**What to build:** Give maintainers a pinned, reproducible real-browser test command for the panel's local web workflows.

**Blocked by:** None (can start immediately).

**Status:** done

- [x] A test-only browser runner and explicit npm script execute from a fresh local checkout without changing production dependencies.
- [x] A test starts the app with disposable data, exercises setup/login and the authenticated empty-instance view, and verifies operation feedback.
- [x] The run captures its action log and desktop/mobile screenshots, and cleans up the app process, browser profile, and port.
