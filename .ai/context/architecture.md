# Architecture Context

## Repository and module

The project is one repository and one Go module: `github.com/gabrielpgava/newempire-server-control`. It is a modular monolith, not a set of independently deployed services.

| Path | Responsibility |
| --- | --- |
| `cmd/control/` | Go executable and application composition/entry point. |
| `internal/` | Backend packages for HTTP API, authentication, configuration, persistence, jobs, instances, backups, runtime/service integration, updates, Fabric/Java, and Modrinth. Keep domain behavior in its existing owning package. |
| `internal/database/` | SQLite persistence and embedded, numbered SQL migrations in `internal/database/migrations/`. |
| `web/` | React 19, TypeScript 7, and Vite 8 administrative UI. The built UI is embedded into the Go application through `web/embed.go`. |
| `deploy/` | Installer, deployment support, and related tests. |
| `scripts/` | Repository-local tooling and governance checks. |
| `.agents/`, `.ai/`, `intent/`, `docs/adr/` | Agent skills, project context/templates, delivery records, and architecture decisions. |

## Stack and runtime

- Backend: Go module directive `go 1.27.0`; repository toolchain pin `.go-version` is `1.27.4`.
- Frontend: React 19, TypeScript 7, Vite 8; `.node-version` pins Node `26.13.0`; dependencies are managed with npm and the committed lockfile.
- Persistence: embedded SQLite using `modernc.org/sqlite`; schema migrations are embedded and applied by `internal/database`.
- Interface: same-application HTTP/JSON API under `/api/v1`; the browser UI is served by the Go application. Go packages communicate through in-process calls and persisted jobs rather than separately deployed services.
- External product integrations include upstream Fabric/Minecraft metadata and Modrinth APIs.
- Primary deployment is Linux/systemd. Runtime control uses a dedicated panel account and privileged helpers; the web process is not intended to run as root.
- Supported game-server scope is Minecraft Java with Fabric. The panel is not a tested Minecraft Docker runtime adapter; Paper/Purpur and macOS/Windows lifecycle management are not supported claims.

## Identity and isolation

Each panel installation is one trust domain; there is no organization/tenant isolation key or cross-organization tenancy. The application has `owner`, `admin`, `operator`, and `viewer` roles, with instance-scoped authorization where applicable. Instance access boundaries still apply within an installation.

## Naming, structure, and compatibility

- Preserve the existing idiomatic Go package structure and React/TypeScript conventions.
- Prefer the existing domain package; `cmd/control` remains the composition/entry point. Do not add architectural layers or services without an approved architectural decision.
- There is no external API/client compatibility contract while the product is in evaluation. This does not permit avoidable loss of local databases, worlds, backups, or credentials; schema changes still require safe migrations.
- For cross-cutting changes, select the package that owns the behavior and update its API/UI callers and tests; there is only one deployable application module.
