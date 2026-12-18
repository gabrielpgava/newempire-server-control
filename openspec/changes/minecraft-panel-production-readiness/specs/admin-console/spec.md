# Spec Delta

## Purpose

Defines the administrative interface for monitoring instances, performing supported workflows, and managing explicit operational policies.

## ADDED Requirements

### Requirement: The dashboard reports current operational state

The system SHALL show registered, online, and offline instances, active jobs, recent backups, available updates, and relevant alerts, and SHALL label unavailable measurements instead of fabricating values.

#### Scenario: Open the operational dashboard
- **WHEN** an authorized user opens the dashboard
- **THEN** it presents current instance and operation state and labels unavailable CPU, memory, storage, uptime, or player measurements

#### Scenario: A monitored value is unavailable
- **WHEN** the host or runtime cannot provide a reliable measurement
- **THEN** the interface marks that value unavailable rather than displaying a fabricated number

### Requirement: Administrative workflows provide truthful operation feedback

The system SHALL expose supported lifecycle, console, player, mod, version, backup, file, settings, automation, health, and job workflows with useful loading, error, compatibility, success, and destructive-confirmation states.

#### Scenario: Follow a long-running operation
- **WHEN** a user starts a supported asynchronous operation
- **THEN** the interface shows its actual persisted progress and final outcome with access to diagnostics

#### Scenario: Review a destructive action
- **WHEN** a user requests a destructive or version-changing operation
- **THEN** the interface presents the affected instance and reviewed impact before confirmation

#### Scenario: View controls with limited permissions
- **WHEN** an operator or viewer opens an administrative workflow
- **THEN** available controls reflect permissions and the backend remains authoritative for each action

### Requirement: Administrative schedules are explicit and durable

The system SHALL persist backup, restart, update-check, notification, and retention policies across panel restarts, create traceable jobs for scheduled work, and keep update checking, downloading, and installation separate unless an owner explicitly enables automation.

#### Scenario: Execute a persisted schedule
- **WHEN** a configured schedule becomes due
- **THEN** the system creates a traceable job and records its outcome and any notification failure

#### Scenario: Restart the panel with schedules configured
- **WHEN** the panel restarts
- **THEN** configured schedules remain available and do not silently trigger unapproved update installation

#### Scenario: Apply retention under storage pressure
- **WHEN** retention or storage limits require cleanup
- **THEN** the system does not silently remove the last verified recoverable data

### Requirement: Critical administrative workflows work on desktop and mobile

The system SHALL present critical controls and status accessibly at supported desktop and mobile viewport sizes, including usable keyboard focus, labels, semantic state, and confirmations.

#### Scenario: Use a critical workflow on a narrow viewport
- **WHEN** an administrator opens a critical workflow on a mobile viewport
- **THEN** its required controls remain visible, usable, and free from blocking overlap or horizontal overflow
