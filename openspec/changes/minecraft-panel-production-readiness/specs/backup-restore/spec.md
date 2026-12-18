# Spec Delta

## Purpose

Defines consistent, selective, integrity-checked backups and previewed restores that preserve recoverable instance data.

## ADDED Requirements

### Requirement: Backups support explicit selection and integrity verification

The system SHALL discover configured recovery data and allow authorized users to select normalized paths, exclusions, reusable profiles, and retention while recording verifiable integrity metadata.

#### Scenario: Create a selective backup
- **WHEN** an administrator selects valid paths and exclusions or a saved profile for an instance
- **THEN** the system stores only the selected content, records the normalized selection and integrity metadata, and discovers worlds, dimensions, player persistence, and existing root recovery paths from the instance

#### Scenario: Reject unsafe backup selections
- **WHEN** a requested path escapes the instance root or resolves through an unsafe link
- **THEN** the system rejects that selection before reading or writing outside the instance boundary

#### Scenario: Inspect and verify a backup
- **WHEN** an administrator inspects a backup or requests its restore
- **THEN** the system displays its recorded contents and verifies integrity before using the data

### Requirement: Live backups coordinate mutable server data

The system SHALL use a safe save-coordination strategy or controlled stop or snapshot before copying data that can change while an instance is running.

#### Scenario: Back up mutable data from a running instance
- **WHEN** a backup includes world or player data from a running instance
- **THEN** the system coordinates a consistent save or controlled snapshot before copying

#### Scenario: Backup coordination fails or is interrupted
- **WHEN** save coordination, cancellation, restart, or copying fails
- **THEN** the system restores the prior coordination state and records whether the resulting backup is usable

### Requirement: Restores are previewed and protected by a safety point

The system SHALL preview exact selected files and replacements, create and verify a recovery copy of current data, and require a safe instance state before applying a restore.

#### Scenario: Confirm a selective restore
- **WHEN** an administrator reviews and confirms a selective restore
- **THEN** the system applies only the previewed content after the full pre-restore recovery copy and backup integrity have been verified, preserving excluded and unselected current paths

#### Scenario: Restore server properties without reverting managed credentials
- **WHEN** a selected restore includes `server.properties`
- **THEN** the system restores the reviewed settings while retaining the instance's current server/RCON ports and RCON credential

#### Scenario: Reject a restore that conflicts with another mutation
- **WHEN** a restore overlaps an incompatible update, file mutation, or other restore
- **THEN** the system prevents the conflict and preserves both source and current data

#### Scenario: Reject a stale path preview
- **WHEN** the paths that would be added, replaced, or removed change after the administrator reviews the preview
- **THEN** the system refuses the restore before taking its safety backup and requires a fresh preview and confirmation

#### Scenario: Restore fails during an applied stage
- **WHEN** a journaled restore stage fails
- **THEN** the system retains recovery evidence and an actionable continuation or rollback path without silently deleting world or player data

#### Scenario: Complete a restore without unapproved restart
- **WHEN** restored content has been applied
- **THEN** the system verifies the result and does not restart the instance until the documented administrator-controlled recovery rules permit it
