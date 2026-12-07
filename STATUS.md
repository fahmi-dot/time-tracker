# STATUS

- Stage: implementation complete
- Date: 2026-12-07
- Changes:
  - Refactored backend to layered architecture: `cmd/api`, `domain`, `service`, `repository/postgres`, `http/handler`.
  - Switched from in-memory to PostgreSQL via `pgx/v5`.
  - Implemented FSD endpoints: Projects (CRUD/Archive), Timer (Start/Stop), Entries (CRUD/CSV Export).
  - Added CSV formula safety and CRLF line endings.
  - Wired session authentication to database `sessions` table.
- Verification:
  - `go test ./...` passes.
  - Manual verification of layered structure and SQL logic.
- Open issues:
  - Weekly report aggregation endpoint is stubbed (501).
  - Frontend needs verification against new backend structure.
