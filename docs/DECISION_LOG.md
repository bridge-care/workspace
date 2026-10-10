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
