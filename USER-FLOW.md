# USER FLOW — Time Tracker

Bahasa UI: Indonesia. Pengguna tunggal: freelancer. Requirement: FR-001–FR-007, FR-005/FR-006 scope FSD, NFR-001.

## 1. Peta navigasi

```mermaid
flowchart TD
  L[Login] -->|berhasil| D[Dashboard]
  D --> T[Timer]
  D --> E[Daftar Entri]
  D --> P[Proyek]
  D --> R[Laporan]
  T --> E
  P --> T
  R -->|Ekspor CSV| CSV[Unduhan CSV]
  D -->|Logout| L
```

Semua route aplikasi dilindungi sesi. Cookie sesi opaque HttpOnly; UI tidak membaca atau menyimpan token. Request 401 mengembalikan pengguna ke Login setelah pesan aman.

## 2. Flow login (FR-007)

1. Pengguna membuka route apa pun tanpa sesi.
2. Tampilkan form Password, tombol **Masuk**, status koneksi bila relevan.
3. Submit: tombol disabled/loading; kirim `POST /auth/login`.
4. 200: arahkan Dashboard dan muat data.
5. 401: tampilkan pesan generik “Kata sandi tidak valid.”; jangan ungkap detail akun.
6. 429: “Terlalu banyak percobaan. Coba lagi nanti.”.
7. 503/offline: “Layanan tidak tersedia. Periksa koneksi dan coba lagi.”.
8. Logout: `POST /auth/logout`, clear local view state, kembali Login.

## 3. Flow timer (FR-002)

```mermaid
stateDiagram-v2
  [*] --> TidakAktif
  TidakAktif --> Memuat: Start + proyek
  Memuat --> Aktif: 201
  Memuat --> TidakAktif: error
  Aktif --> Menghentikan: Stop
  Menghentikan --> TidakAktif: 201 entry tersimpan
  Menghentikan --> Aktif: 422 <1 detik / 503 / gagal
  Aktif --> Aktif: reload/reconnect; GET /timer
```

- Pilih proyek aktif; proyek archived tidak boleh dipilih.
- Start mengirim `POST /timer/start`; server timestamp menjadi sumber kebenaran.
- Saat aktif, tampilkan elapsed `HH:MM:SS`, proyek, waktu mulai, tombol Stop. Hitungan display boleh berjalan client-side, tetapi recovery memakai `startedAt` + `serverNow`.
- Refresh memanggil `GET /timer`; timer tetap aktif.
- Stop mengirim `POST /timer/stop` dengan Idempotency-Key UUID. 201 menyimpan entry otomatis lalu tampilkan ringkasan.
- `TIMER_ALREADY_RUNNING`, `TIMER_NOT_RUNNING`, archived/missing project, offline, dan 503 tampil sebagai error aman dengan aksi coba lagi/refresh.
- `TIMER_TOO_SHORT`: timer tetap aktif; minta pengguna menunggu lalu ulangi Stop.
- Konflik start dari tab lain: muat state aktif, jangan membuat timer kedua.

## 4. Flow proyek (FR-001)

- Proyek → **Tambah proyek** → form nama wajib (1–120 Unicode), deskripsi opsional (maks 2000) → `POST /projects` → item aktif muncul.
- Edit item → form terisi → `PATCH /projects/{id}`; empty patch ditolak.
- Arsip → dialog konfirmasi → `POST /projects/{id}/archive`; tidak ada hapus permanen.
- Jika timer aktif pada proyek: arsip ditolak `TIMER_ACTIVE`; pengguna harus Stop dahulu.
- Proyek archived tetap terlihat pada histori entri, tetapi tidak tersedia untuk timer/input manual.
- Empty: “Belum ada proyek. Tambahkan proyek pertama.”

## 5. Flow manual entry (FR-003)

1. Daftar Entri → **Tambah entri manual**.
2. Isi proyek aktif, tanggal lokal, durasi positif; UI menampilkan mulai/akhir turunan (mulai default waktu lokal sekarang dikurangi durasi) dan boleh diedit.
3. Catatan opsional.
4. Validasi client-side; submit `POST /entries`; server menghitung durasi dan memvalidasi interval.
5. Sukses: kembali ke daftar, entry baru terlihat.
6. End ≤ start, proyek archived, overlap timer (`TIMER_OVERLAP`), format/tanggal invalid: field error tanpa menghapus input.
7. Edit entry memakai interval lengkap dan `PATCH /entries/{id}`; tidak ada delete.

## 6. Flow daftar entri (FR-004)

- Muat `GET /entries` dengan default filter tanggal yang disepakati produk/UI (lihat open question).
- Filter tanggal `from` inclusive, `to` exclusive; validasi `from < to`, maksimum 366 hari; filter proyek.
- Tabel: tanggal/waktu, proyek, durasi, sumber, catatan; archived project diberi label Archived.
- Pagination cursor: tombol “Muat lebih banyak”; loading tidak mengganti baris yang sudah ada.
- Empty hasil: “Tidak ada entri untuk filter ini.” + aksi reset filter.
- 503/offline: banner retry; jangan menghapus data tampilan terakhir.

## 7. Flow laporan dan CSV (FR-005, FR-006)

1. Laporan → pilih minggu (Monday start) dan timezone valid IANA; default `APP_TIMEZONE`.
2. Muat `GET /reports/weekly`; skeleton <2 detik target normal.
3. Bar chart tujuh hari, total per proyek; hari nol tetap tampil, seri proyek nol dihilangkan.
4. Midnight/DST memakai agregasi server; jangan hitung ulang di browser.
5. Filter proyek/tanggal ekspor mengikuti filter daftar/laporan sesuai endpoint.
6. **Ekspor CSV** memanggil `GET /entries/export.csv`; unduh `timetracker-export-YYYY-MM-DD.csv`, kolom tepat `Tanggal,Proyek,Durasi,Tag/Catatan`. Tag belum tersedia; kolom berisi catatan/kosong.
7. Error export: pertahankan filter, tampilkan retry; jangan mengklaim unduhan sukses.

## 8. States lintas layar

- Loading: skeleton/aria-busy, kontrol mutasi disabled.
- Empty: penjelasan singkat dan satu aksi utama.
- Offline: banner persistent “Anda offline”; start/stop tidak di-queue; retry setelah online.
- 401: kembali Login.
- 400/422: inline field error atau alert ringkas.
- 409: jelaskan konflik dan refresh state.
- 429/500/503: pesan generik, request ID hanya untuk dukungan bila tersedia; tanpa SQL/stack.

## Assumptions and Open Questions

- Form manual memakai selected local date + duration dengan interval start/end turunan; waktu mulai dapat diedit (FSD assumption).
- Default filter tanggal Daftar Entri belum ditetapkan PRD/FSD; rekomendasi: minggu berjalan.
- Timezone default berasal `APP_TIMEZONE`; owner perlu menetapkan nilai.
- Credential bootstrap/hash dan deployment boundary Vercel/API masih open (FSD).
- FR-008 dark mode disiapkan sebagai token/theme hook, bukan scope rilis; FR-009 tag dan FR-010 target jam tidak dirender sebagai fitur.
