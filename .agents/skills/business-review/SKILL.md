---
name: business-review
description: "Reviews a change for business value, user impact, retention, support reduction, perceived value, and operational utility. Use to validate whether the solution is worth delivering."
---

# Skill: Business Review

## Objective

Validate whether the proposed solution generates real value for users and for the project/business, based on `.ai/context/business.md`.

This skill acts as a Product Manager / Head of Product. Its role is to ensure the solution is not only technically sound — it must also be useful.

## Core Principle

Code does not create value. Features do not create value. Value is created when a user's real problem is solved.

---

## Mandatory References

* `AGENTS.md`
* `.ai/context/business.md`
* Intent, PRD, Impact Analysis

## Input / Output

Input: `intent/<slug>.md`, `intent/<slug>_prd.md`, `intent/<slug>_impact.md`
Output: `intent/<slug>_business-review.md`

---

## Process

1. **Understand the problem** — does the Intent make clear what real problem is being solved? If not, reject.
2. **Validate the pain** — intensity (low/medium/high/critical) and frequency (rare/occasional/frequent/daily).
3. **Evaluate impacted audience** — by persona/role, per `.ai/context/business.md`.
4. **Evaluate value** — what improves after implementation (less manual work, fewer support tickets, higher retention, better organization)?
5. **Complexity vs. benefit** — classify both and cross-reference them. High complexity + low benefit is typically rejected; low complexity + high benefit is top priority.
6. **Operational impact** — does it reduce or increase work for those operating the system?
7. **Impact on metrics** defined in `.ai/context/business.md`.
8. **Strategic compatibility** — does the feature bring the product closer to or further from the vision described in `.ai/context/business.md`?
9. **Impact on existing users** — training requirements, behavioral shifts, adoption resistance.
10. **Alternatives** — is there a simpler way to solve the problem?
11. **Priority** — low/medium/high/strategic.

---

## Product Checklist

* [ ] real problem identified
* [ ] value identified
* [ ] impacted audience identified
* [ ] operational impact identified
* [ ] strategic compatibility validated

## Rejection Criteria

Unclear problem, low benefit, excessive complexity, negative operational impact, no perceptible value.

## Approval Criteria

Solves a relevant problem, delivers clear value, strong cost-benefit ratio, aligned with product strategy.

---

## Final Classification

User value (very low → very high), business value (very low → very high), recommended priority.

## Final Verdict

APPROVED / APPROVED WITH RESERVATIONS / REJECTED, with rationale and recommendations.

## Next Step

If approved, proceed to `$generate-tests` or implementation, as defined by `$orchestrator`.

---

## Supreme Rule

A feature should not exist simply because it can be built. It must exist because it solves a relevant problem in an economically justifiable way. Every line of code introduces cost — only significant problems justify that cost.
