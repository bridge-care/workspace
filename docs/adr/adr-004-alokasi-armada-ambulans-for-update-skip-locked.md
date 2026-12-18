# ADR-004: Alokasi Armada Ambulans via FOR UPDATE SKIP LOCKED

**Tanggal:** 2026-10-10  
**Status:** Diterima

## Konteks

Penugasan darurat ambulans dapat terjadi secara bersamaan untuk beberapa pasien pada wilayah geografis yang berdekatan. Tanpa pengendalian konkurensi pada baris data armada, dua transaksi berisiko mengalokasikan unit ambulans yang sama atau saling menunggu kunci baris hingga memicu timeout.

## Alternatif

1. Penguncian baris dengan `SELECT FOR UPDATE` biasa: mencegah alokasi ganda, tetapi memaksa transaksi kedua menunggu transaksi pertama selesai sebelum memeriksa armada berikutnya.
2. Optimistic locking berbasis versi baris: menghindari penguncian di tingkat pembacaan, namun menghasilkan tingkat kegagalan dan pengulangan transaksi yang tinggi saat beban panggilan darurat meningkat.
3. Seleksi non-blocking memakai `FOR UPDATE SKIP LOCKED` (terpilih): menjaga alokasi atomik sekaligus melewati baris armada yang sedang diproses transaksi lain.

## Keputusan

Menjalankan pemilihan unit ambulans terdekat yang berstatus `AVAILABLE` dengan klausa `FOR UPDATE SKIP LOCKED` di dalam transaksi basis data. Apabila seluruh unit terdekat sedang terkunci atau tidak tersedia, layanan mengembalikan status `NO_FLEET_AVAILABLE`.

## Konsekuensi

Transaksi pengiriman ambulans yang berlangsung bersamaan tidak saling memblokir dan langsung beralih ke unit tersedia berikutnya secara atomik. Sebagai konsekuensi, permintaan pada kondisi seluruh armada terkunci sementara akan langsung menerima status `NO_FLEET_AVAILABLE` alih-alih menunggu antrean kunci selesai.

## Status Implementasi

Kueri `FOR UPDATE SKIP LOCKED` beserta penanganan status `NO_FLEET_AVAILABLE` aktif pada `backend/internal/domain/ambulance/repository.go` dan `backend/internal/domain/ambulance/service.go`, didukung indeks parsial `idx_ambulance_fleets_available` pada `backend/migrations/000008_align_database_boundaries.up.sql`.
