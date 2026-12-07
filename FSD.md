# FSD — Time Tracker

## 1. Overview dan Scope

Rancangan implementasi PRD `PRD.md` (versi yang disetujui, tanpa nomor versi). Aplikasi single-user untuk pencatatan waktu per proyek: timer, input manual, daftar entri, dashboard, laporan mingguan dan ekspor CSV. UI berbahasa Indonesia dan responsif untuk desktop/tablet/mobile. Frontend React + Vite + TypeScript, backend Go chi/pgx/golang-migrate, PostgreSQL. Satu repo `backend/` dan `frontend/`.

Must: FR-001, FR-002, FR-003, FR-004, FR-007, NFR-001, NFR-003, NFR-004. Should: FR-005, FR-006; tetap termasuk scope karena user meminta layar Laporan dan CSV. FR-008/009/010 Could tidak masuk rilis awal. Tidak ada pendaftaran, multi-user, billing, invoice, atau native mobile.

## 2. Design Decisions

- Go backend JSON REST API, chi router, pgx PostgreSQL driver, golang-migrate SQL migrations; `database/sql` tidak diperlukan. Layer handler → service → repository, dengan DTO API terpisah dari domain model. Handler hanya parse/authenticate/validate request shape/map response; aturan bisnis ada di service.
- React SPA: Vite + TypeScript, static output deployable ke Vercel. API URL compile-time env `VITE_API_BASE_URL`; backend riêng instance/private deployment. Vercel host frontend, bukan API/database.
- PostgreSQL port host 5437 theo constraint PRD. Compose publish backend port hanya `127.0.0.1`; database cũng không expose public interface. Production reverse proxy/TLS cần thiết nếu truy cập qua mạng.
- Một timer hoạt động tối đa cho user tungle, enforced by PostgreSQL partial unique index. Timer start persisted immediately; elapsed display derived from server start timestamp, tránh mất tiến độ khi browser reload.
- Single-user auth là password-configured, session cookie opaque lưu DB hash, không dùng JWT/localStorage. Không có user registration. Phương án đơn giản hơn là Basic Auth bị loại vì gửi thông tin xác thực mỗi request, khó logout/session revoke.
- Archive-only project, không hard-delete. CSV filename `timetracker-export-[date].csv`. Ngày trong tên file dùng ngày UTC hiện tại `YYYY-MM-DD` (low-impact assumption).
- Durasi disimpan sebagai integer seconds, timestamp PostgreSQL `timestamptz`, reporting day/week theo timezone cấu hình IANA. Alternative menyimpan decimal hours ditolak vì pembulatan.

## 3. Architecture

```text
Browser (React SPA, Vercel static)
  | HTTPS JSON /api/v1; HttpOnly session cookie
  v
Reverse proxy / private deployment
  | Docker Compose: backend 127.0.0.1 bind
  v
Go chi HTTP -> middleware (request ID, auth, centralized errors)
               -> handlers/DTO -> services/domain rules -> repositories/pgx
                                                          -> PostgreSQL
```

- `handler`: endpoint, JSON DTO, status mapping; no business rules.
- `service`: authorization context, validations, project archive constraints, timer state transitions, report aggregation and export query policy.
- `repository`: parameterized SQL, transactions, rows-to-domain mapping.
- `domain`: Project, TimeEntry, ActiveTimer, Session; no transport types.
- Migrations run as explicit deployment step/one-shot migration command before backend rollout; app startup must fail fast on incompatible schema. Never auto-reset DB.
- `GET /healthz` liveness endpoint; no secrets or DB details. Optional readiness behavior must not replace required liveness.

## 4. Project Structure

```text
/backend/
  cmd/api/main.go
  internal/config/
  internal/http/{router,middleware,handler,dto}/
  internal/domain/
  internal/service/
  internal/repository/postgres/
  internal/platform/{auth,clock,errors}/
  migrations/000001_initial.up.sql
  migrations/000001_initial.down.sql
  Dockerfile
a  go.mod, go.sum, tests colocated with packages
/frontend/
  src/{api,components,pages,features,types}/
  src/pages/{Login,Dashboard,Timer,Entries,Projects,Reports}.tsx
  src/{App.tsx,main.tsx}
  index.html, package.json, package-lock.json, vite.config.ts, tsconfig*.json
  vercel.json (SPA rewrite)
docker-compose.yml
.env.example
README.md
```

Typo-like file `a` above is not a file: intended backend root files are `go.mod`, `go.sum`, `Dockerfile`. Do not create `backend/a`.

## 5. Data Model

All primary IDs UUID generated server-side. DB timestamps UTC; JSON RFC3339 UTC. Foreign keys restrict unsafe deletes.

### `projects`
- `id uuid primary key`
- `name text not null`, trimmed, 1–120 Unicode characters
- `description text null`, max 2000 chars
- `archived_at timestamptz null`
- `created_at`, `updated_at timestamptz not null`
- Index `(archived_at, name)`; archived project can appear for historical entries but not new timer/manual entry selection.

### `time_entries`
- `id uuid primary key`
- `project_id uuid not null references projects(id) on delete restrict`
- `started_at timestamptz not null`, `ended_at timestamptz not null`, `duration_seconds integer not null check > 0`
- `note text null`, max 2000 chars
- `source text not null check in ('timer','manual')`
- `created_at`, `updated_at timestamptz not null`
- Index `(started_at desc, id)` and `(project_id, started_at desc)`.
- `duration_seconds = floor(epoch(ended_at-started_at))`, strictly positive. Reporting attributes entry to local date of `started_at`; duration remains exact elapsed seconds, including midnight crossings.

### `active_timers`
- `id uuid primary key`, `project_id uuid not null references projects(id) on delete restrict`
- `started_at timestamptz not null`, `created_at timestamptz not null`
- Partial unique index on constant/singleton key or equivalent single-row invariant: at most one active timer total. Since app has one configured identity, no user_id needed.

### `sessions`
- `id uuid primary key`, `token_hash bytea unique not null`, `created_at timestamptz not null`, `expires_at timestamptz not null`, `last_seen_at timestamptz not null`
- Store SHA-256 digest of cryptographically random opaque token; raw token only delivered once in cookie. Expired sessions rejected and periodically removable.

Initial migration creates tables, checks, indexes. Down migration drops in reverse dependency order; never automatically execute in deployment. No seed/default password stored in DB; configured credential verified with constant-time comparison and password hash algorithm/configuration specified at deploy time. Block if bootstrap credential and password-hash strategy are not defined (see assumptions).

## 6. Interfaces

Base `/api/v1`; JSON UTF-8. Authenticated endpoints require session cookie. UUIDs canonical. Unknown JSON fields rejected; request body max 1 MiB. Pagination defaults `limit=50`, max 100, cursor opaque; deterministic order by timestamp then ID. Date filters inclusive `from`, exclusive `to`, format `YYYY-MM-DD`; require `from < to`, max range 366 days (assumption).

### Authentication
- `POST /auth/login` body `{ "password": string }` → `200 { "authenticated": true }`, set `__Host-tt_session` cookie: Secure, HttpOnly, SameSite=Strict, Path=/, no Domain; expiry 12 hours idle/24 hours absolute (chosen defaults). Invalid login `401` generic response; rate limit by IP and global account key.
- `POST /auth/logout` → `204`, revoke session and clear cookie.
- `GET /auth/session` → `200 { "authenticated": true }`; unauthenticated `401`.

### Projects
- `GET /projects?includeArchived=false` → `{items:[Project]}`. Project `{id,name,description,archivedAt,createdAt,updatedAt}`.
- `POST /projects` body `{name,description?}` → `201 Project`; duplicate name allowed (no PRD uniqueness constraint).
- `PATCH /projects/{id}` body `{name?,description?}` → `200 Project`; empty patch invalid.
- `POST /projects/{id}/archive` → `200 Project`; idempotent. Active timer on project must be stopped first (`409 TIMER_ACTIVE`). Archived project cannot start timer or receive new manual entries.

### Timer
- `GET /timer` → `200 {active:null | {id,projectId,startedAt,serverNow}}`.
- `POST /timer/start` body `{projectId}` → `201 active timer`; active timer exists `409 TIMER_ALREADY_RUNNING`; archived/missing project `404 PROJECT_NOT_FOUND` / `409 PROJECT_ARCHIVED`.
- `POST /timer/stop` body `{}` → `201 TimeEntry`; no active timer `409 TIMER_NOT_RUNNING`. Atomic transaction locks active timer, computes positive elapsed seconds from DB/server clock, inserts entry, removes timer. If elapsed < 1 second, return `422 TIMER_TOO_SHORT`, keep timer active for retry. Stop idempotency via optional `Idempotency-Key` UUID: same key/result returns same entry; conflicting request `409 IDEMPOTENCY_CONFLICT`.

### Entries
- `GET /entries?from=&to=&projectId=&limit=&cursor=` → `{items:[Entry],nextCursor}`. Entry `{id,projectId,projectName,startedAt,endedAt,durationSeconds,source,note,createdAt,updatedAt}`. Filter project/date; include archived projects' historical entries.
- `POST /entries` body `{projectId,startedAt,endedAt,note?}` → `201 Entry`; derive duration, reject end <= start, reject archived project, overlapping active timer interval if end > timer start (`409 TIMER_OVERLAP`).
- `PATCH /entries/{id}` body `{projectId?,startedAt?,endedAt?,note?}` → `200 Entry`; validate merged full record and derive duration. Reject overlap with current timer. No delete endpoint requested.

### Reports, CSV, health
- `GET /reports/weekly?weekStart=YYYY-MM-DD&timezone=Area/City` → `{weekStart,timezone,weeks:[{date,totalSeconds,projects:[{projectId,projectName,totalSeconds}]}]}`. One requested week (7 local calendar days, Monday start); include zero-value days for chart, omit zero project series. `weekStart` must be Monday. Query aggregates overlap duration by local day, splitting entries at midnight in selected timezone; timer not stopped is excluded. P95 target <2s for normal dataset (benchmark dataset must be established).
- `GET /entries/export.csv?from=&to=&projectId=` → `200 text/csv; charset=utf-8`, `Content-Disposition: attachment; filename="timetracker-export-YYYY-MM-DD.csv"`. Same filters as list; without filters exports all. Header columns exactly `Tanggal,Proyek,Durasi,Tag/Catatan` per PRD summary; date local `YYYY-MM-DD`, project name, duration formatted `HH:MM:SS`, note (tag unsupported/blank). Formula-safe values: prefix apostrophe for cells beginning `=`, `+`, `-`, `@`, tab, CR. Quote/escape per RFC 4180; UTF-8, CRLF. Stable sort start timestamp ascending then ID. CSV streams bounded batches.
- `GET /healthz` → `200 {status:"ok"}` unauthenticated; no internal details.

### Common errors
`{ "error": { "code": "VALIDATION_ERROR", "message": "Permintaan tidak valid.", "fields": [{"field":"name","code":"required"}], "requestId":"..." } }`
HTTP: `400` malformed/invalid syntax; `401` unauthenticated; `403` forbidden (not expected for single identity); `404` missing resource; `409` state conflict; `422` semantically invalid field/business rule; `429` throttled; `500` unexpected; `503` DB unavailable. Generic safe Indonesian message; never expose SQL/stack. Error shape stable.

## 7. Behavior dan Business Rules

- Login page protects all application routes. Session cookie automatically sent same-origin; Vercel/API cross-origin deployments require explicit allowed origin and credentials policy, not wildcard.
- Dashboard shows current week summary and recent entries, plus active timer elapsed display. Dashboard aggregates use same report rules.
- Timer start writes server timestamp immediately, client elapsed is display only; server is authority. Refresh/reconnect reloads active timer. Two simultaneous starts serialize via DB invariant; loser gets conflict. Two simultaneous stops yield one entry; second sees no active timer, or same entry only with matching idempotency key.
- Stop-and-save transaction prevents timer loss between entry creation and active state removal. DB failure rolls back and timer remains active. Browser offline does not queue start/stop; user sees retry-safe error and timer state refreshes after reconnection.
- Manual form accepts start/end timestamps and project, calculates duration server-side. UI can present duration/date; if PRD wording means duration-only input without times, product definition ambiguous; default interpretation is entered duration represented as `startedAt` + `endedAt`, with selected date and duration. Start time defaults to local now minus duration; user may edit start time (assumption).
- Archive changes project availability but preserves all linked entries. No permanent delete, aligning PRD default.
- Reports use configured timezone default `APP_TIMEZONE`; client may request valid IANA timezone. DST days can be 23/25 hours; aggregate actual overlap seconds, not fixed 24-hour assumptions.
- Export filters exactly match list/report date/project filters; all means all entries, including archived-project history. Could tags omitted; CSV Tag/Catatan contains note only.

## 8. Error Handling dan Logging

- Central middleware assigns request ID, recovers panic, maps typed service errors to common JSON, logs unexpected errors. Do not duplicate error envelope in handlers.
- Repository maps PostgreSQL unique/FK/check violations to typed conflict/validation errors; no raw DB messages to client. Transactions rollback on any failure.
- Retry only transient connection errors for safe read operations with bounded backoff. Do not automatically retry writes unless idempotency is used. No retry loop on startup migration.
- Structured logs: timestamp, level, request ID, route template, status, latency, error code. Never log passwords, cookies, session token/hash, request body, CSV content, or note text. Avoid project names in operational logs. Redact auth headers.

## 9. Security dan Privacy

- TLS mandatory for remote access; Compose loopback binding alone is not internet security. Production reverse proxy terminates TLS, forwards only trusted headers.
- Password supplied only by deployment secret/env, no registration/default credential. Use Argon2id (parameter choice documented/benchmark-controlled) or bcrypt if chosen consistently; constant-time verifier. PRD does not specify algorithm or bootstrap mechanism; deployment assumption below.
- Session token CSPRNG >= 256 bits; DB stores SHA-256 token digest; Secure/HttpOnly/SameSite=Strict cookie, bounded lifetime, revoke on logout. Rotate session after login. CSRF mitigated via SameSite Strict and Origin/Referer checks on state-changing methods; reject cross-origin mutations.
- Rate-limit login and cap request/body size. Parameterized queries only; escape CSV formulas; validate IDs, dates, timezone, lengths, enums. CORS allow exact configured frontend origin only.
- Compose backend published as `127.0.0.1:${API_PORT}:8080`; PostgreSQL internal network only, host port 5437 bound loopback if local access required. Persist DB named volume; backup/restore documented, no destructive migration without explicit approval.
- Multi-stage Dockerfile: Go builder compiles static binary; final minimal distroless/scratch-compatible image, non-root UID, CA certificates if outbound TLS ever needed, read-only filesystem where feasible. No Go runtime or server package installation in final image. Pin base image by supported tag/digest per maintenance policy.

## 10. Configuration dan Environment

Backend env names only: `HTTP_ADDR`, `DATABASE_URL`, `APP_TIMEZONE`, `SESSION_COOKIE_SECURE`, `SESSION_IDLE_TIMEOUT`, `SESSION_ABSOLUTE_TIMEOUT`, `LOGIN_PASSWORD_HASH`, `LOGIN_RATE_LIMIT`, `CORS_ALLOWED_ORIGIN`, `LOG_LEVEL`, `API_PORT`. Secrets injected by deployment, never committed. PostgreSQL Compose default host port `5437`; internal service DNS/port 5432. `DATABASE_URL` must use TLS in remote deployment.

Frontend: `VITE_API_BASE_URL` (public URL only; no secrets). Vercel SPA rewrite routes unknown frontend paths to `index.html`; API paths must not be rewritten to SPA. Dependencies: Go stdlib + chi, pgx, golang-migrate; npm React, React DOM, TypeScript, Vite, chart library only if needed. Exact versions pinned in manifests/lockfiles at implementation; verify supported versions during build, do not assume versions here.

Docker Compose services `db`, `migrate` (one-shot), `backend`; backend depends on successful migration, healthcheck `/healthz`; persistent PostgreSQL volume. Do not publish DB to public interface. Static frontend deploy to Vercel independently; configure API origin and CORS/credentials. Backend private-instance assumption must be reconciled with Vercel reachability: Vercel browser needs reachable HTTPS API, not loopback-only remote access.

## 11. Test Strategy

- Required checks: backend `go test ./...`; frontend `npm run build`.
- Unit service tests: project validation/archive; timer state, elapsed rounding, <1 sec, concurrent transition outcomes; manual interval and overlap; date range/timezone/DST aggregation; CSV escaping/formula mitigation; error mapping.
- Repository integration tests against PostgreSQL: migrations up/down on disposable DB, constraints, transactions, simultaneous start uniqueness, concurrent stop one-entry guarantee, pagination/filter, aggregate split across midnight. Do not mock SQL behavior for these cases.
- HTTP tests: auth boundaries, DTO validation/unknown field rejection, status/error envelope, cookie flags, CSRF/CORS, request ID, health response.
- Frontend tests (if test runner adopted): route/login, responsive layouts, Indonesian labels, timer refresh/recovery, form validation, filters, CSV download. Build check remains mandatory; add tests with smallest compatible setup, no production-only framework assumption.
- E2E acceptance: login → create project → start/refresh/stop → verify one persisted entry; manual create/edit/filter; archive project and ensure unavailable for new work but historical entry remains; weekly report totals; CSV filename/header/data and formula safety; mobile/tablet/desktop smoke. Performance test report endpoint with documented dataset and assert <2s target.
- Test data includes empty DB, archived project, entries crossing midnight and DST, zero/short duration, Unicode and CSV formula strings, concurrent requests, expired session.

## 12. Implementation Order

1. Initialize repo layout, pinned Go/npm dependencies, env example, Compose topology and multi-stage backend image.
2. Add SQL migration and PostgreSQL repository; verify migration and constraints.
3. Add domain/services and service/integration tests, especially timer transaction/concurrency.
4. Add chi middleware, centralized errors, auth/session and `/healthz`; HTTP tests.
5. Implement project and entry APIs; backend tests.
6. Implement timer, reporting, CSV APIs and acceptance tests.
7. Build React shell/login and API client; Dashboard, Timer, Entries, Projects, Reports responsive Indonesian screens.
8. Verify frontend build, end-to-end acceptance, Compose local deployment, Vercel static routing/API connectivity, backup/restore runbook.

## 13. Traceability Matrix

| PRD ID | Design sections | Planned tests |
|---|---|---|
| FR-001 | 5, 6 Projects, 7 | create/edit/archive; archived project rejection; history preserved |
| FR-002 | 5, 6 Timer, 7 | start elapsed, stop persists; concurrent start/stop; reload recovery |
| FR-003 | 5, 6 Entries, 7 | manual form; dates/duration/project validation; overlap |
| FR-004 | 6 Entries, 7 | date/project filters, pagination, archived history |
| FR-005 | 6 Reports, 7 | weekly project totals, midnight/DST, zero days; UI chart |
| FR-006 | 6 CSV, 7 | all/filtered rows, required columns/name, escaping/formula injection |
| FR-007 | 6 Auth, 7, 9 | unauthenticated rejection, login/logout/session expiry/rate limit |
| FR-008 | Out of initial scope | No test; Could, not required |
| FR-009 | Out of initial scope | No test; Could, not required; CSV field reserved for Tag/Catatan per PRD |
| FR-010 | Out of initial scope | No test; Could, not required |
| NFR-001 | 1, 7, 11 | responsive smoke desktop/tablet/mobile |
| NFR-002 | 6 Reports, 11 | weekly report benchmark <2 sec on agreed dataset |
| NFR-003 | 2–4 | package boundaries/review; handlers contain no business logic |
| NFR-004 | 2, 3, 9, 10, 11 | Compose startup, healthcheck, loopback binding, persistent DB volume |

## 14. Risks, Assumptions, Open Issues

### Assumptions
- Manual duration entry submitted as selected local date + duration; backend stores equivalent start/end instants. UI default start time is local now minus duration. This resolves underspecified PRD form fields without blocking design.
- App timezone defaults `APP_TIMEZONE`; default chosen by deployment owner. Weekly weeks start Monday, matching common Indonesian calendar convention.
- Login credential is provisioned by operator. Exact bootstrap/hash creation workflow and password rotation policy need implementation documentation; no registration.
- CSV date in filename uses UTC date; date cells and report day use configured/requested timezone.
- Report performance target applies to one-week aggregate under a representative documented dataset; PRD gives no dataset or percentile definition.
- Existing project currently contains PRD and README only at inspection; no established application conventions to preserve.

### Open issues untuk Hermes/product owner
- PRD menyatakan private/local instance namun frontend diminta deploy Vercel; Vercel browser tidak dapat mengakses backend yang hanya loopback. Desain mengasumsikan backend diberi HTTPS reachable origin/reverse proxy untuk remote use, atau Vercel hanya untuk private network configuration. Tentukan deployment boundary sebelum go-live.
- User meminta Docker Compose backend bind `127.0.0.1`; ini aman untuk local proxy tetapi bertentangan dengan akses langsung dari browser Vercel bila backend berada di server lain. Jangan membuka bind ke `0.0.0.0` tanpa TLS, firewall, dan persetujuan deployment.
- PRD CSV acceptance menyebut Tag/Catatan walau FR tag Could. Desain mempertahankan kolom tersebut sebagai Catatan dan kosong untuk Tag; tag belum tersedia.
- PRD menyebut manual input durasi/tanggal/proyek, tidak menentukan waktu mulai/akhir; desain memperlakukan durasi sebagai interval mulai/akhir hasil turunan.

### Risks
- Password sederhana tetap rentan brute force; operator harus memasang HTTPS dan secret kuat, rate limit serta rotasi kredensial.
- Kehilangan volume PostgreSQL berarti kehilangan data; backup berkala dan uji restore diperlukan sebelum penggunaan nyata.
- Clock/timezone/DST errors dapat merusak laporan; UTC persistence dan timezone tests wajib.
