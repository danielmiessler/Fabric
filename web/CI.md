# Web CI

## Implementation plan

1. Detect changes to `web/`, the pattern descriptions JSON copied by the build,
   and the web workflow or action lockfile.
2. Run one Ubuntu web job with Node 24 and pnpm 11.25.0. Install with the
   frozen lockfile, then run the existing type check, Vitest suite and
   production build.
3. Start the built UI locally and check its HTML against the fixtures in
   `tests/fixtures/production-ui.json`. The smoke test requires no model
   credentials or running Fabric backend.
4. Run the detector for PRs and pushes to `main` and `develop`. Require the **Web checks**
   job if desired. GitHub reports the skipped job as successful when the
   detector finds no web changes. A detector failure causes the web job to
   fail. Go-only changes run only the lightweight detector in this workflow.

The Go Build and release workflows and their gates remain unchanged. Fork PRs
use `pull_request` with read-only contents permission and checkout credentials
are not persisted.

## Run locally

Install Node 24 and pnpm 11.25.0, then from the repository root run

```bash
cd web
pnpm install --frozen-lockfile
pnpm check
pnpm test --run
pnpm build
pnpm smoke
```

The frozen install uses the committed lockfile. The build copies the
shared pattern descriptions before invoking Vite. The smoke test binds
127.0.0.1:4179 and checks the rendered home and chat pages.

## Verification record

Local verification on macOS with Node 24.24.0 and pnpm 11.25.0 produced the
following wall times. These are not hosted runner timings.

| Command | Result | Local time |
| --- | --- | --- |
| `pnpm check` | Pass, 0 errors and 163 warnings | 15.84 s |
| `pnpm test --run` | Pass, 50 tests | 4.31 s |
| `pnpm build` | Pass | 20.71 s |
| `pnpm smoke` | Pass, both routes | 2.71 s |

The latest run used the installed dependencies with `npm_config_offline=true`
for check, test and build. The smoke test ran on local loopback. Earlier
installation on this macOS host required ad-hoc signing of native modules.

A temporary type error in the home page failed `pnpm check` with exit 1 and
was reverted. A disposable copy of the manifest and lockfile with a changed
`clsx` version failed the frozen install with `ERR_PNPM_OUTDATED_LOCKFILE`.
The detector was exercised in a disposable Git repository for Go-only,
web-only, mixed, shared input, workflow and lockfile changes, for both push
and PR events. Only the Go-only case returned false.

## Hosted verification

Hosted timings and branch-protection behavior require a GitHub Actions run.
After opening a PR, inspect the **Web Build** run and record the detector,
install, check, test, build and smoke durations from its job timestamps.

```bash
gh run list --workflow web.yml
gh run view RUN_ID --json jobs
```

Check a web-only PR and a mixed PR for a successful Web checks job. Check a
Go-only PR for a skipped Web checks job and no web dependency installation.
Verify the existing Go Build and release gate definitions remain unchanged.
