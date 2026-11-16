# Spec Delta

## Purpose

Defines supported native host deployment and operational diagnostics for a panel that manages local Minecraft services.

## ADDED Requirements

### Requirement: Panel and Minecraft service lifecycles remain independent

The system SHALL support the documented Linux/systemd host deployment and SHALL preserve database, worlds, backups, and credentials across panel restarts and application updates without silently stopping all Minecraft services.

#### Scenario: Restart or update the panel
- **WHEN** the panel service restarts or its application files are updated
- **THEN** durable application data remains available and Minecraft service state is not silently changed

#### Scenario: Diagnose the supported deployment boundary
- **WHEN** an operator follows installation or service procedures
- **THEN** the documented support boundary identifies native Linux/systemd deployment and does not claim Coolify hosting or Docker-based Minecraft runtime management

### Requirement: Health and operation diagnostics distinguish system state

The system SHALL distinguish panel health from instance health and provide correlated operation diagnostics without exposing secrets or fabricating unavailable measurements.

#### Scenario: Check panel and instance health
- **WHEN** an administrator requests health information
- **THEN** panel health and each instance's reported health are separately identified

#### Scenario: Diagnose an operation
- **WHEN** an administrator inspects an operation log
- **THEN** entries identify the instance, action, stage, and recovery state while sensitive values remain redacted

### Requirement: Operational documentation matches supported behavior

The system SHALL document installation, upgrades, backup and restore, API and job behavior, troubleshooting, and recovery procedures in English, including unsupported and unverified boundaries.

#### Scenario: Follow a documented recovery procedure
- **WHEN** an operator follows the supported installation, update, restore, diagnostic, or recovery procedure
- **THEN** the instructions describe the actual product behavior and identify required host capabilities and safety steps

#### Scenario: Review support claims
- **WHEN** an operator reads project deployment or architecture documentation
- **THEN** claims match verified native-host support and do not imply unsupported operating systems, server providers, or deployment modes
