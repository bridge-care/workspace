# ADR-010: Alokasi Port dan Isolasi Docker Compose

**Tanggal:** 2026-12-19
**Status:** Diterima

## Konteks

Port bawaan PostgreSQL, Redis, Mailpit, dan Vite sering dipakai proyek lain. Caddy harus melayani HTTP lokal tanpa mengarahkan browser ke port HTTPS `443`. Setelah backend dipisah, alamat publik API dan WebSocket tetap berada di Caddy.

## Alternatif

1. Memakai port bawaan dan kontainer bersama. Konfigurasi bergantung pada layanan di host dan rentan bentrok.
2. Memakai blok port khusus Bridge Care dan memublikasikan hanya antarmuka yang diperlukan (terpilih).

## Keputusan

Blok `28480-28499` dicadangkan untuk Bridge Care. Port yang dipublikasikan ke host terikat ke `127.0.0.1`. Nomor dalam blok yang hanya dipakai di jaringan Compose tidak dipublikasikan.

| Port | Lingkup | Pemakaian |
| :--- | :--- | :--- |
| `28480` | Host, di luar Compose | API monolith untuk pengembangan lama; tidak dipublikasikan Compose |
| `28481` | Host, di luar Compose | Vite mode host (`VITE_DEV_PORT`) |
| `28482` | Host | PostgreSQL (`POSTGRES_HOST_PORT`) |
| `28483` | Host | Redis (`REDIS_HOST_PORT`) |
| `28484` | Host, opsional | Cadangan NATS jika relay host membutuhkan akses; tidak dipublikasikan secara bawaan |
| `28485` | Host | Mailpit SMTP (`MAILPIT_SMTP_PORT`) |
| `28486` | Host | Mailpit UI (`MAILPIT_WEB_PORT`) |
| `28487` | Host | Jaeger UI (`JAEGER_UI_PORT`); penerima OTLP tetap internal |
| `28488` | Host | Caddy HTTP (`CADDY_HTTP_PORT`) |
| `28489` | Internal | Notification HTTP |
| `28490` | Internal | Reporting HTTP |
| `28491` | Internal | Payment HTTP |
| `28492` | Internal | Payment gRPC |
| `28493` | Internal | Ambulance HTTP |
| `28494` | Internal | Consultation HTTP |
| `28495` | Internal | Booking HTTP |
| `28496` | Internal | Identity HTTP dan JWKS |
| `28497` | Host | Pilihan pertama API Kubernetes kind; juga dipakai pemulihan Compose jika bebas |
| `28498-28499` | Host | Cadangan kind bila port API Kubernetes atau Caddy yang dipilih lebih dulu sedang terpakai |

Caddy mendengarkan HTTP pada port `80` di kontainer dan meneruskan rute secara selektif. Vite memakai Caddy sebagai target proxy dan port host Caddy untuk HMR. NATS memakai `4222` dan frontend memakai `5173` di dalam Compose; kedua port tersebut tidak dipublikasikan langsung.

Kind memilih satu port loopback untuk Caddy (`28488`, lalu `28498` atau `28499`) dan satu untuk API Kubernetes (`28497`, lalu `28498` atau `28499`). NodePort Caddy `30488` hanya dipakai di dalam kontainer node kind. PostgreSQL, Redis, Jaeger, dan Mailpit kind tidak dipublikasikan ke host; gunakan port-forward sesuai kebutuhan.

## Konsekuensi

Pengembang dapat menjalankan proyek lain yang memakai port bawaan. Akses HTTP layanan melalui Caddy memakai satu origin, sehingga URL API, WebSocket, dan HMR tidak perlu beralih ke port layanan.

## Status Implementasi

Alokasi tercantum di `docker-compose.yml`, `.env.example`, dan [panduan perintah](../CLI_CHEATSHEET.md). Susunan penuh 14 kontainer sudah diuji, termasuk penerusan IP klien asli dan pembatasan laju per IP lewat Caddy.
