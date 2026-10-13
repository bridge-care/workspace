# Alur Kerja Pelaksanaan Instruksi (Workflows Instruction)

Dokumen ini memetakan urutan kerja sistematis untuk konstruksi platform Bridge Care. Tiap blok kerja dieksekusi secara berurutan dan memerlukan verifikasi pengguna sebelum beralih ke urutan berikutnya.

## Blok 1: Fondasi Workspace Orchestrator
- Verifikasi keberadaan dan isolasi berkas `.gitignore`.
- Konfigurasi gateway lokal Caddy (`caddy/Caddyfile`).
- Konfigurasi variabel lingkungan `.env.example` dan `.env`.
- Konfigurasi manifest Docker Compose (`docker-compose.yml`) dan `Makefile`.
- Verifikasi inisialisasi Git dan remote origin repositori `workspace`.

## Blok 2: Inisialisasi Repositori Backend (Golang Modular Monolith)
- Inisialisasi repositori Git independen pada direktori `backend/`.
- Setup struktur direktori Go (`cmd/api/`, `cmd/worker/`, `internal/platform/`, `internal/<domain>/`).
- Setup manifest dependensi `go.mod` dan `Dockerfile`.
- Inisialisasi migrasi skema PostgreSQL (PostGIS, btree_gist, DDL tabel, exclusion constraints, triggers).
- Verifikasi konektivitas runtime basis data dan Redis.

## Blok 3: Inisialisasi Repositori Frontend (React 19 SPA)
- Inisialisasi repositori Git independen pada direktori `frontend/`.
- Setup Vite, React 19, TypeScript Strict Mode, Tailwind CSS, TanStack Query v5, Zustand, dan Leaflet.js.
- Setup `frontend/Dockerfile`.
- Implementasi token desain sesuai `frontend/docs/UI_GUIDELINES.md`.
- Verifikasi build lokal dan dev server melalui reverse proxy Caddy.

## Blok 4: Logika Domain Inti & Penguncian Konkurensi
- Implementasi domain autentikasi (JWT + cookie HTTP-only).
- Implementasi reservasi Home Care dengan proteksi Redis soft-lock dan PostgreSQL exclusion constraint.
- Implementasi webhook pembayaran Midtrans, verifikasi hash SHA-512, tabel idempotensi, dan kompensasi late-webhook.
- Implementasi background worker reconciler pesanan kedaluwarsa.

## Blok 5: Mesin Telekonsultasi & Real-Time Gateway
- Implementasi penerbitan tiket sekali pakai (`POST /api/v1/consultations/{id}/ws-ticket`).
- Implementasi gateway WebSocket dengan validasi Lua atomik pada Redis.
- Implementasi Redis Pub/Sub untuk pertukaran pesan chat dan sinyal WebRTC SDP.
- Implementasi worker pemantau durasi sesi 30 menit.

## Blok 6: Logistik Ambulans & Geospasial
- Implementasi validasi poligon koordinat penjemputan.
- Implementasi algoritma alokasi armada via `SELECT ... FOR UPDATE SKIP LOCKED` dengan fallback Haversine.
- Implementasi tracking posisi armada dan antarmuka peta Leaflet.

## Blok 7: Infrastruktur Cloud, CI/CD Pipeline & Kesiapan Produksi
- Inisialisasi repositori Git independen pada direktori `infrastructure/`.
- Setup Infrastructure as Code (Terraform / OpenTofu) untuk provisioning resource basis data PostgreSQL PostGIS, cluster Redis, dan relay Coturn WebRTC.
- Setup template pipeline continuous integration & delivery (CI/CD GitHub Actions) lintas repositori `backend` dan `frontend`.
- Setup reverse proxy produksi dan manajemen sertifikat SSL otomatis.
- Verifikasi deployment staging dan uji integrasi sistem terdistribusi.

