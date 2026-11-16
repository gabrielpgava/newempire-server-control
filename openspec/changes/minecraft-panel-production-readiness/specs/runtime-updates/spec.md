# Spec Delta

## Purpose

Defines reviewable and recoverable updates to Minecraft, Fabric, and Java runtimes for locally managed instances.

## ADDED Requirements

### Requirement: Update plans expose compatibility and impact

The system SHALL present available target versions, runtime requirements, affected managed mods, incompatible selections, and the planned file changes before an administrator approves an update.

#### Scenario: Review a runtime update
- **WHEN** an administrator requests an update plan for an instance
- **THEN** the system displays target requirements, mod compatibility findings, and affected files before any replacement

#### Scenario: Distinguish loader and mod compatibility
- **WHEN** a Fabric Loader version is selected
- **THEN** the system evaluates each managed mod independently rather than treating the loader upgrade as proof of mod compatibility

### Requirement: Runtime updates stage and verify files before replacement

The system SHALL create a recoverable safety point and stage and verify update files before replacing the active runtime, while preserving configuration, worlds, and player data.

#### Scenario: Apply an approved update
- **WHEN** an administrator approves a valid update plan
- **THEN** the system stages and verifies the planned files before applying them and preserves instance data outside the approved change set

#### Scenario: Staging or verification fails
- **WHEN** an update download or staged-file verification fails
- **THEN** the system leaves the active runtime unchanged and records an actionable job failure

### Requirement: Update success requires verified startup

The system SHALL report an update as successful only after the target instance starts and its resulting state and logs satisfy the documented verification criteria.

#### Scenario: Updated server starts successfully
- **WHEN** the updated instance starts and passes verification
- **THEN** the system records verified success and the resulting runtime version

#### Scenario: Updated server fails to start
- **WHEN** startup fails after runtime replacement
- **THEN** the system records a recovery state, preserves the prior runtime and instance data, and exposes the documented rollback or intervention path

#### Scenario: Downloads finish without a verified start
- **WHEN** all update files download or replacement completes but startup verification has not passed
- **THEN** the system does not report the update as successful
