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

## Verifikasi Kualitas Statis

Jalankan rangkaian pemeriksaan berikut sebelum kode diserahkan untuk integrasi:

```bash
gofmt -s -w .
go vet ./...
golangci-lint run
```

Perintah di atas memformat sintaksis Go, menjalankan analisis statis compiler, serta mengevaluasi aturan linter.

Rujukan teknis pola domain dan implementasi router Chi tersedia pada berkas [ARCHITECTURE.md](./reference/ARCHITECTURE.md).
