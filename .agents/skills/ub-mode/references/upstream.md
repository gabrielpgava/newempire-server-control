# Provenance of ub-mode and Local Maintenance

- Source: [unclebob/ub-mode](https://github.com/unclebob/ub-mode).
- Consulted revision on 2026-10-31: `57a8bdd28e45ed41900ace0bafa2ff76dd9ed70f` (`master`).
- Pinned sources: [SKILL.md](https://github.com/unclebob/ub-mode/blob/57a8bdd28e45ed41900ace0bafa2ff76dd9ed70f/SKILL.md) and [README.md](https://github.com/unclebob/ub-mode/blob/57a8bdd28e45ed41900ace0bafa2ff76dd9ed70f/README.md).
- In this revision, the tree contains only these two files; no license declaration was identified. Local content is our own adaptation of engineering practices, without distributing a verbatim copy or attributing an MIT license to upstream text.

## Integration with the Harness

| Upstream Topic | Local Treatment |
|---|---|
| Implementation, bug fixes, and refactoring | Work cycle within the PRD, with slice-by-slice verification and strict scope boundaries |
| TDD and behavioral tests | Test Plan with failure/success evidence when applicable; justified alternative for work without executable behavior |
| Domain and architecture | Official project standards and `$domain-modeling`; security and isolation remain mandatory |
| Quality tools | Crapper, Dryer, and Mutator serve as references; commands depend on stack and project configuration; equivalents and exceptions are explicit |
| Recording and context | Existing Intent artifacts and evidence, without mandatory new logs outside the delivery |
| Cleanup, commit, and push | Preservation of uncommitted changes and permissions; delivery via `$reintegrate-main` |

The `uml-viewer` appears as a companion tool in the upstream README; it is neither a prerequisite nor a dependency of this integration. No companion tools were installed and no global skills were modified.

## Future Updates

Compare the pinned revision with the new source before modifying the adaptation. Record the new SHA, differences, and governance impact; validate compatibility with AGENTS and standards, skill frontmatter, audit tests, and review scenarios. Updates are not automatic and do not execute upstream scripts.
