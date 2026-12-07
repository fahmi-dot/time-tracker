# WIREFRAME — Time Tracker

Wireframe tekstual, mobile-first. Semua label Indonesia. Requirement: FR-001–FR-007, NFR-001; FR-005/FR-006 termasuk scope FSD.

## 1. Shell aplikasi (semua layar setelah login)

Desktop: sidebar kiri 240px (logo/nama aplikasi, Dashboard, Timer, Daftar Entri, Proyek, Laporan, Logout); topbar berisi judul halaman, status offline, kontrol tema yang disiapkan.
Tablet: sidebar dapat diciutkan menjadi rail ikon + tooltip; topbar tetap.
Mobile: topbar dengan menu drawer; bottom navigation 4 item utama (Dashboard, Timer, Entri, Laporan), Proyek melalui drawer. Kontrol minimum 44×44px.

## 2. Login

```text
+--------------------------------+
|              Time Tracker      |
|      Catat waktu kerja Anda    |
| Password                       |
| [___________________________]  |
| [          Masuk             ]  |
| [status/error alert          ]  |
+--------------------------------+
```

Tidak ada pendaftaran/username. Submit loading pada tombol. Fokus pertama password; error dekat field dan live region.

## 3. Dashboard (FR-002, FR-004, FR-005)

```text
[Judul Dashboard] [Tema] [Logout]
[Status timer: Tidak aktif / AKTIF 01:23:45 | Proyek X | Stop]
[Jam minggu ini] [Jumlah entri] [Jumlah proyek]
[Bar chart ringkasan minggu]       [Lihat laporan]
[Entri terbaru                         Lihat semua]
| tanggal | proyek | durasi | sumber |
```

Loading: skeleton cards/chart/table. Empty database: CTA “Tambah proyek” dan “Mulai timer”; chart zero state. Active timer banner sticky pada mobile.

## 4. Timer (FR-002)

```text
[Timer]
Proyek [v Pilih proyek aktif]
Status: Belum berjalan
00:00:00
[ Mulai timer ]

atau
Proyek X | Mulai 09:15
01:23:45
[ Hentikan dan simpan ]
[Refresh state]
```

Stop confirmation ringan hanya bila diperlukan; error tetap di halaman. Archived projects tidak muncul option. Refresh recovery menampilkan skeleton lalu state server.

## 5. Daftar Entri (FR-003, FR-004, FR-006)

```text
[Daftar Entri]                    [Tambah entri manual]
Dari [date] Sampai [date] Proyek [v] [Terapkan] [Reset]
[Ekspor CSV]
| Tanggal/waktu | Proyek | Durasi | Sumber | Catatan |
| ...           | ...     | ...    | timer  | ...     |
[Muat lebih banyak]
```

Desktop tabel. Mobile setiap row menjadi card dengan label field; filter menjadi panel collapsible. Archived badge dipertahankan untuk histori.

Manual modal/drawer:
```text
Proyek [select aktif]
Tanggal [date]  Durasi [HH:MM:SS]
Mulai [datetime-local] Akhir [datetime-local]
Catatan [textarea]
[ Batal ] [ Simpan entri ]
```
Durasi dan interval ditampilkan konsisten; server sumber kebenaran.

## 6. Proyek (FR-001)

```text
[Proyek] [Tambah proyek]
[ Aktif ]
| Nama | Deskripsi | Dibuat | Aksi Edit | Arsipkan |
[ Arsip ] (collapsed/filter)
| Nama | Diarsipkan | Histori |
```

Form tambah/edit modal atau side panel. Arsip membutuhkan konfirmasi; proyek archived tidak punya aksi start/new entry. Empty state punya CTA.

## 7. Laporan (FR-005, FR-006)

```text
[Laporan]
Minggu mulai [date Monday] Zona waktu [IANA] [Muat]
Total minggu: HH:MM:SS     [Ekspor CSV]
Bar chart: Sen Sel Rab Kam Jum Sab Min
Legend: Proyek aktif/histori
Tabel ringkasan: tanggal | total | per proyek
```

Mobile chart dapat scroll horizontal dengan teks alternatif/tabel ringkasan. Hari nol tetap sumbu; project series tanpa nilai tidak ditampilkan.

## 8. Dialog/error/empty

- Alert inline di atas form; field message tepat setelah input.
- Dialog archive: nama proyek, konsekuensi histori tetap, **Batal**, **Arsipkan**.
- Conflict timer: banner “Timer lain sudah aktif”; tombol “Muat status”.
- Offline: banner di bawah topbar; mutasi timer tidak di-queue.
- 503: error panel dengan **Coba lagi**.

## Assumptions and Open Questions

- Dashboard current week dan recent entries mengikuti FSD behavior; detail metrik tambahan tidak ditambahkan.
- Default daftar filter direkomendasikan minggu berjalan; perlu keputusan produk.
- Navigasi mobile bottom nav adalah keputusan layout, bukan fitur baru.
- Dark mode toggle hanya disiapkan pada shell/token; FR-008 out of initial scope.
- Laporan chart membutuhkan accessible data table/summary karena chart visual tidak cukup bagi screen reader.
