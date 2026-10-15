# Catatan Perubahan (Changelog)

Seluruh perubahan relevan pada proyek Bridge Care didokumentasikan di berkas ini. Format mengacu pada prinsip penulisan rilis berbasis kronologi terbalik.

## [Unreleased]

### Ditambahkan
- Inisialisasi struktur berkas orkestrasi workspace (`docker-compose.yml`, `caddy/Caddyfile`, `.env.example`, `.gitignore`).
- Konfigurasi multi-root workspace Visual Studio Code (`bridge-care.code-workspace`).
- Inisialisasi dokumen arsitektur dan spesifikasi fondasi (`PRD.md`, `docs/GLOSSARY.md`, `docs/DECISION_LOG.md`, `docs/KNOWN_ISSUES.md`, `docs/SYSTEM_FLOWS.md`).
- Spesifikasi kontrak REST API lengkap untuk autentikasi, reservasi home care, telekonsultasi, logistik ambulans, dan audit finansial.
- Tabel relasional `ambulance_telemetry_locations`, `service_catalogs`, tabel pivoting `provider_services`, dan constraint integritas polimorfik `chk_payments_single_target` pada skema PostgreSQL.
- Skrip automasi setup lingkungan lokal pasca kloning (`scripts/setup.ps1` dan `scripts/setup.sh`).
- Konfigurasi alur kerja agen pada `.agents/workflows/INSTRUCTION.md`.
- Spesifikasi granular 6 modul bisnis dan dekomposisi fitur end-to-end pada `PRD.md`.
- Inisialisasi dokumen rencana implementasi terpadu lintas layanan pada `docs/IMPLEMENTATION_PLAN.md`.
- Ketetapan seksi 5 protokol notifikasi kredensial sensitif pada `.agents/AGENTS.md`.
- Ketetapan seksi 6 protokol kepatuhan linter dan formatter pra-commit pada `.agents/AGENTS.md`.
- Panduan operasional perintah Docker Compose dan orkestrator lintas layanan pada `docs/CLI_CHEATSHEET.md`.
- Penjadwalan Blok 7 untuk inisialisasi repositori `infrastructure` pada `.agents/workflows/INSTRUCTION.md` dan `docs/IMPLEMENTATION_PLAN.md`.
- Konfigurasi standarisasi linter, formatter multi-bahasa, dan rekomendasi ekstensi pada multi-root workspace (`bridge-care.code-workspace`).
- Alokasi volume penyimpanan lokal `uploads_data` untuk dokumen kredensial medis pada `docker-compose.yml`.
- Sinkronisasi status penyelesaian fondasi rekayasa perangkat lunak pada `docs/IMPLEMENTATION_PLAN.md`.


### Diubah
- Penetapan eksekusi langsung pada branch `main` tanpa kewajiban branch baru khusus repositori root `workspace` (`.agents/AGENTS.md`, `docs/DECISION_LOG.md`).

### Dihapus
- Eliminasi berkas pembungkus `Makefile` demi standarisasi perintah deklaratif Docker Compose CLI.
- Eliminasi berkas dokumentasi numerik awal tidak terstruktur di root direktori.
