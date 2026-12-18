# ADR-002: Mekanisme Penguncian Slot Dua Tingkat (Redis dan PostgreSQL)

**Tanggal:** 2026-10-10  
**Status:** Diterima

## Konteks

Pemesanan layanan home care membutuhkan pencegahan pemesanan ganda untuk rentang waktu dan tenaga kesehatan yang sama saat banyak permintaan checkout masuk bersamaan. Sistem memerlukan penolakan cepat pada saat inisiasi pembayaran serta jaminan integritas data permanen ketika transaksi lunas.

## Alternatif

1. Penguncian baris basis data sejak checkout awal: menjaga konsistensi langsung di PostgreSQL, namun menahan transaksi dan koneksi lebih lama ketika pembayaran belum selesai atau ditinggalkan pengguna.
2. Penguncian di Redis saja: memberikan latensi rendah pada saat checkout, namun berisiko meloloskan irisan jadwal apabila entri cache kadaluwarsa atau gagal dibaca sebelum pembayaran terkonfirmasi.
3. Kombinasi Redis distributed lock dan PostgreSQL Exclusion Constraint (terpilih): memisahkan penguncian sementara saat checkout dari penegakan integritas permanen di basis data.

## Keputusan

Menggabungkan penguncian terdistribusi Redis berdurasi TTL 900 detik (`slotLockTTLSeconds = 900`) pada tahap checkout awal dengan PostgreSQL `btree_gist` Exclusion Constraint pada rentang waktu transaksi yang terkonfirmasi.

## Konsekuensi

Permintaan checkout ganda pada slot waktu yang sama langsung ditolak pada lapisan cache dengan latensi rendah tanpa membebani kunci baris basis data. Jika terjadi ketidaksesuaian antara cache dan basis data saat callback pembayaran diterima, PostgreSQL menolak penulisan jadwal yang beririsan sehingga sistem otomatis mengarahkan transaksi ke alur pengembalian dana.

## Status Implementasi

Ekstensi `btree_gist` dan batasan `exclude_provider_overlapping_confirmed_bookings` aktif pada `backend/migrations/000001_init_extensions_and_types.up.sql` serta `backend/migrations/000003_create_bookings_and_consultations.up.sql`. Skrip Lua Redis dengan `slotLockTTLSeconds = 900` dan `pg_advisory_xact_lock` aktif di `backend/internal/domain/booking/slots.go`, `backend/internal/domain/booking/service.go`, dan `backend/internal/domain/booking/repository.go`.
