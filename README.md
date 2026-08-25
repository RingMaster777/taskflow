# TaskFlow

A multi-tenant project management SaaS (a mini Linear/Trello): organizations
sign up, invite teammates, and manage work on a Kanban board. Currently at
**milestones 1–4 complete** — Go API (auth, multi-tenancy, projects/tasks/
comments/activity, Postgres RLS) plus the Next.js Kanban frontend
(see [Roadmap](#roadmap)).

## Stack

| Layer      | Choice                                                        |
|------------|---------------------------------------------------------------|
| API        | Go 1.25, `chi` router, `pgx/v5` (no ORM — hand-written SQL)  |
| Database   | PostgreSQL 17, `golang-migrate` for schema migrations        |
| Auth       | JWT access tokens + rotating httpOnly refresh-token cookies  |
| Realtime   | WebSocket/SSE (planned)                                      |
| Frontend   | Next.js App Router + TypeScript + Tailwind + dnd-kit (planned) |

## Quickstart

Prereqs: Go 1.25+, Node 22+, PostgreSQL 14+ running locally, `psql` on PATH.

1. **Provision the database (once, as superuser).** This creates a
   `taskflow` database and two roles — `taskflow_owner` (runs migrations,
   owns the schema) and `taskflow_app` (what the API connects as: DML only,
   subject to row-level security):

   ```powershell
   cd server
   # generate two passwords
   -join ((48..57)+(65..90)+(97..122) | Get-Random -Count 24 | % {[char]$_})

   psql -v ON_ERROR_STOP=1 -U postgres -h localhost -f scripts/db_setup.sql `
       -v owner_pw='<password 1>' -v app_pw='<password 2>'
   ```

2. **Configure.** Copy `server/.env.example` to `server/.env` and fill in the
   two role passwords and a long random `JWT_SECRET` (≥ 32 bytes).

3. **Migrate** (connects as `taskflow_owner` via `MIGRATE_DATABASE_URL`):

   ```powershell
   cd server
   go run ./cmd/api -migrate
   ```

4. **Run the API** (terminal 1 — connects as `taskflow_app`):

   ```powershell
   cd server
   go run ./cmd/api
   # taskflow api listening addr=:8080 env=dev
   ```

5. **Run the web app** (terminal 2):

   ```powershell
   cd web
   npm install   # first time only
   npm run dev
   # http://localhost:3000 — /api/* is proxied to :8080
   ```

6. **Smoke-test.** Open [server/requests.http](server/requests.http) in VS
   Code with the REST Client extension and run the 40 requests top to bottom
   — they chain signup → refresh rotation → token-reuse revocation → invites
   → RBAC → projects/tasks/comments/activity, each annotating its expected
   status.

Run the unit tests any time with `go test ./...`.

**RLS integration test** — after the database is migrated, run it with the
app-role connection string:

```powershell
cd server
$env:TASKFLOW_TEST_DATABASE_URL = (your DATABASE_URL from .env)
go test ./internal/db/ -run TestRLSTenantIsolation -v
```

It connects as `taskflow_app` and verifies at the SQL level that another
org's transaction reads zero rows, that a GUC-less connection reads zero
rows, and that a cross-org INSERT is rejected with an RLS policy violation.

## Environment variables

| Variable                | Required | Default                 | Purpose                                    |
|-------------------------|----------|-------------------------|--------------------------------------------|
| `DATABASE_URL`          | yes      | —                       | App pool; connect as `taskflow_app`        |
| `MIGRATE_DATABASE_URL`  | no       | falls back to above     | Migration runner; connect as `taskflow_owner` |
| `JWT_SECRET`            | yes      | —                       | HS256 signing key, ≥ 32 bytes              |
| `ADDR`                  | no       | `:8080`                 | Listen address                             |
| `ENV`                   | no       | `dev`                   | `prod` flips cookies to `Secure`           |
| `WEB_URL`               | no       | `http://localhost:3000` | Frontend origin for invite links           |
| `ALLOWED_ORIGINS`       | no       | localhost:3000 in dev   | CORS allow-list (credentials enabled)      |

## API

```
GET    /api/health                          liveness + DB ping
POST   /api/auth/signup                     user + initial org (owner) + tokens
POST   /api/auth/login                      email/password -> tokens
POST   /api/auth/refresh                    rotates refresh cookie, new JWT
POST   /api/auth/logout                     revokes refresh token, clears cookie
GET    /api/auth/me                         authenticated user

GET    /api/orgs                            my organizations (+ my role)
POST   /api/orgs                            create org (creator = owner)
GET    /api/orgs/{orgId}/members            org roster
POST   /api/orgs/{orgId}/invites            owner/admin — issue invite
GET    /api/orgs/{orgId}/invites            owner/admin — pending invites
POST   /api/invites/{token}/accept          accept (auth'd user, email must match)

GET    /api/orgs/{orgId}/projects           list (?archived=true to include)
POST   /api/orgs/{orgId}/projects           admin — create
PATCH  /api/orgs/{orgId}/projects/{id}      admin — name/description/archived
DELETE /api/orgs/{orgId}/projects/{id}      admin — delete (cascades tasks)

GET    /api/orgs/{orgId}/projects/{pid}/tasks   list (?status= ?assignee= ?limit= ?offset=)
POST   /api/orgs/{orgId}/projects/{pid}/tasks   member — create
GET    /api/orgs/{orgId}/tasks/{id}             single task
PATCH  /api/orgs/{orgId}/tasks/{id}             member — title/description/status/assignee_id/due_date
DELETE /api/orgs/{orgId}/tasks/{id}             member — delete

GET    /api/orgs/{orgId}/tasks/{id}/comments   comment thread
POST   /api/orgs/{orgId}/tasks/{id}/comments   member — comment

GET    /api/orgs/{orgId}/activity               audit feed (?limit= ?offset=)
```

Errors use one envelope everywhere:
`{"error": {"code": "not_found", "message": "..."}}`.

## Design decisions

### Multi-tenancy: shared schema + `org_id` + RLS

One database, one schema, an `org_id` column on every tenant-scoped table.
Schema-per-tenant and database-per-tenant were rejected: too much ops
overhead and cost at this scale, and both make cross-tenant admin/analytics
queries painful. Isolation is enforced in **two independent layers**:

1. **Application layer** — the org resolver middleware verifies membership
   for the `{orgId}` in the URL and injects `org_id` into the request
   context; every store query filters by it. A request for an org you don't
   belong to gets `404 org_not_found` (not 403 — the response shouldn't
   reveal that the org exists).
2. **Database layer** — Postgres row-level security on `projects`, `tasks`,
   `comments`, and `activity_log` (migration 000003). The `db.WithOrgTx`
   helper runs `set_config('app.current_org_id', $1, true)` at transaction
   start; the policies compare `org_id` against that GUC, so even a
   forgotten `WHERE org_id = ...` cannot leak rows across tenants —
   reads return zero rows and writes are rejected with SQLSTATE 42501.
   `internal/db/rls_integration_test.go` proves all of this against the real
   database, as the restricted app role.

**Why two database roles:** table owners (and superusers) bypass RLS. So
migrations run as `taskflow_owner` while the API connects as `taskflow_app` —
a role that owns nothing, can't DDL, and isn't `BYPPASSRLS`. The default
privileges granted in the first migration keep that role's DML rights in
sync as tables are added.

**A detail worth knowing:** the policies use
`NULLIF(current_setting('app.current_org_id', true), '')::uuid` — the naive
`current_setting('app.current_org_id')::uuid` throws when the GUC is unset,
which would turn any bug into a 500; the NULLIF form just matches zero rows.

### Auth: stateless JWT + rotating refresh tokens

- **Access token:** 15-minute HS256 JWT. Stateless and cheap to verify on
  every request; revocation is left to its short life. Parsing pins the
  algorithm (`WithValidMethods`) so `alg=none` / algorithm-confusion
  forgeries fail closed.
- **Refresh token:** opaque 256-bit random value in an httpOnly cookie
  scoped to `Path=/api/auth` with `SameSite=Lax` — JavaScript can't read it
  and it never travels with non-auth requests. Only a SHA-256 hash is
  stored, so a database dump can't mint sessions (SHA-256 over bcrypt is
  deliberate: the input is 256 bits of uniform randomness, unbrute-forceable).
- **Rotation + reuse detection:** every refresh consumes the presented token
  and issues a new one, atomically. Presenting an already-consumed token is
  treated as cookie theft: *every* session for that user is revoked and the
  client gets `401 token_reuse`. That combines with an access-token TTL of
  minutes, not hours, to keep the theft window small.
- **Password hashing:** bcrypt, cost 12 (~250 ms/hash). Login burns a dummy
  bcrypt compare for unknown emails so response timing doesn't reveal which
  accounts exist.
- **Why not localStorage for the JWT:** XSS exfiltrates it silently; an
  httpOnly cookie at least can't be read by scripts, and `Path`/`SameSite`
  trim its exposure further.

### RBAC

Three roles — `owner` > `admin` > `member` — enforced in middleware before
handlers run (`RequireRole(ctxinfo.RoleAdmin)` etc.), never only in the UI.
Role checks live in the router next to the routes they guard, so reviewing
permissions is a one-file read.

### Everything else

- **No ORM:** raw SQL against `pgx`. At this scale the queries are simple,
  and explicit SQL keeps tenant filters and index use visible in review.
- **Stores are transaction-agnostic:** each store takes a `db.DBTX`
  (satisfied by the pool or a transaction) and exposes `WithTx`, so signup
  composes user + org + membership atomically without the store knowing
  where it runs.

## Project structure

```
server/                      Go API (chi + pgx + golang-migrate)
  cmd/api/                   main: wiring, -migrate flag, graceful shutdown
  internal/config/           env + .env loading, fail-fast validation
  internal/db/               pool, migration runner, WithTx / WithOrgTx (RLS plumbing)
  internal/auth/             JWT manager, bcrypt, refresh-token store, auth handlers
  internal/middleware/       Bearer authn, org resolver (membership), RequireRole
  internal/orgs/             orgs, members, invites: stores + handlers
  internal/projects/         project CRUD + archive
  internal/tasks/            task CRUD, Kanban status, assignee/due date, filters
  internal/comments/         task comment threads
  internal/activity/         activity recording (in mutation txs) + feed
  internal/httpx/            JSON/error envelope, validation, Optional[T], pagination
  internal/ctxinfo/          request-scoped identity (user, org, role)
  internal/secrets/          random token generation
  migrations/                golang-migrate SQL (embedded in the binary)
  scripts/                   one-time db_setup.sql (roles + database)
  requests.http              REST Client smoke suite (40 chained requests)

web/                         Next.js 16 + TypeScript + Tailwind 4
  src/app/
    (auth)/                  /login, /signup
    (dashboard)/orgs/[orgId] dashboard, projects, board, members
    invite/[token]           invite acceptance
    proxy.ts                 edge route guard (Next 16's renamed middleware)
  src/features/<domain>/     api.ts + hooks.ts + components/ per domain
  src/components/            ui/ (primitives), layout/ (sidebar, topbar), shared/
  src/lib/                   api-client (refresh-on-401), token, utils
  src/types/                 API types mirroring the Go DTOs
  next.config.ts             /api/* proxy → Go service (API_URL)
```

Activity entries are written in the same transaction as the mutation they
describe (`activity.Store.Record` is called with the handler's tx), so the
audit trail can never disagree with the data. Status moves carry
`{"from": "...", "to": "..."}` metadata — that's what renders as
"Alice moved Task X to Done".

## Roadmap

- [x] **M1** Auth, orgs, memberships, invites, RBAC, RLS plumbing
- [x] **M2** Projects + tasks CRUD, Kanban statuses — RLS policies live
- [x] **M3** Comments + activity log
- [x] **M4** Next.js frontend: login, dashboard, Kanban board (dnd-kit)
- [ ] **M5** Real-time board updates (WebSocket or SSE)
- [ ] **M6** Search/filter, pagination, email invites via Resend, dark mode
- [ ] **M7** Deploy (Fly.io + Vercel), README architecture diagram

Billing (Stripe), mobile, subtasks/epics/sprints are explicitly out of
scope.
