# Bridge Care

Bridge Care menyediakan telekonsultasi dokter, kunjungan perawat dan fisioterapis ke rumah, serta permintaan ambulans darurat. Repositori ini memuat Docker Compose dan Caddy untuk menjalankan sistem secara lokal.

## Fitur utama

- Telekonsultasi: obrolan dan panggilan video dokter hingga 30 menit, serta ringkasan medis dan resep elektronik.
- Home care: pemesanan jadwal perawat atau fisioterapis. Slot dikunci 15 menit selama pembayaran.
- Ambulans: penugasan armada dan pemantauan posisi di peta.
- Pembayaran: Midtrans Snap, ledger finansial, dan penanganan pembayaran terlambat.
- Administrasi: verifikasi tenaga kesehatan, katalog layanan, armada, refund, metrik, dan jejak audit.

## Susunan repositori

| Repositori | Isi |
| :--- | :--- |
| [workspace](https://github.com/bridge-care/workspace) | Docker Compose, Caddy, dan dokumentasi lintas layanan |
| [backend](https://github.com/bridge-care/backend) | API, WebSocket, migrasi, dan proses layanan Go |
| [frontend](https://github.com/bridge-care/frontend) | Aplikasi web React 19 |

Caddy meneruskan API dan WebSocket ke identity, booking, consultation, ambulance, payment, dan reporting. Notification mengonsumsi event dan tidak punya rute publik. Ketujuh layanan memakai database terpisah pada satu PostgreSQL dan bertukar event lewat NATS JetStream. Payment menerima permintaan pembuatan tagihan melalui gRPC internal. Jejak antar layanan dikirim ke Jaeger.

## Menjalankan secara lokal

Siapkan Git, Docker Compose v2, dan OpenSSL untuk Bash, atau PowerShell 7 di Windows. Gunakan backend minimal commit `69e7ff5`.

1. Clone ketiga repositori. `backend/` dan `frontend/` tetap repositori Git terpisah.

   ```bash
   git clone https://github.com/bridge-care/workspace.git bridge-care
   cd bridge-care
   git clone https://github.com/bridge-care/backend.git
   git clone https://github.com/bridge-care/frontend.git
   ```

2. Buat rahasia lokal. Gunakan `bash scripts/generate-secrets` atau `pwsh -File scripts/generate-secrets.ps1`. Skrip membuat `.env` bila belum ada dan mengisi nilai kosong tanpa mengganti rahasia yang sudah ada.
3. Isi `POSTGRES_ADMIN_PASSWORD` dan `MIDTRANS_SERVER_KEY` di `.env`. Gunakan kunci Midtrans sandbox untuk pengembangan. Untuk password database layanan yang diisi sendiri, pakai hanya huruf, angka, titik, garis bawah, tilde, dan tanda hubung. Jangan memasukkan `.env` ke Git. Mengubah password di `.env` setelah volume dibuat tidak mengganti password di PostgreSQL.
4. Jalankan susunan Docker Compose:

   ```bash
   docker compose up -d --build --wait
   curl http://127.0.0.1:28488/api/v1/health
   ```

5. Buka <http://127.0.0.1:28488>. Jalankan `docker compose down` untuk menghentikan kontainer tanpa menghapus volume.

`postgres_services_data` berisi ketujuh database. Compose tidak memakai, menghapus, atau memigrasikan volume `postgres_data` lama. Lihat [panduan pemindahan data](docs/CLI_CHEATSHEET.md#pemindahan-data-monolith) bila data lama perlu dipertahankan. Skrip seeder monolith tidak dijalankan pada susunan ini.

## Alamat layanan

| Layanan | Alamat | Variabel |
| :--- | :--- | :--- |
| Aplikasi web, API, dan WebSocket | <http://127.0.0.1:28488> | `CADDY_HTTP_PORT` |
| Swagger | <http://127.0.0.1:28488/swagger> | `CADDY_HTTP_PORT` |
| Jaeger | <http://127.0.0.1:28487> | `JAEGER_UI_PORT` |
| Kotak masuk email uji | <http://127.0.0.1:28486> | `MAILPIT_WEB_PORT` |
| PostgreSQL | `127.0.0.1:28482` | `POSTGRES_HOST_PORT` |
| Redis | `127.0.0.1:28483` | `REDIS_HOST_PORT` |
| SMTP uji | `127.0.0.1:28485` | `MAILPIT_SMTP_PORT` |

Port HTTP layanan, gRPC, NATS, JWKS, dan penerima OTLP hanya tersedia di jaringan Compose. Notification memakai Mailpit secara bawaan. Untuk SMTP lain, isi `SMTP_HOST`, `SMTP_PORT`, dan `SMTP_FROM_EMAIL`; isi `SMTP_USER` dan `SMTP_PASSWORD` berpasangan bila server memerlukan autentikasi. Firebase opsional: pasang berkas kredensial hanya-baca pada kontainer notification lewat konfigurasi Compose lokal dan gunakan path kontainer untuk `FIREBASE_CREDENTIALS_FILE`.

Panduan pengembangan dan pengujian masing-masing aplikasi ada di README [backend](https://github.com/bridge-care/backend#readme) dan [frontend](https://github.com/bridge-care/frontend#readme).
