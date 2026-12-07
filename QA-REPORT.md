# QA Report — Final API Verification

## 1. Summary and Verdict

**Verdict: FAIL / NOT VERIFIED.**

Final API E2E could not run. Backend execution is blocked because Go is not installed (`go: command not found`); Docker/DB use was prohibited. Frontend build passes. Static review confirms route wiring for login, timer, CSV, and weekly report, including `Idempotency-Key` handling and weekly response generation, but static review is not runtime verification. No `FINAL GO` issued.

## 2. Scope and Environment

- Workspace: `/home/ubuntu/projects/time-tracker`
- OS: Linux `7.0.0-1014-aws`
- Backend: Go API with PostgreSQL; runtime not started
- Frontend: React/Vite/TypeScript
- Database/Docker: not run, per instruction
- Test data: none; no real credentials or personal data used
- Files modified: `QA-REPORT.md` only

Commands and observed results:

```text
cd /home/ubuntu/projects/time-tracker/backend && go test ./...
/usr/bin/bash: line 5: go command not found
```

```text
cd /home/ubuntu/projects/time-tracker/frontend && npm run build
✓ built in 243ms
```

Build emitted only Vite config warning about `configLoader: 'native'`; build succeeded.

## 3. Test Results Overview

| Status | Count |
|---|---:|
| Passed | 1 |
| Failed | 0 |
| Blocked | 4 |
| Not tested | 0 |

Pass is frontend production build. Four requested API checks are blocked because API cannot be started without Go and DB runtime, and Docker/DB execution is forbidden.

## 4. Traceability Matrix

| Requirement | Test case | Result |
|---|---|---|
| FR-007 Simple Login | TC-AUTH-LOGIN | **BLOCKED** — API not running; handler route and bcrypt/session code statically present |
| FR-002 Timer start/stop | TC-TIMER-IDEMPOTENCY | **BLOCKED** — API/DB not running; route reads `Idempotency-Key`, service/repository paths statically present |
| FR-006 CSV export | TC-CSV-FORMAT | **BLOCKED** — API/DB not running; handler statically writes required header, CRLF, and `HH:MM:SS` format |
| FR-005 Weekly report | TC-WEEKLY-REPORT | **BLOCKED** — API/DB not running; route and response construction statically present |
| NFR-003 Layering | TC-LAYERING | **PASS (static only)** — handler → service → repository structure present |
| Frontend build gate | TC-FRONTEND-BUILD | **PASS** — `npm run build` completed successfully |

## 5. Test Cases

### TC-AUTH-LOGIN — Login API

- Requirement: FR-007; FSD §6 Authentication.
- Planned steps: start API with configured test password; `POST /api/v1/auth/login` with valid password; verify HTTP 200, `{\"authenticated\":true}`, session cookie; repeat invalid password and verify HTTP 401.
- Expected: valid login creates secure session; invalid login rejected generically.
- Actual: **Not executable.** `go test ./...` and API startup cannot run because `/usr/bin/bash: line 5: go: command not found`. No HTTP result observed.
- Static observation: `backend/internal/http/handler/handler.go:57-76` compares `LOGIN_PASSWORD_HASH`, inserts session, and sets `__Host-tt_session` with `HttpOnly`, `Secure`, `SameSite=Strict`, `Path=/`.
- Status: **BLOCKED**.

### TC-TIMER-IDEMPOTENCY — Timer start/stop with idempotency key

- Requirement: FR-002; FSD §6 Timer.
- Planned steps: authenticate; create/select project; `POST /timer/start`; verify active timer; wait; `POST /timer/stop` with UUID `Idempotency-Key`; repeat same stop request with same key; verify same entry ID and one persisted entry.
- Expected: start returns active timer; stop returns one entry; retry returns same result.
- Actual: **Not executable.** API and PostgreSQL were not started.
- Static observation: `handler.go:192-210` reads and validates `Idempotency-Key`; `repository.go:77-126` looks up/stores `timer_stop_idempotency` and stops within a transaction.
- Status: **BLOCKED**.

### TC-CSV-FORMAT — CSV endpoint header and format

- Requirement: FR-006; FSD §6 CSV.
- Planned steps: authenticate; create test entry; `GET /api/v1/entries/export.csv`; verify `Content-Type`, attachment filename, CRLF, exact header `Tanggal,Proyek,Durasi,Tag/Catatan`, row duration format, and filtered behavior.
- Expected: HTTP 200; `text/csv; charset=utf-8`; exact header; RFC 4180-compatible CRLF; `HH:MM:SS` duration; filters applied.
- Actual: **Not executable.** API and PostgreSQL were not started.
- Static observation: `handler.go:255-273` sets content type, filename, CRLF writer, and exact header. `format()` at lines 275-280 emits `HH:MM:SS`. Runtime filtering and actual bytes remain unverified.
- Status: **BLOCKED**.

### TC-WEEKLY-REPORT — Weekly report JSON structure and logic

- Requirement: FR-005; FSD §6 Reports.
- Planned steps: authenticate; create entries across days/project; `GET /api/v1/reports/weekly?weekStart=YYYY-MM-DD&timezone=UTC`; verify HTTP 200 and `{weekStart,timezone,weeks}` with seven days, zero-value days, project totals, and midnight split.
- Expected: seven Monday-start local calendar days; totals split at local midnight; zero days included; zero project series omitted.
- Actual: **Not executable.** API and PostgreSQL were not started.
- Static observation: `handler.go:281-288` calls `Service.Repo.Weekly` and returns JSON; `repository.go:137-190` validates Monday, creates seven days, queries overlaps, and aggregates project totals.
- Status: **BLOCKED**.

### TC-FRONTEND-BUILD — Frontend release build

- Requirement: release build gate.
- Steps: `cd /home/ubuntu/projects/time-tracker/frontend && npm run build`.
- Expected: TypeScript and Vite build succeeds.
- Actual: build succeeded; Vite produced `frontend/dist/index.html` and assets. Warning only: native config loader compatibility notice.
- Status: **PASS**.

## 6. Defects and Blockers

### DEF-FINAL-001 — Required API E2E verification cannot execute

- Severity: **High (release blocker)**
- Requirements: FR-002, FR-005, FR-006, FR-007; FSD §11 E2E acceptance.
- Preconditions: backend verification environment required.
- Reproduction:
  1. `cd /home/ubuntu/projects/time-tracker/backend`.
  2. Run `go test ./...`.
- Expected: Go tests/API available for requested verification.
- Actual: `/usr/bin/bash: line 5: go: command not found`.
- Evidence: command output recorded in Scope and Environment.
- Impact: login, timer idempotency, CSV bytes/header, and weekly JSON/logic have no observed runtime result. Docker/DB was not used because explicitly prohibited.
- Suspected area: QA environment/toolchain, not proven application defect.

## 7. Not Tested / Limitations

- No API request executed; no HTTP status/body/cookie observed.
- No timer data created; idempotency behavior and transaction result unverified.
- No CSV bytes downloaded; header, CRLF, escaping, filters, and filename unverified at runtime.
- No weekly report response observed; aggregation, timezone, midnight/DST handling, and performance unverified.
- No DB/Docker run, per instruction.
- Existing automated backend tests could not run because Go is absent.

## 8. Regression and Retest Log

No retest round. No fixes supplied during this QA run.

## 9. Recommendations

1. Run this report's four API tests in approved environment with Go and disposable PostgreSQL available, without production data.
2. Capture HTTP status, headers, JSON, CSV bytes, and database row counts for each test.
3. Reissue release verdict only after all Must API checks pass and backend automated tests run.
