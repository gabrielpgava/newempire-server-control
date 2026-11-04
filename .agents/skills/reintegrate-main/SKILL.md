---
name: reintegrate-main
description: "Integrates a delivery into main and publishes to origin/main, preserving external uncommitted worktree changes. Use upon concluding a versionable delivery, after tests and reviews, prior to the Validation Report."
---

# Skill: Reintegrate Main

Use this skill after testing and the implementation/security/observability reviews, before finalizing the Validation Report.

## Mandatory Outcome

The changes belonging to the current delivery are present in local `main` and `origin/main`. Pending changes external to the delivery scope are preserved, excluded from the commit, and recorded in the Validation Report.

## Delimit the Scope

1. Read Intent, PRD, Impact Analysis, Test Plan, and reviews for the delivery.
2. Run `git status --short` and separate files belonging to the delivery from external items.
3. Never use `git add .`, `git commit -a`, or broad globs. Add to the index only paths belonging to the Intent.
4. Do not remove, replace, rotate, or mask existing credentials/configurations. When values are versioned per project policy (see `AGENTS.md`), do not display them in commands, logs, or reports.

## Synchronize and Integrate

1. Run `git fetch --prune origin` and record the SHA of `origin/main`.
2. If the delivery is on its own branch, integrate the current `origin/main` into that branch. In case of conflicts, execute `$resolving-merge-conflicts`, tracing each hunk to its Intent/PRD and re-running affected validations.
3. Commit and push only the delivery.
4. Integrate the branch into `main`, validate conflicts, re-run proportionate validations when necessary, and run `git push origin main`.
5. If the delivery was implemented directly on `main` (small projects without protected branches — see bootstrap decision in `AGENTS.md`), commit only its files and run `git push origin main`.

## Worktree with External Pending Changes

External pending changes do not block this step. If they prevent checkout/merge on the primary working copy, use a temporary worktree created from `origin/main` for integration, without moving, deleting, or stashing external changes. Remove only the temporary worktree created by this execution after successful integration.

## Evidence

Update the Validation Report with:

* source branch and SHA of `origin/main` used;
* integration type and final SHA of `main`;
* outcome of `git push origin main`;
* external files/items still pending, identified as out of scope.

Do not approve the delivery without evidence that its changes were published to `origin/main`.
