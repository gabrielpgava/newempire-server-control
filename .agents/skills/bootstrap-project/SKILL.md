---
name: bootstrap-project
description: "Initial interview that transforms this empty harness into the context of a real project, generating .ai/context/business.md, architecture.md, coding-standards.md, and testing-standards.md. Use whenever .ai/context/project-status.md indicates a pending bootstrap, or when the user asks to configure/initialize the project."
---

# Skill: Bootstrap Project

## Objective

This harness begins as an empty shell: no development skill can run before we know what we are building.

This skill exists to populate, once (and revisit whenever the project changes substantially), the four documents that all other skills read as their source of truth:

* `.ai/context/business.md`
* `.ai/context/architecture.md`
* `.ai/context/coding-standards.md` ("Project-Specific Conventions" section)
* `.ai/context/testing-standards.md` ("Project-Specific Configuration" section)

And then mark `.ai/context/project-status.md` as `bootstrap: done`.

---

## When to Execute

* Whenever `.ai/context/project-status.md` indicates `bootstrap: pending` or `bootstrap: in_progress` — no other development skill should run before this.
* When the user explicitly asks to "configure the project", "initialize", "start from scratch", or equivalent.
* When the user indicates that the project has changed significantly (new technology, new module, business pivot) and asks to update the context — in this case, treat it as a review, not an interview from scratch: read what already exists, show what changed, and ask only about the differences.

## Rule Zero of this Skill

Never invent business, architecture, or stack answers on behalf of the user. Facts that can be **discovered** (e.g., "does this repository already have a `package.json`? which framework does it use?") must be investigated by the agent itself, in parallel, without asking the user. Decisions that depend on **preference, priority, or business context** always belong to the user.

---

## Process

### Step 0 — Check Current State

1. Read `.ai/context/project-status.md`.
2. Read `.ai/context/business.md` and `.ai/context/architecture.md` to see whether they are still at the bootstrap placeholder or already have real content.
3. Run a quick scan of the repository (manifest files such as `package.json`, `pyproject.toml`, `go.mod`, `pom.xml`, `Gemfile`, `Cargo.toml`, `*.csproj`, mobile app folders, `docker-compose.yml`, existing CI) to discover facts that do not need to be asked. This is agent investigation, not questions to the user.
4. Mark `project-status.md` as `bootstrap: in_progress`.

### Step 1 — Interview in Rounds

Use the same mechanism as `$grilling`: ask in rounds, numbering the questions on the current frontier, provide your recommendation when appropriate, and await user response before the next round. Do not ask all questions at once in a disorganized way — group by theme and advance as answers unblock the next round.

Mandatory topics to cover (adapt order and grouping to whatever makes sense for the project):

#### Block 1 — Identity and Business (→ `business.md`)

* Project/product name.
* One-sentence elevator pitch: what problem does it solve and for whom.
* Is it a new product (greenfield) or is this harness being added to an existing project?
* Who are the primary users/roles (e.g., admin, end customer, internal operator)?
* Business model, if applicable (SaaS, internal, open source, consumer app, etc.) — only ask if relevant; internal projects/tools can skip this.
* Which metrics matter to judge whether a change is good (e.g., retention, activation, response time, support reduction, or technical metrics if there is no commercial context)?

#### Block 2 — Architecture and Stack (→ `architecture.md`)

* Repository structure: monorepo with multiple modules, or multiple repositories? If monorepo, what are the primary directories/projects and the role of each?
* Stack of each relevant module: language, framework, database, infrastructure/deployment.
* How modules communicate with each other (REST API, events, direct call, etc.), if there is more than one.
* Is it multi-tenant? If so, what is the isolation identifier (e.g., `tenant_id`, `owner_id`, `organization_id`) and is the rule absolute (no data may cross tenants)?
* Are there established naming conventions (e.g., class suffixes, directory structure) that must be preserved?
* Are there backward compatibility constraints (legacy system in production, existing clients) that limit architectural changes?

#### Block 3 — Coding Standards (→ `coding-standards.md`)

* Naming and organization conventions specific to the chosen stack (e.g., mandatory layers, file/class suffix patterns).
* Dependency manager and policy for adding new libraries.
* If database migrations exist: which tool (Liquibase, Flyway, Prisma Migrate, Alembic, etc.)?

#### Block 4 — Testing and Environment (→ `testing-standards.md`)

* Unit/integration testing framework(s).
* E2E framework, if applicable, and how it is executed.
* Project build command (or for each module).
* How to spin up the local environment for manual/E2E testing (command, port, dependencies such as local database).
* If database integration tests exist: which database is authorized for this, and is there a strict rule against running tests against production/staging?
* Expected minimum test coverage, if the team already has a standard.
* `$ub-mode` gates: investigate existing complexity/coverage, duplication, and mutation tools and their compatibility with the stack. Define with the user the tool/version or equivalent, command, scope, threshold, whether mandatory, exclusions, and evidence; when not configured or not applicable, record rationale and limitation. Do not install tools or invent commands just to complete the bootstrap.

#### Block 5 — Process and Governance

* Should the full flow described in `AGENTS.md` (Intent → PRD → Impact Analysis → Architecture Review → Business Review → Tickets → Implementation → Tests → Reviews → Reintegration → Validation) apply to every change, or does the user want a simplified mode by default for this project (e.g., only for large changes)? Record the decision — recommended default: full flow for new features and architectural changes, simplified flow (lightweight Intent → lightweight PRD → implementation → tests → validation) for minor bugs, per the Decision Matrix in `AGENTS.md`.
* Issue/ticket tracker: local files in `.scratch/` (default) or a real tracker (GitHub Issues, Linear, etc.)? This configures `$to-tickets`.
* Branching convention and merge rules into `main` (protected branch? mandatory PR? direct push allowed?).
* Is there any rule regarding versioning credentials/secrets in this repository that should be made explicit in `AGENTS.md` (e.g., "credentials may be versioned in local file X, never remove")?

Investigate via tools (do not ask) anything that is already visible in the repository — for instance, if a `package.json` with test scripts already exists, read it rather than asking "what is the test command?".

### Step 2 — Confirm Shared Understanding

Before writing any file, summarize what was understood into a compact block and ask for explicit confirmation from the user. Only proceed after receiving a "yes".

### Step 3 — Generate Documents

Rewrite (do not merely append to) the placeholders:

* `.ai/context/business.md` — follow the business block structure: overview, mission, target audience/personas, business model (if applicable), key metrics, product principles. If the project lacks commercial context (internal tool, library), adapt the structure to "who uses this and why" rather than forcing a business model.
* `.ai/context/architecture.md` — list each module/repository with its stack and responsibility, naming conventions, inter-module communication rules, multi-tenancy rules if applicable, and a "module selection criterion" section when there is more than one obvious candidate for a change.
* `.ai/context/coding-standards.md` — preserve the existing generic foundation in the file and populate/expand only the final section "Project-Specific Conventions" with what was collected.
* `.ai/context/testing-standards.md` — preserve the existing generic foundation and populate/expand only the final section "Project-Specific Configuration", including the configuration or rationale for `$ub-mode` gates.
* `AGENTS.md` — update the "Project Structure" section (see marker `<!-- BOOTSTRAP:PROJECT-STRUCTURE -->`) with the real list of modules/repositories, and the "Flow Configuration" section (see marker `<!-- BOOTSTRAP:FLOW-CONFIG -->`) with the decisions from Block 5. Do not rewrite the remainder of `AGENTS.md` — it is generic by design.
* `.ai/context/project-status.md` — mark `bootstrap: done`, fill in date, project name, and date of last context review.

### Step 4 — Wrap-up

Notify the user that the harness is ready for use and state the recommended next action (typically: describe the first feature/task and let `$orchestrator` coordinate the flow from there).

---

## Subsequent Review (Not a Bootstrap from Scratch)

When the bootstrap is already `done` and the user wants to update context (new technology adopted, new module, business model pivot), do not repeat the full interview: read the current files, ask only what changed (same mechanism of rounds), update the affected files, and record the new date in "Last context review" in `project-status.md`. If the change is architectural and irreversible enough, consider suggesting an ADR via `$domain-modeling` rather than quietly editing `architecture.md`.

---

## Supreme Rule

A harness with incorrect context is worse than an empty harness: it instills false confidence across all subsequent skills. This skill only finishes when the user has explicitly confirmed that the summary is correct — never when the agent "thinks it understood".
