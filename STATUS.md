# STATUS

- Stage: QA blocked — API E2E not verified
- Date: 2026-12-07
- Changes:
  - Refactored backend to layered architecture: `cmd/api`, `domain`, `service`, `repository/postgres`, `http/handler`.
  - Switched from in-memory to PostgreSQL via `pgx/v5`.
  - Implemented project CRUD/archive, timer start/stop with `Idempotency-Key`, entries, CSV export, sessions, and weekly reports.
  - Added CSV formula safety and CRLF line endings.
  - Replaced minimal frontend with six Indonesian responsive screens.
- Verification:
  - `PATH=/home/ubuntu/go/bin:$PATH GOPATH=/home/ubuntu/gopath go test ./...` passes.
  - `npm run build` passes; Vite emits only a config-loader warning.
  - API E2E remains unverified because disposable PostgreSQL/Docker was unavailable.
- Open issues:
  - Run API E2E against disposable PostgreSQL: login, timer idempotency, CSV bytes/filters, weekly totals.
  - QA agent environment incorrectly lacked Go; manager verification used `/home/ubuntu/go/bin/go`.
