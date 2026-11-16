# Local browser E2E

The browser E2E suite uses a pinned, test-only Playwright dependency and a bundled Chromium browser. From a non-root account, run:

```sh
cd web
npm ci
npm run test:e2e:install
npm run test:e2e
```

`test:e2e` type-checks the Playwright configuration and tests, copies only the application build inputs into a temporary directory, runs `make build` there, and starts the resulting embedded-UI application with a fresh temporary data directory on a loopback port. The real-server production-readiness spec exercises first-owner creation, sign-out and sign-in, and the authenticated empty-instance view, including its actionable Java-allowlist error and disabled creation control. Run that spec directly with:

```sh
npm --prefix web run test:e2e -- --project=chromium tests/e2e/production-readiness.spec.ts
```

Other browser scenarios use deterministic API fixtures to validate the rendered overview, instance measurements, scheduled-work controls and reconnect display, job feedback, duplicate review, and archive/restore interactions. Go API and scheduler tests cover the corresponding persistence, authorization, and operation contracts.

Playwright stops the application and browser after the run. The runner removes its temporary build and data directory on success, failure, or interruption. The run writes the JSON report, action log, and desktop/mobile screenshots to `docs/evidence/minecraft-panel-production-readiness/playwright/`. The archive workflow also captures wide and narrow views, verifies true mobile emulation, and checks for page-level horizontal overflow. It captures a mobile end-of-page view only when the page scrolls vertically. The test account, setup token, and password are generated for the disposable run and are not written to the report.

These browser fixtures validate the UI against controlled API responses; they are not evidence of a running Minecraft service. The real-server setup spec validates the local browser and panel API path but does not prove Linux/systemd service control or a real Minecraft lifecycle. Those require a supported disposable Linux host and are reported separately.
