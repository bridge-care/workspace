# ADR-003: Tiket Sekali Pakai untuk Handshake WebSocket

**Tanggal:** 2026-10-10  
**Status:** Diterima

## Konteks

Protokol koneksi WebSocket di peramban tidak mendukung pengiriman header `Authorization` secara langsung melalui API standar. Menempatkan token JWT pada parameter query URL WebSocket berisiko membocorkan kredensial sesi ke dalam log server, proksi balik, dan riwayat peramban.

## Alternatif

1. Token JWT pada URL query string: implementasi paling ringkas, tetapi mengekspos token autentikasi jangka panjang di catatan akses HTTP dan proksi.
2. Cookie autentikasi lintas origin: menyulitkan pengelolaan sesi di lingkungan banyak klien serta menambah kompleksitas perlindungan CSRF dan kebijakan SameSite.
3. Tiket acak sekali pakai berumur pendek di Redis (terpilih): mengganti pengiriman JWT di URL dengan tiket sementara yang langsung hangus setelah dipakai.

## Keputusan

Menyediakan endpoint `POST /api/v1/consultations/{id}/ws-ticket` yang menerbitkan tiket acak sekali pakai dengan masa berlaku 30 detik di Redis. Saat proses upgrade koneksi WebSocket berlangsung, server memvalidasi sekaligus menghapus tiket secara atomik memakai skrip Lua di Redis.

## Konsekuensi

Kredensial JWT utama tidak pernah muncul pada URL WebSocket maupun log akses proksi. Klien wajib melakukan satu kali permintaan HTTP terautentikasi sebelum membuka koneksi WebSocket, sehingga menambah satu langkah pertukaran jaringan pada awal sesi.

## Status Implementasi

Penerbitan tiket TTL 30 detik dan konsumsi atomik via skrip Lua Redis (`GET` lalu `DEL`) aktif pada `backend/internal/domain/consultation/handler.go`, `backend/internal/domain/consultation/service.go`, dan `backend/internal/domain/consultation/websocket.go`. Alur permintaan tiket dua tahap di sisi klien aktif pada `frontend/src/features/consultation/useConsultationSocket.ts`.
