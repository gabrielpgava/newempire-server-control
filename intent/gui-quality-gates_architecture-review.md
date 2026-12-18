# Architecture Review

**Intent:** `intent/gui-quality-gates.md`\
**PRD:** `intent/gui-quality-gates_prd.md`\
**Impact:** `intent/gui-quality-gates_impact.md`\
**Verdict:** APPROVED WITH RESERVATIONS

The change belongs in repository development tooling (`scripts/quality/`, root/test package configuration and testing standards), not in runtime services or UI components. Existing Go, unittest and Vitest test runners are reused; no API, database, auth, tenancy or runtime contract changes.

The added dev dependencies are justified by the mandatory project gates and the absence of compatible configured tools. Keep all versions/source revisions/checksums pinned, Python tooling isolated, and NPM tools in `devDependencies`. The Dryer wrapper must enforce failures itself. Common mutation normalization must count only killed mutants as kills and must reject malformed/unknown statuses. Run mutators sequentially on copied/temp source; never delete existing ignored/user data.

Reservations: poly-crap adoption is low, Dryer is an unreleased SHA, Gremlins is 0.x, and the Go dry-run ceiling is below 80%. The command may report this as a failed gate but must not launch expensive Go mutations or prompt UI/test changes outside scope. No ticket split is required if gate setup and its evidence fit one safe integration; UI work is deferred.
