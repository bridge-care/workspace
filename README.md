# Bridge Care

Bridge Care menyediakan telekonsultasi dokter, kunjungan perawat dan fisioterapis ke rumah, serta permintaan ambulans darurat. Repositori ini memuat Docker Compose, manifes Kubernetes lokal, dan Caddy untuk menjalankan sistem.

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

Siapkan Git, Docker Compose v2, dan OpenSSL untuk Bash, atau PowerShell 7 di Windows. Gunakan backend minimal commit `2af30b3`.

1. Clone ketiga repositori. `backend/` dan `frontend/` tetap repositori Git terpisah.

   ```bash
   git clone https://github.com/bridge-care/workspace.git bridge-care
   cd bridge-care
   git clone https://github.com/bridge-care/backend.git
   git clone https://github.com/bridge-care/frontend.git
   ```

2. Buat rahasia lokal. Gunakan `bash scripts/generate-secrets` atau `pwsh -File scripts/generate-secrets.ps1`. Skrip membuat `.env` bila belum ada dan mengisi nilai kosong tanpa mengganti rahasia yang sudah ada.
3. Isi `POSTGRES_ADMIN_PASSWORD`, `MIDTRANS_SERVER_KEY`, dan `MIDTRANS_CLIENT_KEY` di `.env`. Gunakan kunci Midtrans sandbox untuk pengembangan. Tanpa `MIDTRANS_CLIENT_KEY`, jendela Snap tidak dimuat. Untuk password database layanan yang diisi sendiri, pakai hanya huruf, angka, titik, garis bawah, tilde, dan tanda hubung. Jangan memasukkan `.env` ke Git. Mengubah password di `.env` setelah volume dibuat tidak mengganti password di PostgreSQL.
4. Jalankan susunan Docker Compose:

   ```bash
   docker compose up -d --build --wait
   curl http://127.0.0.1:28488/api/v1/health
   ```

5. Untuk database lokal baru dengan `APP_ENV=development` atau `test`, jalankan [seed per layanan di Compose](docs/CLI_CHEATSHEET.md#data-awal-di-docker-compose). Identity membuat akun `admin@bridgecare.id` dengan kata sandi yang dimasukkan saat diminta. Booking mengisi katalog, consultation mengisi jadwal dokter, dan ambulance mengisi area cakupan serta armada.
6. Buka <http://127.0.0.1:28488>. Jalankan `docker compose down` untuk menghentikan kontainer tanpa menghapus volume.

`postgres_services_data` berisi ketujuh database. Compose tidak memakai, menghapus, atau memigrasikan volume `postgres_data` lama. Lihat [panduan pemindahan data](docs/CLI_CHEATSHEET.md#pemindahan-data-monolith) bila data lama perlu dipertahankan.

## Kubernetes lokal dengan kind

Siapkan Docker dengan kontainer Linux, kubectl, dan Go 1.20 atau lebih baru. Pasang [kind v0.33.0](https://kind.sigs.k8s.io/docs/user/quick-start/#installation) atau jalankan:

```bash
go install sigs.k8s.io/kind@v0.33.0
```

Pakai `.env` yang sudah disiapkan di atas, lalu jalankan `bash scripts/kind-up` atau `pwsh -File scripts/kind-up.ps1` dari root workspace. Buka alamat yang dicetak dan periksa pod dengan `kubectl --kubeconfig "$HOME/.kube/bridgecare" -n bridgecare get pods`. Gunakan `bash scripts/kind-down` atau `go run scripts/kind.go down` dari PowerShell untuk menghapus klaster, termasuk data di PVC-nya. Data Compose tidak tersentuh.

Setelah pod siap, ikuti [perintah seed per layanan di kind](docs/CLI_CHEATSHEET.md#data-awal-di-kind) untuk mengisi database lokal baru dan membuat akun `admin@bridgecare.id`. Data dan akun di kind terpisah dari Compose.

Uji lokal di kind mencakup pembayaran booking, konsultasi, dan ambulans dengan simulasi Midtrans, chat WebSocket, isolasi database, serta NetworkPolicy. Skrip PowerShell, Midtrans sandbox, FCM, SMTP asli, dan TURN belum diuji.

Lihat [perintah kind](docs/CLI_CHEATSHEET.md#kubernetes-lokal-dengan-kind) untuk log, port-forward, konfigurasi `.env`, dan batas jaringan lokal.

## Alamat layanan Docker Compose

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
