# DESIGN SYSTEM — Time Tracker

Scope rilis: UI Indonesia untuk freelancer single-user. Requirement: NFR-001, FR-001–FR-007; dark theme token prepared (FR-008 not initial feature).

## 1. Prinsip

Jelas sebelum dekoratif; timer adalah primary action; status server selalu terlihat; data durasi tidak dibulatkan di UI; keyboard dan touch setara mouse; error dapat dipulihkan.

## 2. Tokens

```text
Font family: Inter, system-ui, sans-serif
Body: 16px / 1.5; small 14px / 1.4; label 14px/600
H1 32px/1.2/700; H2 24px/1.25/700; H3 18px/1.3/700
Spacing scale: 4, 8, 12, 16, 24, 32, 40px
Radius: sm 6px, md 10px, lg 14px, pill 999px
Border: 1px solid #D7DEE8
Shadow: 0 2px 8px rgb(15 23 42 / 8%)
```

Light semantic colors:
- `bg.canvas #F7F9FC`, `bg.surface #FFFFFF`, `text.primary #172033`, `text.muted #596579`
- `brand #2563EB`, `brand.hover #1D4ED8`, `brand.subtle #DBEAFE`
- `success #15803D`, `warning #A16207`, `danger #B42318`, `info #0369A1`
- Focus ring `#1D4ED8` 3px with 2px offset.

Dark theme prepared through semantic aliases, not hard-coded component colors:
- `bg.canvas #101827`, `bg.surface #172235`, `text.primary #F3F6FA`, `text.muted #B8C4D4`, borders `#334155`; preserve contrast and same status hue adjustments.

## 3. Layout

Desktop ≥1200px: max content width 1200px, sidebar 240px, 24px gutters, 12-column grid. Tablet 768–1199px: rail/sidebar 72px, 16px gutters, 8-column grid. Mobile <768px: one column, 16px gutters, drawer/bottom navigation, cards replace wide tables. Main content never depends on hover.

## 4. Typography and formatting

Use Indonesian sentence case. Duration always `HH:MM:SS`; date display local configured timezone, ISO values never exposed as primary label. Numbers align end. Use tabular numerals for timers/tables. Do not use color alone for status: pair icon/text/badge.

## 5. Component rules

- Button: primary blue for one main action, secondary outlined, danger only archive/destructive confirmation. Height 40px desktop, 44px touch. States default/hover/pressed/focus/disabled/loading.
- Text input/textarea/select: label visible, helper/error below, 44px minimum, invalid border + message; preserve typed values after failure.
- Date/datetime input: native accessible control; explain inclusive `from`, exclusive `to` in helper text.
- Card: surface, 16px padding desktop / 12px mobile; no essential content hidden behind hover.
- Badge: Active, Archived, Timer, Manual; text + color/icon.
- Timer display: `font-variant-numeric: tabular-nums`, high contrast, live region only for meaningful status changes, not every tick.
- Table: semantic headers, row focus, responsive card transformation; skeleton rows while loading.
- Chart: blue/teal palette with pattern/labels if needed; provide table equivalent and text summary.
- Alert/banner: role alert for errors, status for async success; concise safe Indonesian message and recovery button.
- Modal/drawer: focus trap, Escape closes where safe, return focus to trigger; archive confirmation explicit.
- Pagination: cursor button, disabled while loading, retain prior rows.
- Theme control: icon plus accessible label “Tema”; persist preference only as UI preference if implemented; no secret/session data in storage.

## 6. States

Every interactive control defines default, hover, active/pressed, focus-visible, disabled, loading. Data surfaces define loading skeleton, empty CTA, error retry, offline stale/read-only indicator, success confirmation. Timer additionally: inactive, starting, active, stopping, too-short/error, recovered after refresh.

## 7. Accessibility

WCAG 2.2 AA target. Normal text contrast ≥4.5:1, large text ≥3:1, controls/focus visible. Keyboard order follows visual order; no keyboard trap except managed modal; visible focus. Every control has accessible name; table headers associate cells; chart has data table. `aria-live` for save/error/status, `aria-busy` during loading. Do not announce timer every second. Touch targets ≥44×44px. Respect reduced motion; no color-only status; errors identify field and correction.

## 8. Content

Use generic error copy; never show SQL, stack, password, cookie, token, or sensitive logs. Empty copy explains next action. Confirmation says archive preserves historical entries and blocks new work.

## Assumptions and Open Questions

- Exact brand/logo not specified; text “Time Tracker” used.
- Dark mode implementation is token-ready only because FR-008 excluded initial scope.
- Inter fallback accepted; final font loading/performance choice belongs implementation.
- Timezone display follows `APP_TIMEZONE` or requested valid IANA timezone.
