# Spec Delta

## Purpose

Defines how administrators create, identify, configure, duplicate, and operate independent Minecraft instances managed by this local host installation.

## ADDED Requirements

### Requirement: Each instance has an isolated identity and configuration

The system SHALL maintain a unique identity, name, filesystem root, runtime configuration, port allocation, resource limits, and lifecycle state for each registered instance.

#### Scenario: Register an instance with valid unique settings
- **WHEN** an authorized administrator registers an instance with a unique identity, valid root, and non-conflicting ports
- **THEN** the system stores its configuration independently from every other instance

#### Scenario: Reject conflicting or invalid settings
- **WHEN** an administrator submits a duplicate identity, invalid root, conflicting port, or invalid resource value
- **THEN** the system rejects the request before changing instance data or host services

### Requirement: Authorized administrators manage instance lifecycle

The system SHALL support authorized creation, import or adoption, configuration, start, stop, restart, and recoverable archival of a local instance, with permission checks enforced by the backend. Archival SHALL stop the instance and verify a local safety backup before removing the instance from active administration. It SHALL retain the identity, service configuration, credentials, and files; permanent purge and automatic expiry are not part of this change.

#### Scenario: Operate one of multiple registered instances
- **WHEN** an authorized administrator starts, stops, restarts, or configures one instance
- **THEN** the system applies the action only to that instance and leaves other instances manageable

#### Scenario: Deny an unauthorized lifecycle action
- **WHEN** a user without permission requests a lifecycle or configuration change
- **THEN** the system denies the action without changing instance state

#### Scenario: Archive and restore an instance safely
- **WHEN** an administrator archives a stopped instance
- **THEN** the system verifies a safety backup before marking it archived, excludes it from active operations and automation, and retains its registered paths, identity, credentials, and files for restoration

#### Scenario: Reject archive when the safety backup cannot be verified
- **WHEN** an archive backup cannot be created or verified
- **THEN** the instance remains active and its files and service configuration remain unchanged

#### Scenario: Restore an archived instance
- **WHEN** an administrator restores an archived instance
- **THEN** the system verifies its retained root and archive, keeps the same identity and ports, and returns it to active administration without starting Minecraft

### Requirement: Instance duplication creates a distinct safe copy

The system SHALL track duplication as an operation, allow the administrator to review included content, and assign the copy a new identity, credentials, service identity, and conflict-free ports.

#### Scenario: Duplicate selected server content
- **WHEN** an administrator confirms a duplication preview
- **THEN** the system copies only the selected content and creates an independently configured instance

#### Scenario: Protect live process and private identity data
- **WHEN** a duplication includes world data or other server files
- **THEN** the copy excludes live process state, the source instance identity, RCON secrets, and source service identity
