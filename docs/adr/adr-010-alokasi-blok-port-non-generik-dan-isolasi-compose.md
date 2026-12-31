# ADR-010: Alokasi Blok Port Non-Generik dan Isolasi Layanan Compose Mandiri

**Tanggal:** 2026-12-19  
**Status:** Diterima

## Konteks

Publikasi port bawaan (`80`, `443`, `5432`, `6379`, `1025`, `8025`, `5173`) pada `docker-compose.yml` berisiko memicu bentrok port di mesin host yang menjalankan beberapa proyek sekaligus. Selain itu, penggunaan situs `localhost` di `caddy/Caddyfile` memaksa pengalihan HTTPS ke port `443` sehingga akses HTTP lokal pada port non-standar gagal, dan dokumen panduan masih menyisakan acuan ke layanan shared host (`local-postgres`, `local-redis`, `local-mailpit`) yang tidak dikelola oleh repositori ini.

## Alternatif

1. Mempertahankan port bawaan `80`/`443`/`5432`/`6379`/`1025`/`8025` dan meneruskan catatan konfigurasi kontainer shared host di repositori: rentan bentrok port ketika layanan lain aktif di host yang sama dan memecah reproduksibilitas konfigurasi antar pengembang.
2. Membatasi isolasi pada blok port `127.0.0.1:28480-28489` hanya di tingkat PostgreSQL dan Redis tanpa menyentuh Caddy serta proxy pengembangan frontend: memutus koneksi API dan WebSocket Hot Module Replacement saat Caddy berjalan di luar port `80`.
3. Membakukan blok port lokal khusus proyek pada `127.0.0.1:28480-28489` di seluruh layanan Compose mandiri, memakai situs `:80` pada Caddy lokal, dan memindahkan acuan repositori ke `docker compose` mandiri (terpilih).

## Keputusan

1. Mengalokasikan blok port `127.0.0.1:28480-28489` secara terpusat: `28480` untuk Backend API dan WebSocket (`BACKEND_HOST_PORT`), `28481` untuk Frontend Vite dev server mode host (`VITE_DEV_PORT` di `frontend/.env`), `28482` untuk PostgreSQL 16 PostGIS (`POSTGRES_HOST_PORT`), `28483` untuk Redis (`REDIS_HOST_PORT`), `28485` untuk Mailpit SMTP (`MAILPIT_SMTP_PORT`), `28486` untuk Mailpit Web UI (`MAILPIT_WEB_PORT`), dan `28488` untuk reverse proxy Caddy HTTP (`CADDY_HTTP_PORT`). Port `28484`, `28487`, dan `28489` dicadangkan.
2. Mengikat seluruh publikasi port host di `docker-compose.yml` pada antarmuka `127.0.0.1` serta melepas pemetaan port `443:443` dari lingkungan pengembangan HTTP lokal.
3. Mengubah blok situs `caddy/Caddyfile` menjadi `:80` dan menambahkan penerusan rute `/swagger`, `/swagger/*`, serta `/uploads/*` ke `backend:8080` di samping `/api/*`, `/ws/*`, dan rute bawaan `frontend:5173`.
4. Menyelaraskan `backend` agar mendukung `HTTP_HOST` (`127.0.0.1` bawaan di host, `0.0.0.0` di kontainer Docker), meneruskan variabel lingkungan proxy serta `VITE_HMR_CLIENT_PORT` untuk `frontend`, dan membersihkan acuan layanan shared host maupun skrip inisialisasi agar mengacu penuh pada `docker compose up -d postgres redis mailpit`.

## Konsekuensi

Seluruh layanan stack pada repositori dapat dijalankan secara terisolasi tanpa berbenturan dengan port bawaan layanan lain di host. Pengembang yang masih memilih memakai layanan host terpisah di workstation tertentu tetap dapat menimpanya melalui berkas `.env` lokal masing-masing di luar Git tanpa memengaruhi konfigurasi bawaan repositori.

## Status Implementasi

Diterapkan pada repositori `workspace` (`docker-compose.yml`, `caddy/Caddyfile`, `.env.example`, `docs/CLI_CHEATSHEET.md`, `scripts/setup.sh`, `scripts/setup.ps1`), dilanjutkan penyelarasan terkait pada repositori `backend` dan `frontend`.
