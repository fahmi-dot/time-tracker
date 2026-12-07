# PRD - Time Tracker

## 1. Overview
Aplikasi pencatat waktu kerja per proyek untuk membantu freelancer memantau produktivitas dan jam kerja dengan timer otomatis atau input manual.

## 2. Goals and Success Metrics
- **Akurasi**: Pencatatan waktu presisi per proyek.
- **Visualisasi**: Ringkasan beban kerja mingguan via grafik.
- **Portabilitas**: Data dapat diekspor ke CSV.

## 3. Non-Goals
- Multi-user (Hanya untuk satu pengguna).
- Fitur pembayaran/billing.
- Pembuatan invoice.
- Aplikasi mobile native.

## 4. Users and Use Cases
- **User**: Freelancer / Pekerja Lepas.
- **Use Case**:
    - Memulai/menghentikan timer saat mengerjakan tugas spesifik.
    - Menambah entri waktu yang terlupa secara manual.
    - Meninjau total jam kerja mingguan untuk evaluasi produktivitas.

## 5. Functional Requirements
| ID | Fitur | Prioritas | Acceptance Criteria |
|---|---|---|---|
| FR-001 | Manajemen Proyek | Must | User bisa tambah, edit, dan arsip proyek. |
| FR-002 | Timer Start/Stop | Must | Tombol start mulai hitung; stop simpan ke entri waktu. |
| FR-003 | Input Manual | Must | Form input durasi, tanggal, dan proyek secara manual. |
| FR-004 | Daftar Entri | Must | Tabel riwayat waktu dengan filter tanggal dan proyek. |
| FR-005 | Grafik Mingguan | Should | Visualisasi bar chart total jam per proyek per minggu. |
| FR-006 | Ekspor CSV | Should | Tombol untuk download semua/filtered entri ke file CSV. |
| FR-007 | Simple Login | Must | Autentikasi sederhana untuk akses aplikasi. |
| FR-008 | Dark Mode | Could | Opsi tema gelap/terang di pengaturan. |
| FR-009 | Tag Entri | Could | Menambahkan tag kategori pada setiap entri waktu. |
| FR-010 | Target Jam | Could | Indikator progres terhadap target jam kerja mingguan. |

## 6. Non-Functional Requirements
| ID | Kategori | Target |
|---|---|---|
| NFR-001 | Responsivitas | UI berfungsi baik di Desktop, Tablet, dan Mobile browser. |
| NFR-002 | Performa | Load laporan mingguan < 2 detik. |
| NFR-003 | Arsitektur | Backend Go menggunakan Handler -> Service -> Repository. |
| NFR-004 | Deployment | Dapat dijalankan via Docker Compose. |

## 7. User Flows
1. **Flow Timer**: Login -> Pilih Proyek -> Klik Start -> [Kerja] -> Klik Stop -> Data tersimpan otomatis.
2. **Flow Laporan**: Login -> Menu Laporan -> Filter Tanggal -> Lihat Grafik -> Klik Ekspor CSV.

## 8. Constraints and Dependencies
- **Database**: PostgreSQL (port 5437).
- **Backend**: Go (chi, pgx).
- **Frontend**: React + Vite (TypeScript).
- **Environment**: Konfigurasi via env variables.

## 9. Assumptions
- AS-001: Aplikasi di-deploy pada server pribadi/lokal (private instance).
- AS-002: User tidak perlu pendaftaran akun (user tunggal terkonfigurasi).

## 10. Risks
- **Keamanan**: Login sederhana mungkin rentan (Mitigasi: Gunakan HTTPS & secret kuat).
- **Data**: Data hilang jika volume Docker terhapus (Mitigasi: Backup database berkala).

## 11. Open Questions
1. Apakah perlu fitur hapus permanen proyek (bukan hanya arsip)? (Default: Arsip saja).
2. Format nama file CSV ekspor? (Default: `timetracker-export-[date].csv`).

## 12. Acceptance Criteria Summary
- Timer berfungsi dan data presisi di database.
- Grafik laporan merepresentasikan data entri dengan benar.
- CSV terunduh dengan kolom lengkap (Tanggal, Proyek, Durasi, Tag/Catatan).
