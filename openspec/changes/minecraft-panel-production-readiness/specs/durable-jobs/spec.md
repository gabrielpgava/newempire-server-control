# Spec Delta

## Purpose

Defines durable tracking and safe recovery for long-running administrative operations across panel restarts and browser reconnects.

## ADDED Requirements

### Requirement: Long-running operations have durable job records

The system SHALL persist each long-running operation with a unique identifier, instance association, type, state, stage, progress, timestamps, structured logs, result or error, and recovery metadata.

#### Scenario: Inspect an active operation
- **WHEN** an administrator requests the status of an active operation
- **THEN** the system returns its current state, stage, progress, instance, and relevant diagnostics

#### Scenario: Reconnect after an operation completes
- **WHEN** a browser reconnects after an operation has finished
- **THEN** the system exposes its final result and history from the durable job record

### Requirement: Conflicting mutations are serialized per instance

The system SHALL prevent incompatible jobs from mutating the same instance concurrently while allowing independent instances to continue operating.

#### Scenario: Submit a conflicting operation
- **WHEN** an incompatible mutation is requested for an instance with an active mutation
- **THEN** the system rejects or queues it with a visible reason and does not start a competing mutation

#### Scenario: Operate separate instances concurrently
- **WHEN** operations target different instances
- **THEN** a job on one instance does not prevent an otherwise permitted job on another instance

### Requirement: Interrupted jobs recover without blind replay

The system SHALL represent pending, running, completed, failed, cancelled, and recovering states, and reconcile interrupted work after a panel restart without blindly repeating destructive stages.

#### Scenario: Panel restarts during a mutating operation
- **WHEN** the panel starts with an operation recorded as running
- **THEN** it marks or reconciles the operation into a safe recovery state and records the evidence needed for a controlled continuation or rollback

#### Scenario: Panel restarts while Minecraft saving is suspended
- **WHEN** the panel restarts after an online backup issued `save-off`
- **THEN** the save-suspension state remains durable, a recovery job re-enables saving or confirms the server process stopped, and other jobs for that instance remain blocked until recovery completes

#### Scenario: Cancel at a safe boundary
- **WHEN** an administrator cancels a cancellable operation
- **THEN** the operation stops at a documented safe boundary and records its final state and recovery result
