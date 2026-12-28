# AGENTS.md

jotti: a free mobile point-of-sale system (mPOS) for non-profits at temporary catering events. It serves German e.V., gGmbH, gUG, foundations and their branches, and foreign non-profit associations. Typical use: club festivals, Christmas markets, concerts; 2–3 times a year, 5–50 tables, 5–30 volunteer helpers. Service staff take orders, collect payment and cancel per table in the browser of their own smartphones (BYOD). Admins manage products, tables and users. Self-hosted, mobile-first, under a proprietary source-available licence (non-commercial, usage agreement required). A server runs it with Docker Compose, a Windows PC as `jotti.exe`: one file without Docker, built from `windows/einzeldatei`.

Non-goals: `docs/produktbeschreibung.md` (product scope) and `docs/anforderungen.md` (excluded features, each with its reason).

**Compliance.** jotti is an electronic recording system under § 1 KassenSichV and needs a TSE under § 146a AO. `docs/compliance.md` holds the TSE, DSFinV-K and ELSTER details. `docs/rechtsquellen/` holds the original texts of the statutes and specs (AO, UStG, KassenSichV, GoBD, DSFinV-K, BSI TR-03153, fiskaly API). Consult them before the web.

## Rules

- Language: code, commits and agent instructions in English; UI strings, `docs/` and `.env.example` in German. Code comments may be German, with real umlauts.
- Domain terms are German in code too (Bestellung, Zahlung, Ausgabe, Stornierung, Tisch, Position); infrastructure code (auth, config, DB) is English. `docs/language.md` maps each term per layer.
- Every API endpoint is POST; the only exception is `GET /health`.
- Money is an `int` in cents, never a float.
- Kasse operations are event-sourced. The `kassenjournal` table is append-only: application code never updates or deletes a row. Database triggers block update, delete and truncate. The projection `tisch_sessions` and the CRUD entity `kassensitzungen` change in the same transaction.
- Master data (users, products, tables) is CRUD with soft deletes via `status = 'deleted'`.
- Both sides validate with schemas: `zog` in the backend, Zod in the frontend.
- The frontend has no global client-state store. Server state lives in the TanStack Query cache, the rest in React hooks and singletons.
- The frontend calls the API only through the backend classes, never through `fetch()`. Each uses the `BackendClient` interface from `frontend/src/lib/Backend.ts`.
- The backend filters, aggregates and shapes data; the frontend shows what it gets.
- Domain structs (`backend/domain/`) carry no `json` tags. Those belong on API request and response types and on event data structs.
- `backend/sqlc/dbgen/` is generated and never edited; run `make sqlc` after a query change.
- Adding a dependency or changing the Docker or reverse-proxy configuration needs my approval. A plan that names the change is that approval.
- No secrets or passwords in the code.
- In doc sweeps only `docs/leitfaden/` is protected; its cross-page duplicates are intentional. Every other Markdown file gets the delete-by-default bar. Legal texts (LICENSE, TERMS, CLA, SERVICE) are tidied, never deleted.
- Within the repo, club data (names, e-mails, messages) lives only in the gitignored `.crm/`. Maintain field feedback with the `crm` skill; `make crm` regenerates `docs/feldfeedback.md` and runs the private-data gate.

## Freeze discipline

Production instances hold data under a retention duty. Persisted data (the existing DB schema, event JSON) is never changed.

- DB schema: changes only as a new additive migration `NN_<name>.up.sql`, numbered in sequence, forward-only, no down migrations. `01_initial.up.sql` is frozen. Rules and reasons: `database/migrations/README.md`.
- Event formats: the event JSON contracts are frozen, guarded by `backend/domain/kasse/event_json_contract_test.go`. A change is a new event version (`:vN`). The only edit in place is an additive optional field omitted when empty. It needs my approval and a case in the contract test. Old events are never migrated or reinterpreted.
- Backend API: endpoints and formats may change when the frontend and the print relay follow in the same release. They ship together, so the API has no versions.

## Product conservatism

jotti stays minimal for volunteers who operate it under stress. A feature must justify the complexity it puts on the teams and on the codebase. When in doubt, leave it out.

- Warning signs of feature creep:
  - a status nothing else depends on
  - recording what paper, a shout or trust already covers
  - configurability nobody asked for
  - features built in advance
- Field feedback beats feature ideas. A feature the field exposes as ballast is a removal candidate. Precedent: the Ausgabe status, removed because nothing depended on it.
- What meets a real need (compliance, field feedback, the core workflow) is built completely.

## Start

```sh
bash scripts/setup-dev-tools.sh   # once; then put $(go env GOPATH)/bin on PATH
make init                         # .env with generated secrets
make hooks                        # pre-push: private-data gate always, make check before main
make up                           # dev stack via docker compose, frontend on http://localhost
```

`docs/README.md` says which doc answers which question.

## Gate

- `make check` per change: the repo gates plus the areas `scripts/areas` maps the change to.
- `make check-all` before landing executable code, build, CI or settings. It checks every area plus the vulnerability scans, which need the network.
- `make verify`: `check-all` plus integration tests on their own Postgres, port 5432; with the dev stack up, set `TEST_PG_PORT`.
- `make test-e2e`: the Playwright suite against `E2E_BASE_URL` or its own `docker-compose.e2e.yml` stack; CI runs it as job `e2e`. `make verify` does not run it.
- `make test-tse-live`: the live suite against fiskaly TEST. Each run creates its own TSS and disables it afterwards; the account allows five active ones.
- Before a release: a `release.yml` dry run with `-f version=vX.Y.Z` on the release commit, then `make windows-vm-test` with its `jotti.exe`. After it: roll out jotti.rocks, then `make server-vm-test`.
- jotti.rocks describes the released version. Roll it out only right after a release tag, or while the guide still matches the latest release.
- Each Go module keeps its own `check-<module>` target and never `check-%`. In CI it runs in `go-modules-ci` or in its own job. Every Compose file sets `name:`.
