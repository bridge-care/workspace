# Standarisasi Constraint dan Indexing Basis Data

Dokumen ini mendefinisikan batas fisik tipe data, presisi waktu mikrodetik, dan strategi pengindeksan PostgreSQL 16.

## Batasan Fisik Kolom

1. Identifier UUID wajib menggunakan CHAR(36) atau UUID.
2. Status transaksi dan operasional dibatasi maksimal VARCHAR(30).
3. Nama identitas pendek dibatasi maksimal VARCHAR(50).
4. Nama entitas dan institusi dibatasi rentang VARCHAR(100) hingga VARCHAR(120).
5. Kolom audit temporal wajib menggunakan TIMESTAMP(6) dengan presisi mikrodetik enam digit.

## Skema Tabel Reservasi Home Care

```sql
CREATE TABLE home_care_bookings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id VARCHAR(50) NOT NULL UNIQUE,
    user_id UUID NOT NULL,
    healthcare_provider_id UUID NOT NULL,
    booking_period TSTZRANGE NOT NULL,
    status VARCHAR(30) NOT NULL,
    total_amount NUMERIC(12, 2) NOT NULL DEFAULT 0.00,
    created_at TIMESTAMP(6) WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified_at TIMESTAMP(6) WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT exclude_provider_overlapping_confirmed_bookings
    EXCLUDE USING gist (
        healthcare_provider_id WITH =,
        booking_period WITH &&
    ) WHERE (status IN ('CONFIRMED', 'IN_TRANSIT', 'IN_SERVICE'))
);
```

Tabel di atas mengunci irisan slot secara fisik pada engine database untuk mencegah anomali alokasi ganda.

## Skema Tabel Armada Ambulans

```sql
CREATE TABLE ambulance_fleets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plate_number VARCHAR(20) NOT NULL UNIQUE,
    operational_status VARCHAR(30) NOT NULL DEFAULT 'AVAILABLE',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    current_location GEOMETRY(Point, 4326) NOT NULL,
    created_at TIMESTAMP(6) WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    modified_at TIMESTAMP(6) WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_ambulance_fleets_location ON ambulance_fleets USING GIST (current_location);
```

Indeks GiST di atas mengakselerasi evaluasi jarak spasial berbasis koordinat lintang dan bujur.
