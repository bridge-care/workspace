# Master Workspace Agent Context & Operating Instructions

## Repository: bridge-care/workspace

Dokumen ini mendefinisikan instruksi operasional untuk AI Agent yang bekerja di tingkat root orchestrator meta-repository `bridge-care/workspace`.

### 1. Prinsip Operasional Orchestrator

1. Root workspace adalah orchestrator independen dan bukan monorepo tunggal bersatu secara Git commit history.
2. Direktori `backend/`, `frontend/`, dan `infrastructure/` merupakan clone repositori terpisah yang wajib diabaikan oleh `.gitignore` di tingkat root.
3. Dilarang melakukan commit kode internal service (`backend/` atau `frontend/`) ke dalam repositori `workspace`.
4. Seluruh interaksi antar-layanan diorkestrasi langsung melalui `docker-compose.yml` dan reverse proxy Caddy (`caddy/Caddyfile`).
5. Pengecualian Protokol Percabangan Git: Khusus repositori meta `workspace`, protokol pembuatan branch baru (`feat/...`, `bugfix/...`) ditiadakan. Seluruh pekerjaan orkestrator (`docker-compose.yml`, `caddy/Caddyfile`, konfigurasi lingkungan, skrip, dan dokumentasi root) dikerjakan langsung pada branch utama (`main`) tanpa konfirmasi pembuatan branch baru.
6. Isolasi Protokol Percabangan Service: Kewajiban isolasi fitur pada branch terpisah dan alur Pull Request tetap berlaku penuh untuk repositori layanan (`backend/` dan `frontend/`).

### 2. Aturan Invarian Sistem Bridge Care

Setiap modifikasi atau eksekusi perintah wajib menjaga invarian berikut:

- Concurrency Invariant: Penjadwalan home care dilarang menimbulkan irisan rentang waktu layanan (`booking_period`) untuk penyedia layanan yang sama (`healthcare_provider_id`).
- Security Invariant: Token autentikasi JWT dilarang diekspos pada URL query string saat inisiasi koneksi WebSocket. Seluruh koneksi real-time wajib menggunakan tiket sekali pakai berumur 30 detik (`POST /api/v1/consultations/{id}/ws-ticket`).
- Idempotency Invariant: Pemrosesan callback Midtrans wajib bersifat idempoten dengan verifikasi hash SHA-512 dan verifikasi kesesuaian nilai nominal (`gross_amount == total_amount`).
- Logistic Invariant: Alokasi unit ambulans wajib atomic (`FOR UPDATE SKIP LOCKED`) dan dibatasi oleh poligon koordinat operasional terlayani.

### 3. Panduan Lingkungan Eksekusi & Siklus Validasi Kontainer

Setiap instruksi CLI memiliki waktu eksekusi, prasyarat, dan urgensi yang berbeda. Dilarang menjalankan perintah tanpa memenuhi prasyarat kesiapan berkas terkait.

#### 3.1 Prosedur Inisialisasi Konfigurasi Lokal
- **Perintah:**
```bash
cp .env.example .env
```
- **Kapan Dijalankan:** Tepat 1 kali di awal setup workspace lokal baru sebelum kontainer apa pun dinyalakan.
- **Tujuan Teknis:** Menyediakan variabel lingkungan lokal (koneksi PostgreSQL, Redis, kunci JWT, Midtrans key).
- **Status Keharusan:** **Wajib.** Menjalankan kontainer tanpa berkas `.env` akan memicu kegagalan startup layanan.

#### 3.2 Prosedur Unduh Image Eksternal (Third-Party Images)
- **Perintah:**
```bash
docker compose pull postgres redis caddy
```
- **Kapan Dijalankan:** Setelah berkas `.env` siap dan sebelum kontainer database/proxy dijalankan pertama kali.
- **Tujuan Teknis:** Mengunduh image resmi `postgis/postgis:16`, `redis:7.2`, dan `caddy:2.8` dari registry Docker Hub.
- **Status Keharusan:** **Opsional.** Menghindari jeda unduh saat kontainer pertama kali diaktifkan.

#### 3.3 Prosedur Kompilasi Image Aplikasi Lokal
- **Perintah:**
```bash
docker compose build
```
- **Kapan Dijalankan:** Hanya setelah berkas `backend/Dockerfile` dan `frontend/Dockerfile` beserta kode program awal selesai dibuat. Dijalankan ulang setiap kali terdapat penambahan dependensi (`go.mod`, `package.json`) atau perubahan berkas `Dockerfile`.
- **Status Keharusan Saat Ini:** **Dilarang dijalankan sekarang.** Saat ini subdirektori `backend` dan `frontend` belum memiliki `Dockerfile` maupun kode aplikasi. Menjalankan perintah ini sekarang akan menghasilkan error build failure.

#### 3.4 Prosedur Menjalankan Layanan Kontainer
- **Menjalankan Seluruh Stack (Lengkap):**
```bash
docker compose up -d
```
  - *Kapan Dijalankan:* Saat seluruh service (backend API, worker, frontend, postgres, redis, caddy) siap diuji secara end-to-end terintegrasi.
- **Menjalankan Hanya Layanan Dependensi Dasar (Database & Cache):**
```bash
docker compose up -d postgres redis
```
  - *Kapan Dijalankan:* Saat developer ingin mulai mengembangkan backend secara lokal di terminal host tanpa menunggu frontend/worker siap.

#### 3.5 Prosedur Pemeriksaan Status & Verifikasi Kesehatan
- **Perintah:**
```bash
docker compose ps
```
- **Kapan Dijalankan:** Segera setelah menjalankan instruksi `docker compose up -d` untuk memverifikasi bahwa kontainer berstatus `Up` (bukan `Exited` atau `Restarting`).

#### 3.6 Prosedur Pemantauan Log & Debugging
- **Perintah:**
```bash
docker compose logs -f caddy backend postgres redis
```
- **Kapan Dijalankan:** Saat sesi pengembangan aktif untuk meninjau kueri SQL, output error runtime, handshake WebSocket, atau inspeksi callback Midtrans secara real-time.

### 4. Perintah Automasi Penghentian & Pembersihan

- **Menghentikan Kontainer Tanpa Menghapus Data:**
```bash
docker compose down
```
  - *Kapan Dijalankan:* Saat jam kerja berakhir atau ingin mengistirahatkan resource CPU/RAM mesin lokal. Volume data PostgreSQL (`postgres_data`) dan Redis (`redis_data`) tetap persisten.

- **Pembersihan Total Volume & Orphan Containers:**
```bash
docker compose down -v --remove-orphans
```
  - *Kapan Dijalankan:* Hanya saat ingin mereset total basis data ke kondisi awal kosong (zero-state) untuk pengujian bootstrap ulang.
  - *Peringatan:* Menghapus seluruh tabel dan rekaman data di PostgreSQL dan Redis.