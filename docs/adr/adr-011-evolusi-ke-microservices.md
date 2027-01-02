# ADR-011: Evolusi Workspace ke Microservices

**Tanggal:** 2027-01-01

**Status:** Diterima. Susunan layanan sudah diuji di Docker Compose dan Kubernetes lokal dengan kind. Monolith dihapus dari backend `main` pada commit `2af30b3`.

## Konteks

Workspace sebelumnya menjalankan satu API backend dan satu worker. Modular monolith sudah memakai event, saga pembayaran, dan proyeksi lokal sebelum proses dipisah. Pemisahan proses memberi ruang untuk mempelajari operasi layanan terdistribusi tanpa mengubah URL API publik. Rincian kepemilikan data dan kontrak event ditetapkan dalam [ADR-009 backend](https://github.com/bridge-care/backend/blob/main/docs/adr/adr-009-evolusi-ke-microservices.md).

## Alternatif

1. Mempertahankan modular monolith: lebih sedikit komponen, tetapi tidak melatih pengoperasian layanan terpisah.
2. Memindahkan layanan sekaligus ke Kubernetes: perubahan proses, jaringan, dan data harus diperiksa bersamaan.
3. Memisahkan proses di Docker Compose, lalu menjalankan susunan yang sama di Kubernetes lokal (terpilih).

## Keputusan

1. Jalankan tujuh layanan: identity, booking, consultation, ambulance, payment, notification, dan reporting. Kode tetap di satu repositori backend dan satu modul Go.
2. Sediakan database, role, dan migrasi per layanan pada satu server PostgreSQL. Salin data lama ke database pemiliknya dan pertahankan `bridgecare_db` selama peralihan.
3. Gunakan NATS JetStream untuk event lintas layanan dan OpenTelemetry untuk menelusuri alurnya. Batasi gRPC internal pada permintaan pembuatan transaksi dari booking, consultation, atau ambulance ke payment. Jangan buka port gRPC ke host.
4. Bagi rute publik lewat Caddy tanpa mengubah jalur yang dipanggil klien. Tabel ini menunjukkan kelompok rute, bukan aturan pencocokan Caddy.

| Layanan | Rute publik |
| :--- | :--- |
| identity | `/api/v1/auth/*`, `/api/v1/uploads/*`, `/api/v1/admin/providers` beserta turunannya, `/api/v1/health`, `/swagger` dan `/swagger/*` |
| booking | `/api/v1/services`, `/api/v1/providers` dan turunannya, `/api/v1/bookings` dan turunannya, `/api/v1/admin/services` dan turunannya |
| consultation | `/api/v1/doctors/*`, `/api/v1/consultations` dan turunannya, `/ws/consultations` |
| ambulance | `/api/v1/ambulance/*`, `/api/v1/admin/fleets` dan turunannya, `/ws/ambulance` |
| payment | `/api/v1/payments` dan turunannya, `/api/v1/admin/ledger-entries`, `/api/v1/admin/refunds` |
| notification | Tidak ada |
| reporting | `/api/v1/admin/metrics`, `/api/v1/admin/audit-logs` |

5. Jalankan kontainer hasil build di Docker Compose, lalu gunakan kind untuk Kubernetes lokal. Cloud, Terraform, staging, dan repo `infrastructure` di luar cakupan keputusan ini.

## Konsekuensi

- Satu server PostgreSQL, Redis, dan NATS masing-masing menjadi titik gagal bersama untuk instalasi lokal.
- Salinan data bisa tertinggal dan status pembayaran dapat berubah lebih dulu daripada status pesanan. Lihat [alur pembayaran](../SYSTEM_FLOWS.md#1-saga-pembayaran-dan-refund).
- Selama peralihan, Compose dan Caddy dapat dikembalikan ke susunan lama jika data yang ditulis setelah peralihan diselaraskan. Susunan monolith tidak lagi tersedia di `main`.

## Status Implementasi

Compose menjalankan tujuh layanan Go, PostgreSQL dengan database dan peran terpisah per layanan, NATS JetStream, serta Jaeger. Compose memakai `postgres_services_data` dan tidak memasang volume lama `postgres_data`. Caddy meneruskan rute HTTP dan WebSocket menurut pemiliknya; JWKS dan gRPC tetap di jaringan internal. Identity menyajikan Swagger jika diaktifkan.

Manifes Kustomize untuk kind menjalankan tujuh layanan yang sama, Caddy, frontend produksi, PostgreSQL, Redis, NATS, Jaeger, dan Mailpit. Payment memiliki dua replika. Identity memiliki satu replika dengan PVC lampiran. Lihat [panduan kind](../CLI_CHEATSHEET.md#kubernetes-lokal-dengan-kind).

Alur pembayaran booking, konsultasi, dan ambulans lulus dengan simulasi Midtrans di Compose. Pesan WebSocket, penerusan IP klien asli dan pembatasan laju per IP, isolasi peran PostgreSQL, pemulihan setelah payment, PostgreSQL, atau NATS berhenti, serta pemindahan data dengan republish juga lulus uji.

Di kind, pembayaran booking, konsultasi, dan ambulans dengan simulasi Midtrans, chat WebSocket, isolasi database, serta NetworkPolicy lulus uji. Pod payment dihapus saat 24 webhook masuk. Pengujian mencakup pod pemimpin relay dan satu penghapusan paksa. Ada 7 respons `502`; semua pengiriman ulang berhasil dan setiap pembayaran menghasilkan tepat satu `CREDIT`. PostgreSQL, Redis, NATS, dan identity pulih dalam 7-17 detik dengan data utuh.

Skrip PowerShell, Midtrans sandbox, FCM, SMTP asli, dan TURN belum diuji.
