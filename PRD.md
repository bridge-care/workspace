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

#### 3.1 Modul Autentikasi & Kontrol Akses (Identity & Access Management)
- **3.1.1 Registrasi & Autentikasi Multi-Peran:**
  - Pendaftaran pasien via email dan kata sandi.
  - Pendaftaran tenaga medis (Dokter, Perawat, Fisioterapis) disertai unggah berkas legalitas STR (Surat Tanda Registrasi) dan SIP (Surat Izin Praktik).
  - Login multi-peran dengan penerbitan token JWT (disimpan pada cookie HTTP-only) dan otorisasi granular RBAC/ABAC.
- **3.1.2 Pengelolaan Profil & Rekam Medis Dasar:**
  - Profil pasien mencakup data demografis, kontak darurat, riwayat alergi, dan catatan medis personal.
  - Profil tenaga medis mencakup spesialisasi, nomor STR/SIP, biografi profesional, tarif layanan, dan status verifikasi.
- **3.1.3 Verifikasi Kredensial Tenaga Medis (Admin Approval):**
  - Antarmuka peninjauan dokumen legalitas medis oleh admin sebelum status nakes diaktifkan (`is_verified = TRUE`).

#### 3.2 Modul Reservasi Kunjungan Medis (Home Care: Nurse & Physiotherapy)
- **3.2.1 Katalog Tindakan Medis & Pencarian Nakes:**
  - Penelusuran katalog tindakan pada master tabel `service_catalogs` (rawat luka, fisioterapi stroke, pasang infus/kateter).
  - Filter paramedis terverifikasi berdasarkan spesialisasi, rating, ketersediaan jadwal, dan tarif.
- **3.2.2 Reservasi Slot Waktu & Checkout (Proteksi Bentrok Jadwal):**
  - Penjadwalan berbasis slot waktu diskret (kelipatan 60 atau 120 menit).
  - Proteksi pemesanan ganda dua tingkat:
    - Tingkat 1: Soft Lock melalui distributed in-memory cache Redis (TTL 900 detik) saat pesanan dibuat.
    - Tingkat 2: Hard Lock melalui database exclusion constraint GiST saat pesanan berstatus lunas.
  - Pelepasan kunci otomatis saat batas waktu pembayaran habis tanpa mutasi status lunas.
- **3.2.3 Konsol Operasional Paramedis:**
  - Konsol nakes untuk meninjau penugasan masuk dan memutasi status kunjungan (`CONFIRMED` -> `IN_TRANSIT` -> `IN_SERVICE` -> `COMPLETED`).
- **3.2.4 Pengisian Resume Tindakan Medis:**
  - Formulir input vital signs pasien, rincian tindakan medis, dan catatan observasi pasca-layanan.

#### 3.3 Modul Telekonsultasi Medis Real-Time (Doctor Video & Chat)
- **3.3.1 Reservasi & Antrean Konsultasi Dokter:**
  - Pemilihan jadwal dokter umum atau spesialis dengan batasan kuota per sesi.
- **3.3.2 Handshake WebSocket Terproteksi (Single-Use Ticket):**
  - Penukaran token JWT dengan tiket acak berumur 30 detik (`POST /api/v1/consultations/{id}/ws-ticket`) untuk meniadakan eksposur kredensial otentikasi pada URL query string.
- **3.3.3 Ruang Telekonsultasi Interaktif (Chat & WebRTC Audio/Video):**
  - Pertukaran pesan teks real-time via WebSocket dan relai Pub/Sub Redis.
  - Sinyal pertukaran SDP / ICE kandidat untuk koneksi video dan audio peer-to-peer WebRTC langsung pada browser.
- **3.3.4 Terminasi Durasi Sesi Terpusat (Hard Timeout 30 Menit):**
  - Pembatasan durasi konsultasi maksimal 1.800 detik (30 menit) per sesi.
  - Pemantauan otomatis oleh background worker dengan terminasi sepihak koneksi WebSocket saat durasi terlewati.
- **3.3.5 Resume Medis & Resep Elektronik (e-Prescription):**
  - Dokter mengunggah ringkasan diagnosis, anjuran perawatan, dan resep digital setelah sesi selesai.

#### 3.4 Modul Logistik Ambulans Tanggap Darurat (Emergency Ambulance Dispatch)
- **3.4.1 Permintaan Ambulans Darurat Satu-Klik:**
  - Panggilan darurat berbasis koordinat GPS otomatis atau pemilihan titik penjemputan via peta interaktif.
  - Validasi geospasial poligon batas area operasional yang didukung.
- **3.4.2 Alokasi Armada Terdekat Otomatis (Nearest Fleet Selection):**
  - Perhitungan armada terdekat berstatus `AVAILABLE` via kueri geospasial PostGIS.
  - Alokasi armada tunggal deterministik via penguncian baris `SELECT ... FOR UPDATE SKIP LOCKED` tanpa blocking transaksi paralel.
- **3.4.3 Konsol Dispatcher & Antarmuka Pengemudi (Driver App):**
  - Konsol dispatcher untuk monitoring sebaran armada aktif pada peta operasional.
  - Antarmuka pengemudi untuk penerimaan instruksi dispatch dan pelaporan status alur perjalanan (`FLEET_ASSIGNED` -> `EN_ROUTE_PICKUP` -> `ON_SCENE` -> `EN_ROUTE_HOSPITAL` -> `ARRIVED_HOSPITAL`).
- **3.4.4 Telemetri GPS & Live Tracking Pasien:**
  - Pengiriman koordinat GPS pengemudi secara berkala ke tabel `ambulance_telemetry_locations`.
  - Pelacakan posisi armada real-time pada peta pemohon dengan estimasi waktu tiba (ETA).

#### 3.5 Modul Transaksi, Payment Gateway & Rekonsiliasi Finansial
- **3.5.1 Checkout Pembayaran Multi-Metode (Midtrans Snap & Core API):**
  - Penagihan terpadu (QRIS, Virtual Account, E-Wallet) dengan verifikasi relasi polimorfik `chk_payments_single_target`.
- **3.5.2 Pemrosesan Callback Webhook Idempoten:**
  - Penguncian order ID via Redis mutex saat callback diproses.
  - Verifikasi ganda: pengecekan hash kriptografis SHA-512 dan kesesuaian nilai nominal (`gross_amount == total_amount`).
  - Pencatatan riwayat webhook pada tabel `payment_webhook_events` untuk menolak callback duplikat.
- **3.5.3 Rekonsiliasi Otomatis & Kompensasi Pembayaran Terlambat (Auto-Refund Ledger):**
  - Deteksi webhook sukses yang tiba setelah slot pesanan kedaluwarsa atau direbut pesanan lain.
  - Mutasi status pesanan ke `REQUIRES_REFUND` dan pencatatan ledger kompensasi kredit otomatis.

#### 3.6 Modul Administrasi Platform & Audit Operasional (Admin Console)
- **3.6.1 Manajemen Master Data Layanan & Armada:**
  - Pengelolaan katalog tindakan medis, tarif referensi, dan relasi kompetensi paramedis.
  - Registrasi armada ambulans, tipe fasilitas medis kendaraan, dan nomor identifikasi kendaraan.
- **3.6.2 Audit Ledger Finansial & Penyelesaian Refund:**
  - Rekapitulasi mutasi kredit/debit, pemeriksaan inkonsistensi transaksi, dan antarmuka eksekusi refund manual.
- **3.6.3 Dashboard Pemantauan Metrik Operasional:**
  - Pemantauan volume transaksi aktif, durasi respons dispatch armada, dan tingkat utilisasi paramedis.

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
