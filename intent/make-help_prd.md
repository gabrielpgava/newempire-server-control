# Product Requirements Document: Discoverable Make Commands

## Metadata

- **Slug:** `make-help`
- **Date:** 2026-11-05
- **Author:** Agent
- **Origin:** `intent/make-help.md`
- **Status:** Approved

## Executive Summary

Bare `make` must display the repository's declared command targets and exit successfully without running their work recipes.

## Problem and Objectives

Today bare `make` selects the first command target rather than explaining the Make interface. The primary objective is to make the command names immediately discoverable while keeping explicit target invocations unchanged.

## Scope

### In Scope

- Make help the default action when `make` is invoked without a target.
- Display every declared phony command target, including the help command itself.
- Keep the list aligned with the Makefile's command declaration list.
- Ensure help runs no build, test, release, or application recipes.

### Out of Scope

- Repairing command targets whose backing scripts/files are known to be unavailable.
- Changing recipes, arguments, dependencies, application behavior, or adding dependencies.
- A full Makefile documentation/cleanup effort.

## Impacted Personas and Modules

- **Personas:** repository maintainer and contributors.
- **Module:** root Makefile / repository tooling only.

## Functional Requirements

### FR001 — Default command listing

Invoking `make` with no target must print all declared phony command names, each once, and exit with status 0.

**Acceptance criteria:**

- Output includes every command declared as phony, including `help`.
- No target recipe other than help's display recipe is executed.
- Listing does not imply that a target's external files or scripts are present.

### FR002 — Explicit targets remain unchanged

Invoking a named target such as `make test` must continue to select that target and its existing prerequisites/recipe.

**Acceptance criteria:**

- Existing target names and recipes are not modified by the help feature.
- GNU Make's ordinary error behavior for an unknown target is unchanged.

## Business Rules

- **BR001:** the displayed command list must come from the same Makefile declaration used to mark command targets phony; do not maintain a second independent help list.
- **BR002:** default help is informational only and must not start operational work.

## Non-Functional Requirements

- **Performance:** print locally with no network or application startup.
- **Security:** no input, credential, permission, or data handling is introduced.
- **Compatibility:** use existing Make/project tooling; add no dependency and preserve named-target invocation.
- **Observability:** command names and exit status are the only required output; no logs or telemetry.
- **Multi-tenancy:** not applicable; no application or tenant data is touched.

## Primary and Alternative Flows

1. A contributor runs `make` without arguments.
2. Make prints the declared target names and exits successfully without running other recipes.
3. A contributor may then run a named command explicitly, as before.

Alternative: `make help` explicitly prints the same list.

## Error Cases

- Unknown target: preserve GNU Make's existing non-zero error behavior.
- An explicitly selected target with missing backing files: preserve its current behavior; help does not repair or hide it.

## Integrations, Data, Security, and Migration

- No integrations, APIs, database structures, credentials, or application permissions are affected.
- Migration required: **No**. Rollback is reverting the Makefile change.

## Test Plan

- Run bare `make`; assert success and verify every declared target appears exactly once.
- Confirm output contains only the help listing and no other target recipe output.
- Check the Makefile diff to ensure existing explicit-target recipes are unchanged.
- Application build, database tests, and UI E2E are not applicable because application code and behavior are untouched.

## Acceptance Criteria

- FR001 and FR002 pass their acceptance criteria.
- The focused local command validation is executed and recorded.
- No application build or unrelated quality-gate baseline is represented as having passed.

## Known Risks and Dependencies

- Defaulting to help changes the previous implicit behavior of bare `make`; callers wanting the former behavior must use `make check` explicitly.
- Some declared targets are documented as having unavailable supporting files. They remain outside this change.

## Delivery Shape

This is a single, low-risk integration; no ticket breakdown is needed.
