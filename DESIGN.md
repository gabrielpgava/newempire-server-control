---
name: New Empire Server Control
description: A clear working record for managing local Minecraft servers.
colors:
  canvas: "#eef3ee"
  surface: "#fcfdfb"
  ink: "#203e35"
  muted: "#53695d"
  rail: "#193b36"
  rail-text: "#e6efe6"
  rail-muted: "#b4c7ba"
  accent: "#256447"
  accent-hover: "#194b34"
  selection: "#dcebdc"
  border: "#cbd8ca"
  subtle: "#e5ece2"
  focus: "#2e724f"
  danger: "#a23835"
  warning: "#805813"
  success: "#25583e"
  error-surface: "#fff0eb"
  error-border: "#e3bcb0"
  error-ink: "#91332e"
  warning-surface: "#fff4dc"
  warning-border: "#dfc784"
  success-surface: "#e8f2e2"
  success-border: "#bbd3b1"
  white: "#ffffff"
typography:
  ui:
    fontFamily: "-apple-system, BlinkMacSystemFont, Segoe UI, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: "1.5"
  page-title:
    fontSize: "clamp(24px, 2.1vw, 30px)"
    fontWeight: 650
    lineHeight: "1.2"
    letterSpacing: "-0.025em"
  section-title:
    fontSize: "17px"
    fontWeight: 650
    lineHeight: "1.35"
  control-label:
    fontSize: "13px"
    fontWeight: 600
  metadata:
    fontSize: "12px"
    fontWeight: 400
  mono:
    fontFamily: "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace"
    fontSize: "12px"
rounded:
  control: "5px"
  dialog: "8px"
spacing:
  space-1: "4px"
  space-2: "8px"
  space-3: "12px"
  space-4: "16px"
  space-5: "20px"
  space-6: "24px"
  space-8: "32px"
  space-10: "40px"
components:
  button-primary:
    backgroundColor: "{colors.accent}"
    textColor: "{colors.white}"
    rounded: "{rounded.control}"
    height: "38px"
    padding: "8px 12px"
  notice-error:
    backgroundColor: "{colors.error-surface}"
    textColor: "{colors.error-ink}"
    rounded: "{rounded.control}"
    padding: "14px 16px"
---

# Design System: New Empire Server Control

## Overview

**Creative North Star: "A clear working record for each instance."**

The administration workspace follows the approved survey-sheet direction: a pine-navy navigation rail, pale green-neutral work surface, compact ruled data, and familiar browser controls. Readiness, safety, and durable operation status lead each task. The interface stays practical and quiet; it does not imitate a game dashboard or add decoration around operational data.

The interface is designed for routine laptop administration with occasional phone checks. It is light-first for sustained table reading. A dark theme is not currently implemented; new work must preserve the existing light surface rather than invent a second palette.

## Colors

The palette uses a committed pine shell and restrained forest accent over pale, low-contrast green-neutral surfaces.

### Primary
- **Pine accent** (`#256447`): Primary actions, links, and active workflow controls.
- **Pine hover** (`#194b34`): Hover state for primary actions and links.

### Neutral
- **Pale canvas** (`#eef3ee`): Main workspace background.
- **Near-white surface** (`#fcfdfb`): Forms, sections, and working panels.
- **Deep pine ink** (`#203e35`): Primary text.
- **Survey-muted ink** (`#53695d`): Secondary text and hints.
- **Pine rail** (`#193b36`): Navigation surface.
- **Rail text** (`#e6efe6`): Primary rail labels.
- **Rail-muted text** (`#b4c7ba`): Secondary rail labels.
- **Boundary line** (`#cbd8ca`): Section and control borders.
- **Soft green surface** (`#e5ece2`): Disabled and secondary controls.
- **Selected wash** (`#dcebdc`): Selected tabs and choices.
- **Keyboard focus** (`#2e724f`): Visible focus ring.

### Semantic
- **Danger** (`#a23835`): Destructive controls and critical status.
- **Warning** (`#805813`): Warnings and unresolved operational state.
- **Success** (`#25583e`): Verified success state.
- **White** (`#ffffff`): Text on the primary action.

## Typography

**Body font:** System sans (`-apple-system`, BlinkMacSystemFont, Segoe UI, sans-serif).  
**Data font:** System monospace for code, paths, and identifiers.

The hierarchy is compact and legible for administrative forms and tables. Page titles use a restrained responsive 24–30px scale; section titles are 17px; labels are 13px; metadata is 12px. Body copy stays at 14px with 1.5 line-height.

## Layout

**Layout:** A 232px navigation rail and instance toolbar frame one wide work area. Instance forms use a two-column field grid on desktop and one column below 600px. The duplicate workflow keeps one page-level scroll owner: source context first, target configuration next, then the content preview and confirmation. Its source and review content stack on narrow viewports.

`Layout: Setup and sign-in - complete one account form in a centered narrow column -> auth-page; scroll owner: document; anti-patterns: app shell under authentication, nested vertical scrolling, page-level horizontal overflow.`

`Layout: Add an instance - choose managed setup, browser import, or allowlisted local adoption -> page-grid; scroll owner: document; anti-patterns: fake instance cards, nested vertical scrolling, page-level horizontal overflow, enabled creation without a verified Java executable.`

`Layout: Instance dashboard - read lifecycle readiness, live measurements, recovery coverage, and recent jobs in task order -> page-grid (https://github.com/changeroa/StyleGallery/blob/main/patterns/grid-repetition/page-grid.md); scroll owner: document, with labelled job tables owning horizontal overflow; anti-patterns: duplicate metric tiles, wrapped job identifiers, nested vertical scrolling, page-level horizontal overflow.`

`Layout: Automation - review schedules and recent outcomes before creating a policy -> page-grid (https://github.com/changeroa/StyleGallery/blob/main/patterns/grid-repetition/page-grid.md); scroll owner: document, with labelled schedule tables owning horizontal overflow; anti-patterns: wrapped time/state/identifier values, nested vertical scrolling, page-level horizontal overflow.`

**Layout:** The archived instances page uses the existing page grid and one responsive table for identity, archive time, and recovery backup. The document owns vertical scrolling; the table may scroll horizontally on narrow screens. Avoid nested vertical scroll regions, card grids, and page-level horizontal overflow.

`Layout: Archived instances - compare recoverable servers and restore one -> page-grid (https://github.com/changeroa/StyleGallery/blob/main/patterns/grid-repetition/page-grid.md); scroll owner: document; anti-patterns: nested vertical scrolling, card grids, page-level horizontal overflow.`

`Layout: Operational overview - compare registered instance readiness and follow current work -> page-grid (https://github.com/changeroa/StyleGallery/blob/main/patterns/grid-repetition/page-grid.md); scroll owner: document, with labelled tables owning horizontal overflow; anti-patterns: metric tiles, nested vertical scrolling, page-level horizontal overflow.`

The main work area is capped at 1600px. At 1200px the workspace tightens; at 900px the rail becomes an explicit menu; at 600px forms, sections, and actions stack for mobile use.

Section groups use 24px vertical spacing and a 24px top inset; headings sit 12px above their content, and form fields use 12px vertical separation. The larger group gap preserves a compact but clear reading rhythm.

## Elevation & Depth

The interface separates content with thin neutral-green rules and small tonal shifts. Sections use one border and a pale surface; they do not use nested card grids. The single soft shadow is reserved for the confirmation dialog.

## Shapes

Inputs, buttons, notices, tables, and standard sections use a 5px radius. Confirmation dialogs use an 8px radius. Controls use a minimum 38px desktop height; touch targets are at least 44 × 44px on narrow layouts with 8px between neighboring controls.

## Motion

The mobile navigation uses a brief position reveal under normal motion and an opacity cross-fade when reduced motion is requested. Loading indicators rotate normally and use an opacity pulse in reduced-motion mode. Button color transitions remain short; other content does not move on its own.

## Components

### Buttons
- **Structure:** Native button or anchor with one Lucide icon and an outcome label.
- **Variants:** Primary, secondary, danger, and ghost.
- **States:** Hover, focus-visible, disabled, busy.
- **Accessibility:** Keep an accessible name, visible keyboard focus, and disabled state; confirmation and cancel are never the default destructive action.

### Forms
- **Structure:** Labeled `Field`, `CheckField`, and `SubmitForm` components inside a `Section`.
- **Layout:** Two columns on desktop, one on mobile. Keep labels visible; hints explain host or recovery constraints.
- **States:** Loading, error, disabled, and submitted feedback remain beside the related form.

### Notices and review
- **Structure:** `Notice` for status, `ErrorNotice` for failures, and `Section` for reviewable groups.
- **Behavior:** Show the cause and next step at the affected object. A preview lists the selected server content and data-preservation consequences before confirmation.

### Instance workflow
- **Structure:** `PageHeading`, a single form, an inline review summary, and durable `JobResult` feedback.
- **Behavior:** Keep the source identity visible during duplication; distinguish selected worlds from excluded data; show the resulting instance link only after registration succeeds.

### Archived instances page
- **Primary action:** Restore one selected archived instance after explicit confirmation.
- **Information priorities:** Instance identity and archive time; the verified safety backup; the per-instance restore action.
- **Required content:** Instance name and ID, archived time, retained root, safety backup ID, loading/empty/error states, and restore job feedback.
- **Left out on purpose:** Permanent purge, automatic expiry, bulk restore, and archive-count metrics.

### Operational overview
- **Primary action:** Add an instance for administrators; instance links remain ordinary navigation.
- **Information priorities:** Current service and readiness by instance; active jobs and recent notifications; latest verified backups and available panel updates.
- **Required content:** Every accessible active instance, explicit unknown/unavailable status, recent backup coverage, active job feedback, scoped notifications, and update state for administrators.
- **Data shape:** Compare instances in a compact table; show jobs and notifications in separate labelled tables.
- **Left out on purpose:** Aggregate vanity counts, unverified measurements, charts without a decision, and decorative status cards.

## Do's and Don'ts

- Put readiness, safety, source identity, and operation outcome before secondary detail.
- Keep routine actions in the page; use confirmation dialogs only for destructive or version-changing operations.
- Keep missing host capabilities explicit and actionable. Never fabricate runtime or health data.
- Preserve the existing surface, component vocabulary, and restrained state colors.
- Do not add oversized metrics, decorative game motifs, nested card grids, or a second color palette.
- Do not report an asynchronous operation as successful before the server or files reach their verified state.

## 9. Gap ledger

| ID | Screen / state | Gap | Rule | Evidence before | Fix | Proof | Status |
|---|---|---|---|---|---|---|---|
| G1 | Root / registered instances | Root redirects to the first instance, hiding cross-instance state. | FR012 operational overview | `docs/evidence/minecraft-panel-production-readiness/playwright/runtime-updates/dashboard-before-duplicate-desktop.png` | Add a scoped overview with per-instance status, jobs, backups, updates, and notifications. | Desktop/mobile overview captures and real browser assertions. | Open |
| G2 | Instance dashboard / unavailable measurements | Missing systemd accounting and RCON data render as zero values. | FR012 truthful metrics | `docs/evidence/minecraft-panel-production-readiness/playwright/runtime-updates/dashboard-before-duplicate-desktop.png` | Carry measurement availability through the API and label unavailable or stopped values. | Runtime/API tests and desktop/mobile metric assertions. | Open |
| G3 | Root / notification history | Persisted operational notifications are not visible in the panel. | FR012 diagnostics | No notifications section on the before capture. | Add a permission-scoped notification feed to the overview. | API authorization tests and overview browser assertions. | Open |
| G4 | Setup and sign-in / browser document | The document title remains `Overview` while the visible heading is setup or sign-in. | Screen title and navigation clarity | `docs/evidence/minecraft-panel-production-readiness/playwright/admin-dashboard/connectpipe-title-before.json` and its paired captures | Derive the browser title from setup, session, empty-instance, and active-route state. | Real-browser title assertions and ConnectPipe capture. | Open |
| G5 | Automation / narrow schedule table | The scheduled time, next-run date, and state badge break across lines inside their columns. | Readable data cells and responsive layout | `docs/evidence/minecraft-panel-production-readiness/playwright/admin-dashboard/automation-schedule-before-mobile.png` | Keep time, next run, and status on one line inside the horizontally scrollable region. | Fresh mobile capture and schedule browser test. | Open |
| G6 | Overview / active jobs on mobile | A short job-state badge breaks into multiple lines in the active-job table. | Readable data cells and responsive layout | `docs/evidence/minecraft-panel-production-readiness/playwright/admin-dashboard/overview-before-job-state-mobile.png` | Keep job-state badges on one line within the labelled table region. | Fresh mobile overview capture and browser regression. | Open |
