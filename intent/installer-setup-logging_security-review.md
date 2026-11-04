# Security Review — Installer Setup and Service Logs

## Scope Reviewed

- Intent/PRD/Impact: `intent/installer-setup-logging.md`, `_prd.md`, `_impact.md`
- Implementation: `install.sh`, `deploy/bootstrap.py`, `deploy/install.py`, `Makefile`, and installer tests.
- Project policy: `.ai/context/coding-standards.md` logging rule and `.agents/skills/security-review/SKILL.md`.

## Assessment

- **Risk level:** Medium. The setup code is a first-owner credential; interactive display is retained, but captured output must remain secret-free.
- **Captured logs:** The non-TTY path returns before opening `setup-token`; it reports that the code was withheld and gives a safely quoted local retrieval command. Tests assert no token-file open, no token output, and unchanged file contents.
- **Interactive display:** The code is printed only after systemd start succeeds and only after existing canonical-path, ownership, permission, regular-file, link-count, size, and format checks. Output warns not to share the code or terminal recordings. Missing/unsafe files do not expose a code and are never generated or modified by reporting.
- **Other secrets:** Progress, errors, and integrity messages contain no credentials. No secret, authentication, authorization, tenant, database, or application API behavior was changed.
- **Host boundary:** Root/Linux checks remain; missing systemd exits before installation/service calls and explicitly rejects Docker containers without systemd. No alternate service manager was added.
- **Supply-chain integrity:** Immutable source commit and file hashes remain enforced. All nine staged files match the referenced committed source; the root digest matches the bootstrap bytes. Tampering has a nonzero result and a visible SHA-256 error.
- **Automated scan:** `make security` passed. Govulncheck found no reachable vulnerable symbols. It did report module advisory `GO-2026-5932` for the unmaintained `golang.org/x/crypto/openpgp` package in required module `golang.org/x/crypto@v0.58.0`; it states the application does not appear to call the vulnerable package. `npm audit --omit=dev` found 0 vulnerabilities. No dependency changes are part of this installer intent; assess the module advisory separately if package usage changes.
- **Limitations:** No live Linux/systemd installation or privileged traversal test ran on this macOS host; three root-only tests were skipped. Deterministic tests cover the host/start paths. Interactive terminal recording remains a human-handling risk despite the warning.

## Verdict

**APPROVED WITH RESERVATIONS.** No captured-token exposure or reachable vulnerability was found in this change. Preserve the TTY-only boundary. Track the unreachable module advisory and platform-test limitations as residual risks; neither justifies changing dependencies or deployment scope here.
