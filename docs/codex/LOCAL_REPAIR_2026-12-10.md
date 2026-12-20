# Local repair and deployment check, 2026-12-10

## Scope and changes

- Fixed Windows-only path literals in Go configuration tests with `filepath.Join`, so the tests also run on Linux CI.
- Added the database integration test command to CI after the existing verification command.
- Updated Next.js to 16.5.1 and overrode the transitive Undici dependency to 8.14.1. Updated the lockfile and release-age exceptions accordingly. `pnpm audit` reported no known vulnerabilities after this change.
- Added `.gitattributes` to keep source files at LF on Windows and avoid a format check failure caused by checkout line endings. Source files were normalized in the worktree; the only semantic changes are those listed above.
- Prepared ignored local environment files for MariaDB, API port 8081, and web port 3290. No credentials were committed.

## Verification evidence

| Class | Result |
| --- | --- |
| STATIC VERIFICATION | Biome lint and format checks passed for 142 files; TypeScript check, Go vet, Go build, Go format check, and `git diff --check` passed. `pnpm audit` found no known vulnerabilities. |
| AUTOMATED TEST | Frontend Vitest: 27 files, 125 tests passed. Go configuration tests passed. Go storage tests fail on Windows `os.Root.Rename` with `The handle is invalid` inside the Codex filesystem sandbox; the same call fails in a minimal standalone program. The native Windows result outside the sandbox remains to be confirmed. |
| INTEGRATION TEST | MariaDB development container started by the user. Migrations reached version 13 for development and the dedicated test database. API `/healthz` returned HTTP 200. Public articles endpoint returned HTTP 200. Router integration tests reached upload flows but one multipart IMAGE request returned 500, consistent with the same filesystem rename failure. Native Windows retest is pending. |
| VISUAL REVIEW | MANUAL VERIFICATION REQUIRED. No visual comparison against the Stitch reference was completed in this repair pass. |
| MANUAL UAT | MANUAL VERIFICATION REQUIRED. Production-built web server returned HTTP 200 for `/`, `/admin/login`, and `/berita`; a human still needs to inspect pages and authenticated flows. |

## Local services and deployment gate

- Web: `http://127.0.0.1:3290/`
- API health: `http://127.0.0.1:8081/healthz`
- API public articles: `http://127.0.0.1:8081/api/v1/public/articles`
- MariaDB: Docker Compose development service on loopback port 3306.

The repository has local uncommitted changes and has not been pushed to GitHub. Deployment readiness is conditional on a native Windows storage/integration retest and manual review of the site. Production environment values, backups, and an actual staging deployment still require separate verification.
