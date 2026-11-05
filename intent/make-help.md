# Intent: Discoverable Make Commands

## Metadata

- **Slug:** `make-help`
- **Date:** 2026-11-05
- **Author:** Agent, from the owner's request
- **Status:** Approved

## Executive Summary

The repository's Make commands are not discoverable by running `make`; instead, make selects the first declared target. The owner requested that the command list all available Make commands.

## Problem and Context

The Makefile declares repository commands but has no default help output. Today, `make` selects `check`, whose recipe depends on a script documented as missing. Contributors must inspect the Makefile or scattered documentation to find command names.

This affects the project maintainer and contributors, not application users. If unchanged, command discovery remains poor and invoking the default may run an unavailable check instead of explaining the available targets.

## Objective and Expected Outcome

Make the repository's declared Make commands discoverable by invoking `make`, without running the work recipes those commands represent.

## Expected Benefits

- Maintainers and contributors can discover the Make interface immediately.
- Running bare `make` does not unexpectedly start a build, test, or operational task.

## Impacted Users and Modules

- **Users:** project maintainer and repository contributors.
- **Modules:** root `Makefile` / repository tooling only. No application, data, or deployment behavior is in scope.

## Current Process and Pain Points

The first ordinary target is `check`; bare `make` runs it. There is no help target, and the available target names otherwise require reading the Makefile or other documentation.

## Constraints and Business Rules

- Preserve the behavior of explicitly requested Make targets.
- The default command must only display command information; it must not execute another target's recipe.
- Report declared target names accurately; listing a target does not claim its underlying dependencies work.
- No financial, legal, credential, data, or application changes are needed.

## Risks

- **Technical/regression:** changing the default target could surprise callers that relied on bare `make` invoking `check`; explicit `make check` remains available.
- **Operational/product:** low risk; this only changes local command discovery.

## Expected Impact on Metrics

Neutral for product reliability/security metrics; positive for local developer workflow discoverability.

## Success Criteria

- **SC001:** bare `make` exits successfully and displays every declared Make command.
- **SC002:** bare `make` runs no build, test, release, or application recipe.
- **SC003:** explicitly named targets remain invocable by their existing names.

## Non-Implementation Criteria and Alternatives

If command names become self-evident through a different, verified default interface, a separate Make help listing may no longer be needed. Documentation-only lists were considered but do not meet the request for `make` itself to list commands.

## Open Questions

None. Scope is the Make command interface; known unavailable target dependencies are not being repaired by this request.
