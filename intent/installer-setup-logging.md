# Intent: Installer Setup and Service Logs

## Metadata

- **Slug:** `installer-setup-logging`
- **Date:** 2026-11-03
- **Author:** User / Agent
- **Status:** Approved

## Executive Summary

Administrators need installer output that makes installation progress and service startup easy to find, explains safe local setup-code retrieval when output is captured, and clarifies why a service did not start in a Docker container without systemd.

## Problem

The installer prints the first-owner setup code only to an interactive terminal, keeping credentials out of captured logs. The captured-output message does not explain that security reason clearly. Installer progress is sparse, so users cannot easily tell what completed or whether the service started. A regular Docker container does not provide the systemd host required by this installer, so it cannot start the managed service.

If unchanged, users will continue searching for the setup code and may mistake an unsupported container environment for a successful installation or an unexplained failure.

## Business Context

New Empire Server Control is a self-hosted Linux/systemd panel. Owners and administrators install and operate it themselves. Docker deployment of the panel is not currently supported; its Compose file is for the frontend development server only.

The setup code is a sensitive first-owner credential. After reviewing the repository’s mandatory coding and security rules, the user chose to preserve the prohibition on logging tokens; captured output must explain how to retrieve the code locally without printing it.

## Objective and Expected Benefits

Make installation progress and service state clear in captured output, provide an explicit safe local retrieval path for the first-owner setup code, and explain unsupported Docker/systemd conditions without implying success.

## Impacted Users

- Owners and administrators installing the panel.

## Impacted Modules / Systems

- Root `install.sh`, `deploy/bootstrap.py`, `deploy/install.py`, and their automated tests: impacted because the public installer verifies each stage with immutable commit and SHA-256 pins.
- `Makefile` test discovery: a required local test gate was discovered to search the wrong directory/pattern and exit before the deploy and Go suites; the user approved the minimal correction so mandatory validation can run.
- Existing `release-test` Go target: the testing standards identify its `scripts/release` path as deleted/unsupported; only its Python discovery command is corrected here, not the unrelated Go target.
- Go application, database, web UI, and Minecraft runtime behavior: not changed.
- Linux/systemd service manager: used by the installer; Docker without active systemd remains unsupported.

## Current Process and Pain Points

The installer verifies a signed release, installs files, and runs `systemctl enable --now`. It then reports access details. The setup code is withheld if stdout is not a terminal, and progress output does not clearly identify the systemd startup result. A container without systemd cannot satisfy the installer prerequisite.

## Constraints and Known Rules

- Keep the supported installation target Linux with a booted systemd host.
- Do not introduce Docker deployment support or start a service by an alternate mechanism.
- Preserve the immutable installer trust chain; update source commit and checksums as required, without falling back to mutable downloads.
- Keep the validated first-owner setup code out of redirected/captured installer output; explain that it is withheld to avoid logging credentials and provide a local retrieval command. Preserve the existing interactive display and terminal-recording warning.
- Never generate, replace, or alter the setup code for reporting.

## Risks

- **Security:** interactive terminal output still displays the setup credential and could be recorded. Preserve its warning; never print the credential to redirected/captured output.
- **Regression:** progress output could claim success before systemd confirms the start. Emit success only after the start command succeeds; otherwise report failure and nonzero exit.
- **Compatibility:** Docker containers without systemd must fail with an explicit prerequisite message, not be treated as supported installs.
- **Integrity/availability:** installer files are pinned across multiple bootstrap stages; stale or mismatched pins can reject the installer or serve old behavior. Refresh and verify the full chain without weakening its checks.

## Success Criteria

- **SC001:** A valid existing setup code appears in interactive terminal output after successful installation; captured output contains no code and provides a safe local retrieval command.
- **SC002:** Installer output identifies key progress and confirms service startup only after systemd successfully starts it.
- **SC003:** A host/container without active systemd receives an explicit unsupported-prerequisite error and no success claim.
- **SC004:** Existing safe token-file validation and behavior for missing or unsafe tokens remain intact.
- **SC005:** The public installer resolves to the changed installer through the existing immutable commit and SHA-256 checks, with no integrity bypass.

## Non-Implementation Criteria

Do not add a production Docker deployment, a Docker Minecraft runtime adapter, or a non-systemd service manager in this change.

## Alternatives Considered

- Print the setup code to captured output: rejected because it violates the repository's mandatory no-token-logging rule and security-review criteria.
- Add full Docker deployment support: materially broader architectural work and outside this request.

## Open Questions

None. The user confirmed preserving the repository's no-token-logging rule while continuing with progress and service diagnostics.
