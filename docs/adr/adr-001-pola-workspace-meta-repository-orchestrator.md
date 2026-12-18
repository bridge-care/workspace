# ADR-001: Pola Workspace Meta-Repository Orchestrator

**Tanggal:** 2026-10-10  
**Status:** Diterima

## Konteks

Platform Bridge Care membutuhkan isolasi kode dan riwayat Git terpisah untuk layanan `backend`, `frontend`, dan `infrastructure`, namun pengembang tetap memerlukan mekanisme orkestrasi lokal satu pintu untuk menjalankan basis data, cache, dan reverse proxy secara bersamaan.

## Alternatif

1. Monorepo tunggal: menyatukan seluruh layanan dalam satu riwayat commit Git sehingga memicu kopling antarlayanan dan menyulitkan pemisahan kontrol akses.
2. Repositori lepas tanpa orkestrator root: menjaga pemisahan layanan secara penuh, tetapi memaksa pengembang menyinkronkan berkas Compose dan jaringan kontainer secara manual di luar repositori.
3. Pola meta-repository orchestrator (terpilih): menempatkan `workspace` sebagai repositori orkestrasi tingkat atas yang mengabaikan subdirektori repositori layanan lewat `.gitignore`.

## Keputusan

Menerapkan repositori root `workspace` khusus untuk konfigurasi `docker-compose.yml`, konfigurasi reverse proxy pada `caddy/Caddyfile`, variabel lingkungan contoh, skrip bantu, dan dokumentasi tingkat sistem. Subdirektori `backend/`, `frontend/`, dan `infrastructure/` dikelola sebagai clone repositori Git mandiri dan dikecualikan dari pelacakan Git di `.gitignore` root.

## Konsekuensi

Riwayat commit, hak akses, dan siklus rilis antarlayanan terpisah sepenuhnya sementara pengembangan lokal tetap berjalan lewat satu konfigurasi kontainer terpadu. Sebagai konsekuensi, pengembang wajib menjalankan operasi Git secara terpisah di masing-masing direktori repositori terkait.

## Status Implementasi

Terimplementasi pada berkas `.gitignore`, `docker-compose.yml`, dan `caddy/Caddyfile` di repositori `workspace`. Subdirektori `backend/` dan `frontend/` beroperasi sebagai repositori Git terpisah yang terhubung ke remote masing-masing di GitHub.
