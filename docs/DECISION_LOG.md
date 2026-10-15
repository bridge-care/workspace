# Log Keputusan Arsitektur (Architecture Decision Log)

## ADR-001: Pola Workspace Meta-Repository Orchestrator
- **Status:** Diterima
- **Konteks:** Sistem membutuhkan isolasi repositori independen untuk `backend`, `frontend`, dan `infrastructure`, namun memerlukan kemudahan orkestrasi lokal satu pintu.
- **Keputusan:** Menggunakan repositori root `workspace` yang mengabaikan subdirektori repositori layanan melalui aturan `.gitignore` ketat, dengan kontrol terpusat via Docker Compose dan Caddy.
- **Konsekuensi:** Commit history antar-layanan terpisah sepenuhnya. Pengembang mengelola remote repositori secara mandiri pada tiap subfolder.

## ADR-002: Mekanisme Penguncian Slot Dua Tingkat (Redis + PostgreSQL)
- **Status:** Diterima
- **Konteks:** Dibutuhkan eliminasi double-booking slot waktu paramedis dengan latensi rendah pada checkout dan jaminan integritas permanen saat transaksi lunas.
- **Keputusan:** Menggabungkan Redis distributed lock (TTL 900 detik) untuk checkout inisial dan PostgreSQL `btree_gist` Exclusion Constraint pada rentang `TSTZRANGE` untuk transaksi terkonfirmasi.
- **Konsekuensi:** Bila terjadi inkonsistensi cache, mesin basis data menolak penulisan data dan memicu alur refund.

## ADR-003: Tiket Sekali Pakai untuk Handshake WebSocket
- **Status:** Diterima
- **Konteks:** Pengiriman JWT via query parameter URL WebSocket terekspos pada log server dan proksi.
- **Keputusan:** Mengimplementasikan endpoint perolehan tiket acak berumur 30 detik yang diverifikasi dan langsung dihapus menggunakan skrip Lua atomik di Redis saat upgrade koneksi.
- **Konsekuensi:** Klien wajib melakukan satu kali panggilan HTTP sebelum inisiasi WebSocket.

## ADR-004: Alokasi Armada Ambulans via FOR UPDATE SKIP LOCKED
- **Status:** Diterima
- **Konteks:** Menghindari race condition saat multiple dispatch darurat mencari armada bebas secara simultan.
- **Keputusan:** Menjalankan seleksi armada terdekat berstatus `AVAILABLE` dengan klausa `FOR UPDATE SKIP LOCKED`.
- **Konsekuensi:** Transaksi yang sedang memproses armada tidak memblokir transaksi lain, melainkan langsung beralih ke armada terdekat berikutnya.

## ADR-005: Model Percabangan Tunggal Khusus Root Orchestrator Workspace
- **Status:** Diterima
- **Konteks:** Root orchestrator meta-repository `bridge-care/workspace` hanya mengelola konfigurasi container, reverse proxy, skrip lingkungan, dan berkas instruksi agen tanpa logika bisnis aplikasi langsung.
- **Keputusan:** Menghapus kewajiban feature branch pada root workspace. Seluruh perubahan orkestrasi dieksekusi langsung pada branch `main`.
- **Konsekuensi:** Mengeliminasi overhead PR dan alur konfirmasi percabangan saat mengelola konfigurasi lingkungan lokal, sementara isolasi repositori service (`backend` dan `frontend`) tetap beroperasi dengan feature branch dan PR.

## ADR-006: Standarisasi Kepatuhan Linter dan Formatter Pra-Commit
- **Status:** Diterima
- **Konteks:** Menjaga konsistensi gaya kode, mencegah regresi mutu, dan mengeliminasi kesalahan sintaksis sebelum kode disatukan ke repositori.
- **Keputusan:** Menetapkan kewajiban eksekusi linter (`npm run lint` untuk frontend, `go vet` dan `golangci-lint` untuk backend) serta formatter (`npm run format` untuk frontend, `gofmt -s -w` untuk backend) sesaat sebelum pengajuan commit. Formatter Prettier dilarang dijalankan di tengah proses pengerjaan.
- **Konsekuensi:** Agent dilarang mengajukan izin commit sebelum seluruh verifikasi linter dan perapian kode tuntas divalidasi.

## ADR-007: Pemisahan Lingkup CLI Cheatsheet dan Penjadwalan Repositori Infrastructure pada Blok 7
- **Status:** Diterima
- **Konteks:** Diperlukan panduan operasional CLI yang komprehensif tanpa melanggar otonomi repositori layanan, serta kejelasan jadwal inisiasi repositori `infrastructure` guna mencegah *premature engineering*.
- **Keputusan:** Membagi berkas CLI Cheatsheet menjadi dua lingkup: dokumen terpadu di root (`docs/CLI_CHEATSHEET.md`) khusus untuk manajemen kontainer Docker Compose dan orkestrasi lintas layanan, serta dokumen spesifik domain di sub-repositori (`backend/docs/CLI_CHEATSHEET.md` dan `frontend/docs/CLI_CHEATSHEET.md`). Inisialisasi repositori `infrastructure` dijadwalkan pada Blok 7 (Infrastruktur Cloud & Kesiapan Produksi) setelah seluruh modul fungsional selesai divalidasi.
- **Konsekuensi:** Pengembang pada tingkat meta-workspace memiliki panduan operasional terpusat tanpa menghilangkan otonomi sub-repositori, dan alur pengerjaan fokus menuntaskan logika bisnis tanpa distorsi provisioning cloud prematur.

## ADR-008: Pemicu Sesi Telekonsultasi Berbasis Kehadiran Ganda dan Batas Waktu Ruang Tunggu
- **Status:** Diterima
- **Konteks:** Menjalankan timer 30 menit saat pasien terhubung sendirian memicu sengketa pengembalian dana dan ketidakadilan transaksi jika dokter terlambat bergabung. Sebaliknya, membiarkan sesi tanpa batas kehadiran dokter berisiko menahan alokasi dana dan status pasien tanpa kepastian.
- **Keputusan:** Mengadopsi mekanisme aktivasi berbasis kehadiran ganda (*Dual Presence Activation*):
  1. Pasien yang masuk terlebih dahulu ditempatkan pada status antrean ruang tunggu (`PAID_WAITING_DOCTOR`).
  2. Timestamp `actual_started_at = NOW()` dan status `ACTIVE` baru dicatat saat kedua belah pihak (Dokter dan Pasien) telah terhubung secara simultan di ruangan real-time WebSocket, menandai mulainya hitung mundur 1.800 detik.
  3. Diberlakukan batas toleransi kehadiran dokter (*Attendance SLA*) selama 10 menit. Jika dokter tidak hadir dalam rentang tersebut, background worker otomatis memutasi status sesi menjadi `EXPIRED` dan memicu alur kompensasi pengembalian dana (`REQUIRES_REFUND`).
- **Konsekuensi:** Menghilangkan sengketa pengurangan durasi sepihak bagi pasien, menjamin hak durasi interaksi medis utuh selama 30 menit, dan menjaga disiplin ketersediaan nakes melalui pembatalan otomatis terukur.

## ADR-009: Standardisasi Modul Kemampuan Agen Terkurasi Berbasis Open Standard (.agents/skills/)
- **Status:** Diterima
- **Konteks:** Agen memerlukan panduan eksekusi teknis yang selaras dengan arsitektur Bridge Care tanpa bergantung pada aturan generik eksternal yang melanggar invarian sistem.
- **Keputusan:** Mengadopsi open standard Agent Skills (`SKILL.md`) dengan struktur direktori mandiri (`scripts/`, `reference/`, `assets/`) yang difilter ketat dari repositori publik untuk 4 domain: Golang modular monolith (`chi/v5`), PostgreSQL PostGIS (`btree_gist`), React 19 TanStack Query v5, dan idempotensi pembayaran Midtrans.
- **Konsekuensi:** Agen memuat panduan prosedural secara on-demand berbasis progressive disclosure tanpa membebani konteks prompt secara permanen.


