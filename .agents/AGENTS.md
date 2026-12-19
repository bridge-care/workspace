# Master Workspace Agent Context & Operating Instructions

## Repository: bridge-care/workspace

Dokumen ini mendefinisikan instruksi operasional untuk AI Agent yang bekerja di tingkat root orchestrator meta-repository `bridge-care/workspace`.

### 1. Prinsip Operasional Orchestrator

1. Root workspace adalah orchestrator independen dan bukan monorepo tunggal bersatu secara Git commit history.
2. Direktori `backend/`, `frontend/`, dan `infrastructure/` merupakan clone repositori terpisah yang wajib diabaikan oleh `.gitignore` di tingkat root.
3. Dilarang melakukan commit kode internal service (`backend/` atau `frontend/`) ke dalam repositori `workspace`.
4. Seluruh interaksi antar-layanan diorkestrasi langsung melalui `docker-compose.yml` dan reverse proxy Caddy (`caddy/Caddyfile`).
5. Protokol Percabangan Git Workspace: Seluruh pekerjaan orkestrator (`docker-compose.yml`, `caddy/Caddyfile`, konfigurasi lingkungan, skrip, dan dokumentasi root) wajib diisolasi pada branch fitur terpisah dan digabungkan ke `main` melalui Pull Request sesuai aturan proteksi cabang organisasi.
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

### 5. Protokol Notifikasi Kredensial & Variabel Lingkungan Sensitif

1. Setiap kali modul baru membutuhkan kredensial pihak ketiga (seperti Midtrans Server/Client Key, JWT Secret, atau API token eksternal), Agent WAJIB secara proaktif memberikan instruksi eksplisit kepada pengguna untuk mengisi variabel tersebut secara manual pada berkas `.env`.
2. Agent dilarang mengasumsikan nilai rahasia atau menuliskan kredensial privat ke dalam repositori Git.
3. Berkas `.env.example` wajib selalu disinkronkan secara paralel dengan nilai contoh yang valid.

### 6. Protokol Kepatuhan Linter, Analisis Kualitas Kode, & Formatter Pra-Commit

Agent WAJIB mematuhi dan menjalankan verifikasi linter, analisis statis, serta perapian kode (formatting) pada berkas yang dimodifikasi sebelum meminta izin commit atau menyajikan rekomendasi Git commit kepada pengguna:

#### 6.1 Protokol Repositori Frontend (`frontend/`)
1. Wajib menjalankan analisis linter menggunakan ESLint v9 Flat Config dan memastikan zero error:
```bash
npm run lint
```
2. Wajib menjalankan formatter Prettier sesaat sebelum pengajuan commit:
```bash
npm run format
```
3. Formatter Prettier dilarang dieksekusi di tengah proses pengerjaan; eksekusi dilakukan di akhir sebelum pengajuan izin commit.
4. Berkas dokumentasi Markdown (`*.md`) dilarang diformat via Prettier dan wajib diabaikan melalui `.prettierignore`.

#### 6.2 Protokol Repositori Backend (`backend/`)
1. Wajib menjalankan perapian kode idiomatis Go:
```bash
gofmt -s -w .
```
2. Wajib menjalankan analisis statis bawaan Go:
```bash
go vet ./...
```
3. Wajib memverifikasi kepatuhan linter kualitas dan keamanan kode dengan pembatasan konkurensi CPU:
```bash
GOMAXPROCS=4 golangci-lint run --concurrency=2
```
4. Eksekusi pengujian lokal di host mengikuti profil kapasitas terhitung (kondisi normal 8 thread: `GOMAXPROCS=4`, `-p 2 -parallel 2`). Jangan menurunkan konkurensi di bawah profil terhitung tanpa alasan terukur. Jalankan ulang paket gagal/terdampak lebih dulu, lalu jalankan suite penuh dengan `-race` sekali sebagai gerbang akhir sebelum PR:
```bash
GOMAXPROCS=4 go test -p 2 -parallel 2 -race ./internal/... ./cmd/...
```
Bila memakai `TEST_DATABASE_URL` dan `TEST_REDIS_URL` shared lokal yang diekspor eksplisit (tanpa auto-load `.env`), setel `-p 1`; uji migrasi/rollback skema wajib memakai `SetupIsolatedTestEnv`.
5. Dilarang menuliskan komentar dalam bentuk apa pun di dalam codeblock.

#### 6.3 Syarat Mutlak Pra-Commit
Dilarang menyajikan instruksi commit atau meminta persetujuan commit kepada pengguna sebelum seluruh rangkaian linter dan formatter di atas lolos verifikasi tanpa kendala.