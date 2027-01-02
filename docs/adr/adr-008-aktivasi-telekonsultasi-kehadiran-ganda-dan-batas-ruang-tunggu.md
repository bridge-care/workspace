# ADR-008: Aktivasi Telekonsultasi Berbasis Kehadiran Ganda dan Batas Ruang Tunggu

**Tanggal:** 2026-10-16  
**Status:** Diterima

## Konteks

Memulai hitung mundur durasi konsultasi 30 menit saat pasien terhubung sendirian mengurangi hak waktu interaksi medis jika dokter terlambat bergabung dan memicu sengketa pengembalian dana. Sebaliknya, membiarkan ruang tunggu tanpa batas waktu berisiko menahan status transaksi pasien tanpa kepastian.

## Alternatif

1. Menghitung mundur durasi segera setelah pasien masuk ruangan: merugikan pasien ketika dokter terlambat hadir.
2. Menunggu kehadiran dokter tanpa batas waktu: membuat transaksi tertahan tanpa status akhir atau pengembalian dana otomatis.
3. Aktivasi kehadiran ganda disertai batas toleransi ruang tunggu 10 menit (terpilih).

## Keputusan

Menerapkan mekanisme aktivasi kehadiran ganda dan batas waktu ruang tunggu sebagai berikut:

1. Pasien yang masuk terlebih dahulu masuk ke status antrean ruang tunggu `PAID_WAITING_DOCTOR`.
2. Waktu mulai aktual `actual_started_at = NOW()` dan perubahan ke status `ACTIVE` baru dicatat ketika dokter dan pasien sama-sama terhubung di ruangan WebSocket, menandai mulainya durasi 1.800 detik (30 menit).
3. Pekerjaan berkala consultation menegakkan batas tunggu dokter 10 menit. Bila dokter belum hadir, sesi beralih ke `REQUIRES_REFUND` dan perubahan status diterbitkan melalui outbox. Refund tetap dicatat oleh admin setelah dana dikembalikan.
4. Kehadiran pasien dan dokter dicatat di Redis dengan masa berlaku singkat. Kedua pihak dapat terhubung ke proses WebSocket yang berbeda. Consultation memakai PostgreSQL untuk mencatat waktu mulai dan status sesi.

## Konsekuensi

Pasien tetap mendapat hingga 30 menit setelah kedua pihak hadir. Consultation memerlukan Redis yang dapat dijangkau semua replika untuk memeriksa kehadiran. Perubahan status yang belum diterapkan pada proyeksi payment dapat menunda akses admin ke alur refund.

## Status Implementasi

Layanan consultation mencatat kehadiran di `backend/services/consultation/presence.go`. Layanan memberi sinyal `SESSION_WARNING` pada menit ke-29, menutup sesi pada menit ke-30, dan menerapkan `REQUIRES_REFUND` untuk sesi yang melewati batas ruang tunggu.
