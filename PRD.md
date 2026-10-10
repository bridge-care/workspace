# Product Requirement Document (PRD) & Business Invariant Rules

## Proyek: Bridge Care Platform

### 1. Eksekutif Ringkasan & Definisi Sistem
Bridge Care adalah platform layanan kesehatan terpadu yang memfasilitasi telekonsultasi dokter umum/spesialis real-time, reservasi perawat dan fisioterapis ke rumah (home care), serta dispatch logistik ambulans tanggap darurat secara on-demand. Sistem beroperasi di bawah beban konkurensi tinggi dengan jaminan zero double-booking, verifikasi pembayaran deterministik, kepatuhan batas sesi konsultasi strictly enforced, serta auditability pada setiap mutasi finansial dan status operasional armada.

### 2. Aktor Sistem & Batasan Akses (Role-Based Access Control)
Sistem mengenali lima aktor utama:
1. Patient: Konsumen layanan medis, pendaftar pesanan, inisiator panggilan ambulans.
2. Doctor: Penyedia jasa telekonsultasi medis via chat dan WebRTC audio/video.
3. Healthcare Provider (Nurse / Physiotherapist): Mitra paramedis berjadwal untuk tindakan home care.
4. Ambulance Dispatcher / Driver: Kru operasional ambulans unit gawat darurat.
5. System / Financial Auditor (Admin): Operator validasi ledger, refund, dan monitoring sistem.

### 3. Modul Bisnis Utama & Fungsionalitas Inti

#### 3.1 Modul Reservasi Paramedis (Home Care: Nurse & Physio)
- Penjadwalan berbasis slot waktu diskret (kelipatan 60 menit atau 120 menit).
- Mekanisme proteksi pemesanan ganda berbasis kunci dua tingkat:
  - Tingkat 1: Soft Lock melalui distributed in-memory cache dengan TTL 15 menit (900 detik) saat checkout diinisiasi.
  - Tingkat 2: Hard Lock melalui database level exclusion constraint saat status pesanan beralih menjadi terkonfirmasi lunas.
- Penanganan kedaluwarsa transaksi: Pelepasan soft lock secara instan jika waktu pembayaran habis tanpa mutasi status lunas.

#### 3.2 Modul Telekonsultasi Real-Time
- Interaksi telekonsultasi dibatasi strictly 30 menit per sesi terbayar.
- Protokol komunikasi berbasis WebSocket untuk signal pertukaran SDP/ICE kandidat (WebRTC) serta teks pesan.
- Eliminasi eksposur kredensial otentikasi primer pada URL handshake dengan mekanisme tiket sekali pakai.
- Server-side hard timer lifecycle: Sistem secara sepihak memutus koneksi dan menandai konsultasi selesai ketika masa berlaku sesi 30 menit terpenuhi.

#### 3.3 Modul Dispatch Logistik Ambulans
- Penentuan titik penjemputan berbasis validasi poligon koordinat batas operasional.
- Alokasi armada tunggal deterministik: Satu unit armada ambulans berstatus `AVAILABLE` hanya dapat dialokasikan ke satu pesanan aktif `DISPATCHED`.
- Perhitungan armada terdekat menggunakan rumus jarak ortodromik (Haversine formula) pada koordinat EPSG:4326 dengan verifikasi ketersediaan real-time armada.

#### 3.4 Modul Pembayaran & Integrasi Payment Gateway (Midtrans)
- Mekanisme penagihan terintegrasi Midtrans Core API (Snap/Virtual Account/GoPay/QRIS).
- Pengendalian idempotensi webhook secara mutlak guna menolak duplicate callback delivery.
- Verifikasi ganda integritas payload: Pengecekan cryptographic signature hash (SHA-512) dan validasi matematis kecocokan nilai tagihan sebelum status pesanan dimutasi.
- Alur kompensasi anomali (Late-Webhook): Eksekusi otomatis menuju status rekonsiliasi pengembalian dana (`REQUIRES_REFUND`) apabila webhook status sukses diterima setelah slot waktu terlepas dan telah diklaim transaksi lain.

### 4. Business Invariant Rules (Aturan Baku Sistem)

#### Invariant INV-01: Exclusion Constraint Overlap
Tidak boleh ada dua reservasi aktif atau terkonfirmasi (`CONFIRMED`, `IN_TRANSIT`, `IN_SERVICE`) yang menempati penyedia layanan medis yang sama (`healthcare_provider_id`) dengan rentang waktu layanan (`booking_period`) yang saling beririsan (`&&`).

#### Invariant INV-02: Strict Session Lifespan
Durasi aktif sesi telekonsultasi tidak boleh melebihi 1.800 detik (30 menit) terhitung sejak event koneksi pertama dari salah satu pihak valid diverifikasi oleh backend worker.

#### Invariant INV-03: Zero Floating Payment Mutex
Satu transaksi pembayaran masuk dari Midtrans wajib merujuk secara unik ke satu pesanan aktif. Mutasi status pesanan dari `PENDING_PAYMENT` ke `CONFIRMED` hanya dapat dilakukan jika:
`payload.gross_amount == database.total_amount`
dan
`SHA512(order_id + status_code + gross_amount + server_key) == payload.signature_key`.

#### Invariant INV-04: Single-Dispatched Fleet
Satu unit ambulans aktif hanya boleh memiliki status operasional `ASSIGNED` atau `DISPATCHED` pada satu order aktif pada waktu yang sama. Armada tidak dapat ditugaskan jika `is_active = FALSE` atau status operasional bukan `AVAILABLE`.

#### Invariant INV-05: Late-Payment Compensation Ledger
Jika webhook settlement masuk untuk pesanan yang telah kedaluwarsa (`EXPIRED`) atau slotnya telah dibatalkan (`CANCELLED`), sistem dilarang mengaktifkan pesanan tersebut. Sistem wajib memutasi status pesanan ke `REQUIRES_REFUND` dan mencatat entri kredit pada tabel mutasi ledger kompensasi.

### 5. Definisi State Machine Siklus Hidup Entitas

#### 5.1 Siklus Hidup Booking Paramedis
- State awal: `CREATED`
- Transisi 1: `CREATED` -> `PENDING_PAYMENT` (Soft lock 900 detik dialokasikan di Redis)
- Transisi 2: `PENDING_PAYMENT` -> `CONFIRMED` (Pembayaran diverifikasi sebelum soft lock expire, hard constraint database aktif)
- Transisi 3: `PENDING_PAYMENT` -> `EXPIRED` (TTL Redis habis, pembayaran belum selesai)
- Transisi 4: `CONFIRMED` -> `IN_TRANSIT` (Mitra bergerak ke lokasi pasien)
- Transisi 5: `IN_TRANSIT` -> `IN_SERVICE` (Tindakan medis dimulai)
- Transisi 6: `IN_SERVICE` -> `COMPLETED` (Tindakan medis selesai)
- Transisi 7: `PENDING_PAYMENT` -> `REQUIRES_REFUND` (Pembayaran diterima terlambat, slot diambil pihak lain)
- Transisi 8: `REQUIRES_REFUND` -> `REFUNDED` (Audit finansial menyelesaikan pembayaran balik)
- Transisi 9: `CONFIRMED` -> `CANCELLED` (Pembatalan manual sesuai kebijakan pembatalan)

#### 5.2 Siklus Hidup Telekonsultasi
- State awal: `PENDING_PAYMENT`
- Transisi 1: `PENDING_PAYMENT` -> `PAID_WAITING_DOCTOR` (Pembayaran terkonfirmasi)
- Transisi 2: `PAID_WAITING_DOCTOR` -> `ACTIVE` (Koneksi WebSocket terjalin, timer 30 menit dimulai)
- Transisi 3: `ACTIVE` -> `CONSULTATION_ENDED` (Batas waktu 30 menit tercapai atau inisiasi selesai oleh dokter)
- Transisi 4: `CONSULTATION_ENDED` -> `SUMMARY_FILED` (Dokter mengisi resume medis / e-preskripsi)

#### 5.3 Siklus Hidup Dispatch Ambulans
- State awal: `SEARCHING_FLEET` (Validasi geospasial bounding box lolos)
- Transisi 1: `SEARCHING_FLEET` -> `FLEET_ASSIGNED` (Lock armada via atomik database lock berhasil)
- Transisi 2: `FLEET_ASSIGNED` -> `EN_ROUTE_PICKUP` (Armada meluncur ke titik jemput)
- Transisi 3: `EN_ROUTE_PICKUP` -> `ON_SCENE` (Tiba di lokasi darurat)
- Transisi 4: `ON_SCENE` -> `EN_ROUTE_HOSPITAL` (Pasien dalam ambulans menuju RS tujuan)
- Transisi 5: `EN_ROUTE_HOSPITAL` -> `ARRIVED_HOSPITAL` (Pasien diserahkan ke IGD, armada beralih ke `AVAILABLE`)
- Transisi 6: `SEARCHING_FLEET` -> `NO_FLEET_AVAILABLE` (Radius pencarian habis tanpa armada bebas)
