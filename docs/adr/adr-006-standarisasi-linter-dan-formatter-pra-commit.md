# ADR-006: Standarisasi Linter dan Formatter Pra-Commit

**Tanggal:** 2026-10-14  
**Status:** Diterima

## Konteks

Kontribusi lintas layanan pada kode Go dan TypeScript React membutuhkan keseragaman gaya penulisan, deteksi kesalahan statis sejak dini, dan pencegahan konflik aturan antara linter kualitas kode serta alat pemformatan otomatis sebelum perubahan dikirim ke repositori.

## Alternatif

1. Peninjauan gaya kode secara manual pada Pull Request: bergantung pada ketelitian peninjau dan cenderung tidak konsisten.
2. Formatter otomatis tanpa linter statis: merapikan tampilan kode, tetapi tidak menangkap kesalahan logika maupun celah kerentanan statis.
3. Rangkaian linter statis dan formatter terstandar pra-commit per repositori layanan (terpilih).

## Keputusan

Mewajibkan seluruh pengembang dan kontributor menjalankan pemeriksaan linter serta formatter sebelum pengajuan commit di masing-masing repositori layanan:

1. Repositori `frontend`: menjalankan `npm run lint` (ESLint v9 Flat Config) untuk memastikan nol galat, lalu menjalankan `npm run format` (Prettier) hanya di akhir sebelum pengajuan commit dengan mengecualikan berkas `*.md` melalui `.prettierignore`.
2. Repositori `backend`: menjalankan perapian kode `gofmt -s -w .`, analisis statis `go vet ./...`, serta linter `golangci-lint run`.

## Konsekuensi

Seluruh kode yang diajukan pada Pull Request memiliki gaya seragam dan terhindar dari temuan dasar linter serta pemformatan ulang berkas Markdown yang tidak disengaja. Sebagai konsekuensi, setiap kontributor harus memastikan seluruh alat linter terpasang di lingkungan lokal dan menjalankan verifikasi sebelum commit.

## Status Implementasi

Konfigurasi aktif pada `backend/.golangci.yml` untuk layanan Go serta `frontend/eslint.config.js`, `frontend/.prettierrc`, dan `frontend/.prettierignore` untuk layanan React.
