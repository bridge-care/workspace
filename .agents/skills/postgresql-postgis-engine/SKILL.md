---
name: postgresql-postgis-engine
description: Panduan penegakan batasan skema basis data PostgreSQL 16, integrasi ekstensi btree_gist, PostGIS geospasial SRID 4326, dan alokasi armada non-blocking.
---

# PostgreSQL PostGIS Engine Skill

Skill ini mengatur standarisasi perancangan skema relasional, indexing, dan proteksi konkurensi pada PostgreSQL 16.

## Ekstensi Wajib Basis Data

Setiap inisialisasi instance PostgreSQL mewajibkan pengaktifan dua ekstensi berikut:

```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "btree_gist";
CREATE EXTENSION IF NOT EXISTS "postgis";
```

Ekstensi di atas menyediakan fungsi pembuatan UUID, evaluasi constraint rentang waktu, dan pengolahan geometri spasial.

## Aturan Penjadwalan Home Care

Dilarang membiarkan jadwal reservasi paramedis saling tumpang tindih. Batasan ini ditegakkan di level database engine menggunakan exclusion constraint:

```sql
ALTER TABLE home_care_bookings
ADD CONSTRAINT exclude_provider_overlapping_confirmed_bookings
EXCLUDE USING gist (
    healthcare_provider_id WITH =,
    booking_period WITH &&
) WHERE (status IN ('CONFIRMED', 'IN_TRANSIT', 'IN_SERVICE'));
```

Query di atas menolak penyimpanan transaksi baru jika terdapat rentang booking_period yang beririsan untuk penyedia layanan yang sama.

## Alokasi Armada Non-Blocking

Pencarian unit ambulans terdekat dengan status tersedia dilakukan menggunakan baris kueri berikut:

```sql
SELECT id FROM ambulance_fleets
WHERE operational_status = 'AVAILABLE'
  AND is_active = TRUE
ORDER BY ST_Distance(current_location, ST_SetSRID(ST_MakePoint(:lng, :lat), 4326)) ASC
LIMIT 1
FOR UPDATE SKIP LOCKED;
```

Klausul di atas mengunci baris armada yang dipilih tanpa memblokir antrean request konkuren lainnya.

Dokumentasi detail indexing dan skema tabel tersedia pada berkas [CONSTRAINTS_AND_INDEXES.md](./reference/CONSTRAINTS_AND_INDEXES.md).
