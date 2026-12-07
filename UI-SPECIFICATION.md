# UI SPECIFICATION — Time Tracker

Implementation source of truth for React + Vite + TypeScript. UI Indonesia. Requirements: FR-001–FR-007, FR-005/FR-006 scope FSD, NFR-001/NFR-002; FR-008/009/010 excluded initial release.

## 1. Screen list

| ID | Screen | Route | Requirement |
|---|---|---|---|
| S-01 | Login | `/login` | FR-007 |
| S-02 | Dashboard | `/` | FR-002, FR-004, FR-005 |
| S-03 | Timer | `/timer` | FR-002 |
| S-04 | Daftar Entri | `/entries` | FR-003, FR-004, FR-006 |
| S-05 | Proyek | `/projects` | FR-001 |
| S-06 | Laporan | `/reports` | FR-005, FR-006, NFR-002 |

Authenticated shell protects S-02–S-06. Unknown app route falls back to Dashboard after session check.

## 2. Screen contracts

### S-01 Login
Password input required; submit `POST /auth/login`; loading lock; generic 401, 429, offline/503 messages. No registration. On 200 route Dashboard. Focus password on load, error focus on submit failure.

### S-02 Dashboard
Fetch active timer, current-week aggregate, recent entries. Show timer status, weekly total, entry count, project count, chart summary and recent table. Active timer uses `GET /timer` recovery. Empty database gives project/timer CTAs. Stale/offline data visibly marked; retry available.

### S-03 Timer
Project select from non-archived projects only. Inactive: Start. Starting: disabled control and progress status. Active: server `startedAt`, derived elapsed display, Stop. Stop uses Idempotency-Key; success creates entry; <1s retains active timer. Refresh/reconnect rehydrates state. No offline queue.

### S-04 Daftar Entri
Filters `from`, `to`, `projectId`; inclusive/exclusive helper; limit/cursor. Rows show local date/time, project, duration, source, note; archived history labeled. Manual create/edit interval form; server derives duration; reject end≤start, archive, overlap. Export exactly list filters, all if empty; CSV response filename per FSD.

### S-05 Proyek
List active and archived. Create/edit validates name 1–120 Unicode, description ≤2000. Archive idempotent but blocked when timer active; no delete. Archived project retained for historical entries, unavailable for new timer/manual selection.

### S-06 Laporan
Week-start Monday, timezone selector/default `APP_TIMEZONE`; GET weekly. Render seven days including zero values, project totals, total summary and accessible table. Export action uses matching filters. P95 normal dataset target <2s; skeleton and retry states.

## 3. Component inventory and states

| Component | Used | Required states/behavior |
|---|---|---|
| AppShell/Nav | S-02–S-06 | desktop sidebar, tablet rail, mobile drawer/bottom nav; active/focus; logout |
| AuthGuard | all | checking, authenticated, unauthenticated 401; no flash protected content |
| Button/IconButton | all | default, hover, pressed, focus, disabled, loading; text labels for icons |
| TextField/Textarea/Select | S-01,S-03–S-05 | empty, filled, invalid, disabled, focus; preserve values on error |
| Date/DateTime controls | S-04,S-06 | valid, invalid, range error, loading; timezone helper |
| TimerPanel | S-02,S-03 | inactive, starting, active, stopping, too-short, conflict, recovered, offline |
| StatCard | S-02,S-06 | loading, value, zero, error |
| EntryTable/Card | S-02,S-04 | loading skeleton, populated, empty, archived badge, error retry, pagination |
| ProjectList/Form | S-05 | loading, empty, active, archived, validation, archive confirm, timer conflict |
| WeeklyChart/DataTable | S-02,S-06 | loading, zero week, populated, error, accessible equivalent |
| FilterBar | S-04,S-06 | default, dirty, invalid range, applying, reset |
| Alert/Banner | all | info, success, warning, error, offline; live region, retry |
| Modal/Drawer | S-04,S-05 | open/close, focus trap, Escape, submit loading, validation |
| Pagination | S-04 | more available, loading, exhausted, error retry |
| ThemeToggle | shell | prepared light/dark token state, focus/label; not required feature |

## 4. Responsive rules

Desktop ≥1200: 240px sidebar, max 1200px content, tables and two-column forms. Tablet 768–1199: collapsible 72px rail, 16px gutters, cards may become one column. Mobile <768: menu drawer + bottom nav, one column, table rows become cards, filter controls stack/collapse, modal becomes bottom sheet/full-height drawer, chart scrolls and table summary remains available. No horizontal scrolling for forms; chart-only scroll permitted with accessible summary. Timer controls remain visible/sticky but never obscure content.

## 5. Design tokens

Use tokens from DESIGN-SYSTEM.md: font Inter/system fallback; spacing 4/8/12/16/24/32/40; radii 6/10/14/999; semantic canvas/surface/text/brand/success/warning/danger/info; focus ring 3px. Light and dark aliases must maintain AA contrast. Duration uses tabular numerals; status combines text/icon/color.

## 6. API/error behavior mapping

| Response | UI behavior |
|---|---|
| 400/422 | field or form error; retain input |
| 401 | clear view state, route Login; generic message |
| 404 | resource not found message; refresh relevant list |
| 409 | explain state conflict; reload server state; timer idempotency conflict is not silently retried |
| 429 | rate-limit message and wait/retry guidance |
| 500/503 | safe error panel, retry; preserve existing rendered data |
| offline | persistent banner; reads retry; timer writes never queue |

Never render request internals, SQL, stack, cookie, token, password, or raw CSV. Use request ID only in support-oriented copy if API supplies it.

## 7. Accessibility requirements

WCAG 2.2 AA. Semantic landmarks; one H1 per screen; logical keyboard order; visible focus; Escape/focus return for modal; labels programmatically linked; inline errors and summary live region; `aria-busy` on loading regions; chart data table and text summary; no color-only states; 44×44px touch targets; reduced-motion support; screen reader does not receive per-second timer announcements. Date/time labels state timezone semantics. Focus first invalid field after validation; focus retry after fatal load error.

## 8. Traceability

| Requirement | Screen/component coverage |
|---|---|
| FR-001 | S-05 ProjectList/ProjectForm/ArchiveDialog; S-03/S-04 archived selection rules |
| FR-002 | S-02/S-03 TimerPanel; recovery, atomic stop, idempotency, errors |
| FR-003 | S-04 ManualEntryForm; interval/duration validation |
| FR-004 | S-02 recent entries, S-04 EntryTable/FilterBar/Pagination |
| FR-005 | S-02 summary, S-06 WeeklyChart/DataTable; zero days/timezone/DST server output |
| FR-006 | S-04/S-06 ExportButton; exact filters, filename, CSV columns |
| FR-007 | S-01/AuthGuard/AppShell logout; opaque cookie behavior |
| NFR-001 | responsive shell/layout rules all screens |
| NFR-002 | S-06 loading/performance behavior and chart rendering |
| NFR-003 | UI honors API DTO/error contracts; no business logic assumed client-side |
| NFR-004 | no UI-specific deployment conflict; API connectivity error state |
| FR-008 | ThemeToggle/tokens prepared only; excluded release |
| FR-009 | no tag input; CSV reserved column maps note |
| FR-010 | no target-hours indicator |

## Assumptions and Open Questions

- Manual entry UI resolves underspecified duration-only PRD by selected date + derived editable interval, per FSD.
- Daftar Entri default date filter requires product decision; recommendation current week.
- `APP_TIMEZONE` and valid client timezone policy require deployment/product confirmation.
- Vercel frontend versus loopback/private API needs deployment decision before go-live; UI must show connectivity failure, not bypass security.
- Password bootstrap/hash workflow remains deployment concern; no registration UI.
