# Spec Delta

## Purpose

Defines safe discovery, compatibility review, installation, update, disablement, and removal of server-side Modrinth projects.

## ADDED Requirements

### Requirement: Modrinth projects are reviewed for target compatibility

The system SHALL allow administrators to search and inspect server-side projects, select a Minecraft and Fabric target, and identify compatible versions and mandatory dependencies before changes are applied.

#### Scenario: Review a compatible project version
- **WHEN** an administrator selects a project and target Minecraft and Fabric versions
- **THEN** the system presents compatible versions and required dependencies for review

#### Scenario: Reject an incompatible selection
- **WHEN** the selected version does not support the instance target
- **THEN** the system blocks installation and explains the compatibility failure

### Requirement: Mod downloads are validated before use

The system SHALL validate the permitted download source and verify each downloaded file against the cryptographic hash advertised by the selected project version before staging or applying it.

#### Scenario: Verify a downloaded mod
- **WHEN** a mod file is downloaded for an approved plan
- **THEN** the system accepts it for staging only after source and advertised hash validation succeed

#### Scenario: Reject a failed download verification
- **WHEN** the source is untrusted or the downloaded file fails its advertised hash check
- **THEN** the system rejects the file and leaves the installed mod set unchanged

### Requirement: Managed and manually changed mods are protected

The system SHALL distinguish managed, pinned, unmanaged, and locally changed mod files and SHALL NOT overwrite an unmanaged, pinned, or locally changed file without explicit administrator review.

#### Scenario: Update a managed unchanged mod
- **WHEN** an administrator approves an update for a managed and unchanged mod
- **THEN** the system applies the reviewed version and records the change

#### Scenario: Preserve an unmanaged or locally changed mod
- **WHEN** an update plan encounters an unmanaged, pinned, or locally changed JAR
- **THEN** the system preserves it and requests explicit review before replacement

#### Scenario: Recover a failed mod change
- **WHEN** applying an approved mod change fails
- **THEN** the system restores the prior known files or records a recovery state requiring safe intervention
