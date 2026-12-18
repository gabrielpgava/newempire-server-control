# Observability Review — Installer Setup and Service Logs

## Critical Workflow

One-time privileged installation and first-owner setup on a Linux host with active systemd. Operational impact is medium: the installer changes host files and starts the panel service.

## Review

- **Progress:** The shell entrypoint and pinned bootstrap identify prerequisite, download/verification, and native-installer stages. The native installer reports host preparation, verified release installation, and systemd startup.
- **Success:** `systemd enabled and started` is printed only after `systemctl enable --now new-empire-control.service` exits successfully. Final installed-release/access reporting follows successful installation.
- **Failure:** Unsupported no-systemd/Docker hosts receive a clear nonzero prerequisite error before installation. Systemd start failure gives a status/journal diagnostic and no success message. Bootstrap digest mismatch emits an explicit SHA-256 error; earlier stages stop on download or verification failure.
- **Support context:** Captured output explains why the setup code is withheld and gives the safely quoted local retrieval command. Interactive output preserves the validated code and warns against sharing it or terminal recordings.
- **Sensitive output:** No token is emitted to redirected/captured output. Progress and failure messages contain no credentials.
- **Exceptions and integrations:** Errors are propagated through existing nonzero exits. The immutable bootstrap and systemd command remain traceable; no external integration was added.
- **Audit trail/metrics:** No persistent audit trail or metrics are warranted for this one-shot host installer. Clear stage output and exit status are the operational evidence.
- **Limitations:** No live Linux/systemd host was available; mocked tests verify ordering, success/failure, and no-systemd behavior. The documented unsupported `make release-test` target still fails after its Python tests because `scripts/release` is absent; the supported `make test` passes.

## Verdict

**APPROVED WITH RESERVATIONS.** Operators can distinguish progress, verified execution, service-start success, and prerequisite/integrity/start failures without exposing the setup credential in captured logs. Reservations are the lack of live Linux/systemd validation and the repository’s separately documented unsupported release-test target.
