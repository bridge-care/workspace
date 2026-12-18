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
3. Background worker memberlakukan batas toleransi tunggu dokter selama 10 menit. Bila dokter tidak hadir melewati batas tersebut, sesi diubah ke status `EXPIRED` dan diarahkan ke alur kompensasi pengembalian dana `REQUIRES_REFUND`.

## Konsekuensi

Pasien memperoleh hak durasi interaksi penuh selama 30 menit dan layanan memiliki SLA penutupan sesi yang terukur ketika tenaga kesehatan berhalangan hadir. Penerapan aturan ini menuntut sinkronisasi status WebSocket kedua pihak dan eksekusi berkala pada background worker.

## Status Implementasi

Status `PAID_WAITING_DOCTOR`, kolom `actual_started_at`, sinyal `SESSION_WARNING` pada menit ke-29, penutupan sesi menit ke-30, serta pemutusan status `EXPIRED` setelah 10 menit sudah tersedia di `backend/migrations/000001_init_extensions_and_types.up.sql`, `backend/migrations/000003_create_bookings_and_consultations.up.sql`, `backend/internal/domain/consultation/`, `backend/cmd/worker/main.go`, dan `frontend/src/features/consultation/`. Kesenjangan teridentifikasi: fungsi `reconcileWaitingRoomSLA` pada `backend/cmd/worker/main.go` baru memutasi status `consultations` ke `EXPIRED`, belum otomatis menandai pembayaran terkait menjadi `REQUIRES_REFUND`.
