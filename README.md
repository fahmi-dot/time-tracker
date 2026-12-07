# Time Tracker

Pencatat waktu kerja proyek single-user. UI Indonesia, React/Vite frontend dan Go API.

## Jalankan lokal

```sh
cp .env.example .env
docker compose up --build
```

API: `http://localhost:8080/healthz`. PostgreSQL hanya pada `127.0.0.1:5437`.

Untuk frontend development:

```sh
cd frontend
npm install
npm run build
```

Untuk backend:

```sh
cd backend
go test ./...
go run ./cmd/api
```

## Database

`db/schema.sql` merupakan skema idempoten. Compose memasangnya sebagai init script PostgreSQL; script init hanya berjalan pada volume kosong. Untuk menerapkan ulang pada volume baru, hapus volume hanya setelah backup eksplisit.

`DATABASE_URL` format:

```text
postgres://time_tracker:<password>@db:5432/time_tracker?sslmode=disable
```

Gunakan TLS untuk deployment remote. Jangan buka backend atau database ke internet tanpa reverse proxy HTTPS, firewall, dan secret kuat.

## Catatan implementasi

Frontend memakai cookie/API same-origin pada deployment produksi. Set `VITE_API_BASE_URL` bila API berada pada origin berbeda dan konfigurasikan CORS secara ketat.

## Known Limitations & Release Status
- **API E2E Status:** Unverified at runtime. API tests and Go tests executed locally against mocks/handlers, but runtime integration with PostgreSQL has not been fully exercised via E2E test runs.
- **QA Verdict:** Conditionally **NO-GO** (static verification & build only; database/Docker runtime excluded).
- **Known issues:** Database schema application requires explicit migration execution against a live instance; integration tests pending.
