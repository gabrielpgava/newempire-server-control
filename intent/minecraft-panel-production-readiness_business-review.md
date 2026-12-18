# Business Review

## Metadata

**Title:** New Empire Server Control Production Readiness  
**Slug:** `minecraft-panel-production-readiness`  
**Date:** 2026-11-13  
**Intent:** `intent/minecraft-panel-production-readiness.md`  
**PRD:** `intent/minecraft-panel-production-readiness_prd.md`  
**Impact Analysis:** `intent/minecraft-panel-production-readiness_impact.md`

## Problem and Pain

The panel's core users operate persistent Minecraft worlds and player data. A failure during backup, restore, update, or job recovery can cause significant data loss or downtime; unclear job status also forces administrators to rely on logs or terminal commands.

Pain intensity is **high** because world/player data and access control are central to the product. The exact frequency and support burden are **not measured**; repeated lifecycle, backup, and update operations are part of the intended administrative workflow.

## Impacted Audience

- **Owners and administrators:** direct benefit from safe maintenance and a trustworthy readiness decision.
- **Operators:** direct benefit from clear job status, safe lifecycle controls, and recoverable server operations.
- **Viewers:** benefit from accurate read-only visibility without gaining new privileges.
- **Maintainers:** benefit from repeatable local validation and accurate support documentation.

## Value

The work advances the project's owner-selected priorities of reliability and security. It can reduce manual intervention during routine operations and improve confidence in recovering worlds and player data. No numeric retention, activation, support-load, or SLA targets are defined, so the review does not claim a measured improvement.

## Complexity vs. Benefit

- **Complexity:** very high across several existing backend domains, the browser UI, native deployment, and real operational tests.
- **Expected user value:** high if backups, updates, job recovery, and instance isolation are proven end to end.
- **Cost/benefit:** favorable only when changes reuse existing domain behavior and do not replace working subsystems wholesale.

## Operational Impact

The panel is intended to let owners/admins perform routine local server administration through the UI. Durable operation status and recovery instructions should lower terminal-only diagnosis. The work also increases maintainer burden by adding browser E2E setup and stronger evidence requirements; these costs are justified by the risk of unverified data-changing workflows.

The archive workflow keeps instance files and identity indefinitely because the owner did not specify a retention period. This minimizes accidental data loss but consumes disk space until a permanent-purge policy is explicitly defined.

## Strategic Compatibility

The product is a free, self-hosted Minecraft Java/Fabric control plane installed on the target host. The user's clarification rules out hosting this application through Coolify. Maintaining native Linux/systemd scope is consistent with the business and architecture context; this delivery must not imply untested operating systems or server providers.

## Impact on Existing Users

Preserve current databases, worlds, credentials, roles, and local workflows. Any visible change must explain progress, failure, and recovery. New confirmations or recovery prompts should reduce ambiguity rather than add unnecessary friction.

## Alternatives

- **Claim readiness from existing unit tests:** rejected; mocked tests do not prove real backup, restore, update, or browser behavior.
- **Only publish an audit report:** insufficient for the user's explicit request to correct verified gaps and complete local gates.
- **Rewrite the current implementation:** rejected; the source audit found substantial working domains and tests that should be reused.
- **Lower quality thresholds or ignore skips/failures:** rejected; this would produce misleading evidence.

## Priority

**Strategic.** Reliability and security are core success measures for the product, and honest readiness evidence is necessary before operators rely on it for valuable server data.

## Verdict

**APPROVED WITH RESERVATIONS.**

The expected user value is high and aligned with the product's mission. Approval is limited by the current Go security pin, failing historical quality-gate baselines, unexecuted real Minecraft E2E, and incomplete host recovery evidence. The system must not be described as production ready unless those conditions are resolved or explicitly remain as blockers in the final report.
