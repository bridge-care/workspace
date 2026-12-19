---
name: golang-modular-service
description: Panduan konstruksi paket domain modular monolith Golang menggunakan chi router, validasi dependensi internal, dan penegakan batas presisi data numerik.
---

# Golang Modular Service Skill

Skill ini mengatur konstruksi layanan backend Golang berbasis Clean Modular Monolith pada direktori backend.

## Aturan Arsitektur Paket

1. Seluruh paket domain ditempatkan pada direktori internal.
2. Dilarang membuat dependensi melingkar antarpaket domain.
3. Komunikasi antardomain dilakukan melalui kontrak antarmuka publik atau pertukaran data domain transfer object.
4. Router HTTP wajib menggunakan go-chi/chi/v5 dengan standar http.HandlerFunc.

## Batasan Tipe Data dan Nilai Finansial

1. Dilarang menggunakan float64 untuk representasi moneter dan finansial.
2. Seluruh kalkulasi tarif, saldo, dan tagihan wajib menggunakan tipe desimal bertingkat presisi tetap dua digit.
3. Nilai masukan dari request body wajib divalidasi sebelum dialirkan ke domain logic.

## Verifikasi Kualitas Statis dan Batasan CPU Lokal

Jalankan rangkaian pemeriksaan berikut dengan pembatasan penggunaan core CPU agar host lokal bersama kontainer Docker tetap responsif (`GOMAXPROCS=4` dan `--concurrency=2`):

```bash
gofmt -s -w .
go vet ./...
GOMAXPROCS=4 golangci-lint run --concurrency=2
GOMAXPROCS=4 go test -p 2 -parallel 2 -v -race ./internal/...
```

Bila pengujian memakai `TEST_DATABASE_URL` dan `TEST_REDIS_URL` shared lokal, setel `-p 1` agar tidak terjadi bentrok pembersihan basis data antarpaket. Perintah di atas memformat sintaksis Go, menjalankan analisis statis compiler, mengevaluasi aturan linter secara hemat CPU, serta mengeksekusi pengujian tanpa membanjiri seluruh core prosesor.

Rujukan teknis pola domain dan implementasi router Chi tersedia pada berkas [ARCHITECTURE.md](./reference/ARCHITECTURE.md).
