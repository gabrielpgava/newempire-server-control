# Observability Review — integrar-ub-mode

Date: 2026-10-31. Status: APPROVED. Operational impact: low.

The audit script outputs mode (`project` or `template`), reason for bootstrap blockage, structural checks, and final result; exit codes distinguish success (0), failed audit (1), and invalid usage (2). Tests exercise actual process outputs, including expected failures.

Test Plan, Implementation Review, and Validation Report aggregate decisions, commands, results, and limitations. The skill requires evidence per gate and distinguishes tool unavailability from approval; no logs containing secrets or user data are added.

There are no production services, API calls, financial workflows, databases, or tenants to instrument. Adding telemetry or infrastructure to the template is not justified for this change. Local evidence and Git history allow reproducing audits and identifying the change for rollback.
