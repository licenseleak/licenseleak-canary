# licenseleak-canary

This is the **production canary repo** for the LicenseLeak nightly heartbeat.

It is intentionally non-compliant: a repo declared MIT at the root that
vendors AGPL-3.0 source from upstream Grafana. The nightly heartbeat
(`scripts/prod-heartbeat.mjs` in the main LicenseLeak repo) scans this
project against the live LicenseLeak production deployment and asserts
the seeded findings are still detected end-to-end.

If the heartbeat starts failing, do NOT "fix" the license headers below
— that is the test fixture. Investigate the scanner instead.

## What's seeded

| File                              | Source                                                                  | Signal                                                                                          |
| --------------------------------- | ----------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| `src/internal/dashboard.go`       | `grafana/grafana@main:pkg/api/dashboard.go` (AGPL-3.0, no file header)  | Snippet match against the seed corpus (`auto-grafana-dashboard-0`, `auto-grafana-dashboard-1`). |
| `src/internal/agpl_helper.go`     | Adapted from the same file, with explicit `SPDX-License-Identifier`     | Per-file license header detection (independent of the snippet path).                            |

**Why `src/internal/` and not `src/vendor/`:** the LicenseLeak scanner
hard-skips any directory literally named `vendor/` (industry-standard
exclusion for Go module deps, PHP composer deps, etc.). Files there
would never be scanned. Same applies to `node_modules/`, `dist/`,
`build/`, `target/`, `__pycache__/`, `.next/`, `.nuxt/`, `.turbo/`,
`venv/`, `.venv/`. **Do not rename `src/internal/` to any of those.**

Two independent detection paths means a regression in either the snippet
matcher OR the per-file license detector trips the heartbeat.

## Expected scan result

When the canary repo is scanned by LicenseLeak the verdict should be:

- **At least 1 critical finding** — the AGPL-3.0 vendored code inside an MIT-declared
  package is a license-conflict critical.
- The exact `criticalCount` is the value you set the
  `PROD_HEARTBEAT_EXPECTED_CRITICAL` GitHub Actions secret to.

## Calibrating the heartbeat

1. Push this repo to `github.com/licenseleak/licenseleak-canary` (public).
2. From the LicenseLeak dashboard, scan the repo URL once.
3. Note the resulting `criticalCount` and `criticalCount + highCount` total.
4. In the main LicenseLeak repo on GitHub: **Settings → Secrets and variables
   → Actions**, set:
   - `PROD_HEARTBEAT_REPO` = `https://github.com/licenseleak/licenseleak-canary`
   - `PROD_HEARTBEAT_EXPECTED_CRITICAL` = the critical count from step 3
   - `PROD_HEARTBEAT_MIN_FINDINGS` = the critical+high total from step 3
5. The next nightly heartbeat run will assert against these numbers exactly.

## Do NOT

- Add `.gitignore` entries that hide `src/internal/`.
- Fix the license headers — they are the fixture.
- Make this repo private (the heartbeat scans it as an unauthenticated public repo).
- Delete files from `src/internal/` without first updating the
  `PROD_HEARTBEAT_EXPECTED_CRITICAL` secret to match the new finding count.
- Rename `src/internal/` to `vendor/`, `node_modules/`, `dist/`, `build/`,
  `target/`, `__pycache__/`, `.next/`, `.nuxt/`, `.turbo/`, `venv/`, or
  `.venv/` — the scanner skips all of those by convention.
