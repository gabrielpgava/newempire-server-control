# Spec Delta

## Purpose

Defines authentication and instance-scoped authorization boundaries for a single local installation, including safe handling of requests, secrets, and privileged actions.

## ADDED Requirements

### Requirement: Protected actions require authenticated instance-scoped authorization

The system SHALL enforce authentication, role, and instance permissions in the backend for every protected query and mutation; the installation SHALL remain one trust domain rather than an organization-level multi-tenant service.

#### Scenario: Access an authorized instance
- **WHEN** an authenticated user requests an operation within their assigned instance permissions
- **THEN** the backend permits only the authorized operation and data

#### Scenario: Cross-instance access is attempted
- **WHEN** a user requests data or an operation for an instance outside their permissions
- **THEN** the backend denies access without disclosing that instance's protected data

### Requirement: Browser requests are protected against forgery and abuse

The system SHALL validate session, CSRF or origin protections, and configured request-rate limits at the relevant trust boundaries.

#### Scenario: Submit a forged state-changing request
- **WHEN** a browser request fails required session, CSRF, or origin validation
- **THEN** the backend rejects it before changing application or host state

#### Scenario: Exceed a configured request limit
- **WHEN** a client exceeds a configured limit for a protected operation
- **THEN** the system rejects or delays the request according to the configured policy and records a useful diagnostic

### Requirement: Secrets and privileged operations are protected

The system SHALL prevent credentials from appearing in user-facing errors and operational logs, and SHALL restrict process control and helper operations to validated actions and least privilege.

#### Scenario: An operation fails while handling secret data
- **WHEN** an operation involving passwords, tokens, cookies, RCON values, or private credentials fails
- **THEN** diagnostics identify the failure without exposing those values

#### Scenario: Request an unsupported privileged action
- **WHEN** a client requests an unapproved command or privileged helper operation
- **THEN** the system rejects it without executing an arbitrary host command
