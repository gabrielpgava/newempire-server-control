# Architecture Review: Discoverable Make Commands

## Scope and Correct Location

The change belongs in the repository-root `Makefile`, the existing home of local repository commands. No application package, frontend module, deployment logic, database, or API is involved.

## Reuse and Complexity

The Makefile already declares its command targets as `.PHONY`; a single command-name variable can supply both `.PHONY` and help output. No new script, parser, dependency, abstraction, or documentation framework is needed.

## Stack, Compatibility, and Data

- Uses existing GNU Make and shell `printf` capabilities.
- A default help goal affects only bare `make`; explicitly named target rules remain unchanged.
- No database, data migration, query, API, or external integration impact.
- No new technical debt beyond requiring future command names to be added to the shared target list.

## ADR Assessment

No ADR is required: this is a small, reversible local tooling change and does not modify application architecture or introduce a dependency.

## Verdict

**APPROVED.** The root Makefile is the correct module and a shared target list is the smallest approach that keeps the phony declaration and help output aligned. Preserve existing target recipes and keep the default help recipe side-effect-free.
