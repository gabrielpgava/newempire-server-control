# Spec Delta

## Purpose

Defines bounded file, upload, and archive operations for each instance, with explicit impact review and recovery for destructive changes.

## ADDED Requirements

### Requirement: File operations remain inside the authorized instance root

The system SHALL support authorized browsing, upload, download, rename, move, delete, and supported text editing while rejecting traversal, unsafe links, archive bombs, collisions, and cross-instance access.

#### Scenario: Request a valid file operation
- **WHEN** an authorized user operates on a path inside the selected instance root
- **THEN** the system performs the requested operation within that root

#### Scenario: Request an unsafe or cross-instance path
- **WHEN** a path traverses outside the root, follows an unsafe link, or targets another instance
- **THEN** the system rejects the operation before exposing or changing the target

#### Scenario: Extract an unsafe archive
- **WHEN** an archive contains traversal entries, unsafe links, excessive expansion, or a conflicting target
- **THEN** the system rejects the archive without writing outside the authorized root or leaving a partial unsafe extraction

### Requirement: Uploads can resume without corrupting existing content

The system SHALL support resuming an interrupted upload only from a verified offset and SHALL prevent duplicate, truncated, or cross-instance writes.

#### Scenario: Resume an interrupted upload
- **WHEN** an authorized user resumes an upload with a verified offset for the same instance and target
- **THEN** the system continues from that offset without duplicating or truncating existing content

#### Scenario: Resume with an invalid offset or target
- **WHEN** the offset or instance-scoped target does not match the stored upload state
- **THEN** the system rejects the resume and leaves the target unchanged

### Requirement: Destructive file changes are reviewed and state-aware

The system SHALL preview exact affected targets for destructive changes, preserve required recovery copies, and check the instance state at the backend before mutating protected data.

#### Scenario: Confirm an overwrite or deletion
- **WHEN** an administrator reviews and confirms a destructive file operation
- **THEN** the system applies only the previewed targets and retains the required recovery information

#### Scenario: Mutate protected data while the instance is online
- **WHEN** a file operation would mutate data that requires a stopped instance
- **THEN** the backend blocks it until the required safe state is reached
