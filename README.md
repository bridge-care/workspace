# Bridge Care

Bridge Care adalah platform layanan kesehatan untuk telekonsultasi dokter, kunjungan perawat dan fisioterapis ke rumah, serta permintaan ambulans darurat. Repositori ini memuat konfigurasi untuk menjalankan seluruh sistem di komputer lokal dan dokumentasi lintas layanan.

## Fitur utama

- **Telekonsultasi:** obrolan dan panggilan video dengan dokter, maksimal 30 menit per sesi, dilanjutkan ringkasan medis dan resep elektronik.
- **Home care:** pemesanan perawat atau fisioterapis berdasarkan slot waktu. Slot dikunci 15 menit selama pembayaran.
- **Ambulans:** armada terdekat ditugaskan otomatis, dan posisinya dapat dipantau di peta.
- **Pembayaran:** Midtrans Snap, pencatatan ledger, dan penanganan pembayaran yang terlambat.
- **Administrasi:** verifikasi tenaga kesehatan, katalog layanan, armada, refund, metrik, dan jejak audit.

## Susunan repositori

| Repositori | Isi |
| :--- | :--- |
| [workspace](https://github.com/bridge-care/workspace) | Docker Compose, Caddy, dan dokumentasi lintas layanan |
| [backend](https://github.com/bridge-care/backend) | API, WebSocket, dan worker berbasis Go |
| [frontend](https://github.com/bridge-care/frontend) | Aplikasi web React 19 |

`backend` dan `frontend` di-clone ke dalam folder `workspace`, tetapi masing-masing tetap repositori Git tersendiri.

```mermaid
flowchart LR
    Browser --> Caddy
    Caddy --> Frontend
    Caddy --> API["Backend API"]
    API --> PostgreSQL
    API --> Redis
    Worker["Backend worker"] --> PostgreSQL
    Worker --> Redis
    API --> Midtrans
```

Backend saat ini berupa modular monolith: semua domain berjalan dalam satu API dan satu worker.

## Menjalankan secara lokal

Prasyarat: Git serta Docker dengan Docker Compose v2.

1. Clone ketiga repositori.

   ```bash
   git clone https://github.com/bridge-care/workspace.git bridge-care
   cd bridge-care
   git clone https://github.com/bridge-care/backend.git
   git clone https://github.com/bridge-care/frontend.git
   ```

2. Siapkan berkas konfigurasi. Skrip setup membuat `.env` dengan password PostgreSQL acak dan mengunduh image. Di Windows, jalankan `scripts/setup.ps1`.

   ```bash
   cp backend/.env.example backend/.env
   cp frontend/.env.example frontend/.env
   bash scripts/setup.sh
   ```

   Bila mengisi `POSTGRES_PASSWORD` sendiri, pakai huruf dan angka saja. Setelah volume database dibuat, mengganti nilai ini di `.env` tidak mengganti password di PostgreSQL, sehingga API gagal tersambung. Simpan `.env` selama volumenya masih dipakai.

3. Bangun dan nyalakan seluruh layanan. Build pertama memerlukan waktu lebih lama karena mengunduh image dan dependency.

   ```bash
   docker compose up -d --build
   ```

4. Tunggu sampai health check merespons, lalu isi data contoh. Saat pertama dinyalakan, API mengompilasi kode selama beberapa menit dan belum menerima permintaan.

   ```bash
   curl http://127.0.0.1:28480/api/v1/health
   docker compose exec backend go run cmd/seed/main.go
   ```

5. Buka <http://127.0.0.1:28488>.

Hentikan layanan dengan `docker compose down`. Data tetap tersimpan di volume Docker.

### Akun contoh

Semua akun memakai kata sandi dari `USER_DEFAULT_PASSWORD` di `backend/.env`.

| Peran | Email |
| :--- | :--- |
| Pasien | `sarah.santoso@bridgecare.id` |
| Dokter | `doctor.handoko@bridgecare.id` |
| Perawat | `nurse.ratna@bridgecare.id` |
| Fisioterapis | `physio.bambang@bridgecare.id` |
| Pengemudi ambulans | `driver.agus@bridgecare.id` |
| Dispatcher | `dispatcher.rina@bridgecare.id` |
| Admin | `admin@bridgecare.id` |

Akun ini hanya untuk pengembangan lokal.

### Pembayaran Midtrans

Tanpa kunci Midtrans, backend membuat token pembayaran tiruan dan halaman Snap tidak dapat dipakai. Untuk mencoba Snap, isi kunci **sandbox** pada `MIDTRANS_SERVER_KEY` dan `MIDTRANS_CLIENT_KEY` di `backend/.env`, serta `VITE_MIDTRANS_CLIENT_KEY` di `frontend/.env`. Jangan menyimpan kunci di Git.

## Alamat layanan

Semua port hanya terbuka di `127.0.0.1` dan dapat diubah lewat `.env`.

| Layanan | Alamat | Variabel |
| :--- | :--- | :--- |
| Aplikasi web lewat Caddy | <http://127.0.0.1:28488> | `CADDY_HTTP_PORT` |
| Backend API | <http://127.0.0.1:28480> | `BACKEND_HOST_PORT` |
| Dokumentasi API | <http://127.0.0.1:28488/swagger> | `CADDY_HTTP_PORT` |
| Kotak masuk email uji | <http://127.0.0.1:28486> | `MAILPIT_WEB_PORT` |
| PostgreSQL | `127.0.0.1:28482` | `POSTGRES_HOST_PORT` |
| Redis | `127.0.0.1:28483` | `REDIS_HOST_PORT` |
| SMTP uji | `127.0.0.1:28485` | `MAILPIT_SMTP_PORT` |

## Dokumentasi

- [Kebutuhan produk dan aturan bisnis](PRD.md)
- [Alur sistem](docs/SYSTEM_FLOWS.md)
- [Rencana implementasi](docs/IMPLEMENTATION_PLAN.md)
- [Keputusan arsitektur](docs/adr/)
- [Perintah harian](docs/CLI_CHEATSHEET.md)
- [Masalah yang diketahui](docs/KNOWN_ISSUES.md)
- [Glosarium](docs/GLOSSARY.md)
- [Catatan perubahan](CHANGELOG.md)

Panduan pengembangan dan pengujian tiap aplikasi ada di README [backend](https://github.com/bridge-care/backend#readme) dan [frontend](https://github.com/bridge-care/frontend#readme).
