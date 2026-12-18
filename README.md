# New Empire Server Control

A self-hosted control panel for headless Minecraft Java/Fabric servers. It uses Go, an embedded React interface, and SQLite. Linux with systemd is the primary runtime.

**Evaluation-stage software.** The first signed stable release ([v0.1.0](https://github.com/gabrielpgava/newempire-server-control/releases/tag/v0.1.0), Linux amd64/arm64) is published, but a signed release or passing local checks is not proof of a verified host deployment. Test with disposable data before trusting valuable worlds.

See [PRODUCTION_READINESS.md](PRODUCTION_READINESS.md) and [docs/acceptance.md](docs/acceptance.md) for current evidence, tested boundaries, and unresolved production blockers.

## Install on Linux

Requires a supported Linux/systemd host and compatible Java. The installer selects the latest signed stable release; if none is available, it stops rather than installing an unsigned build.

```sh
curl -fsSL https://raw.githubusercontent.com/gabrielpgava/newempire-server-control/main/install.sh | bash
```

This runs the official installer script and requests `sudo`. Review `install.sh` first if you do not trust that bootstrap: later checksum and signature checks cannot authenticate a malicious replacement of the initial script.

The panel listens on `127.0.0.1:8080` by default and rejects non-loopback listener addresses because its HTTP server does not terminate TLS. Use an SSH tunnel or a same-host HTTPS reverse proxy for remote access. Installation does not start Minecraft. Complete the first-owner setup using the code shown by the installer in an interactive terminal. See the [operator runbook](docs/operator-runbook.md) for health checks, service logs, and recovery guidance.

## Features

- Owner setup, authenticated sessions, roles, and separate server instances.
- Server lifecycle controls, logs, console, and durable jobs.
- File imports, uploads, backups, restore previews, and recovery tools.
- Fabric/Java compatibility, Modrinth mod management, schedules, and signed panel updates.

These describe implemented source areas, not complete host-level acceptance. There is no tested Docker server-runtime adapter or Paper/Purpur plugin provider.

## Run from source

Use the Go and Node.js versions selected by `.go-version` and `.node-version`. From a non-root account, run:

```sh
make local
```

This installs frontend dependencies, builds the embedded UI, and starts the panel with local test data under `data/local`. Open <http://127.0.0.1:8080>. On first start, read the setup token locally as the panel account:

```sh
cat data/local/setup-token
```

This starts the panel only; it does not install Java or configure the privileged systemd integration required for Minecraft lifecycle controls. macOS and Windows are not supported for those controls.

## Development

Run the local regression suite, production build, and security scan with `make test`, `make build`, and `make security`. Read [AGENTS.md](AGENTS.md) before contributing.

## License

Source-available under [PolyForm Shield 1.0.0](LICENSE); this is not an OSI-approved open-source license. Minecraft, Fabric, Modrinth, and other upstream projects have their own terms, including Minecraft's separate EULA.
