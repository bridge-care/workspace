# Product Requirement Document (PRD) & Business Invariant Rules

## Proyek: Bridge Care Platform

### 1. Eksekutif Ringkasan & Definisi Sistem
Bridge Care adalah platform layanan kesehatan terpadu yang memfasilitasi telekonsultasi dokter umum/spesialis real-time, reservasi perawat dan fisioterapis ke rumah (home care), serta dispatch logistik ambulans tanggap darurat secara on-demand. Sistem beroperasi di bawah beban konkurensi tinggi dengan jaminan zero double-booking, verifikasi pembayaran deterministik, kepatuhan batas sesi konsultasi strictly enforced, serta auditability pada setiap mutasi finansial dan status operasional armada.

Backend `main` masih berjalan sebagai modular monolith dengan relay event, saga pembayaran, dan salinan data lokal. Target [ADR-011](docs/adr/adr-011-evolusi-ke-microservices.md) adalah tujuh proses (identity, booking, consultation, ambulance, payment, notification, reporting) dengan database masing-masing pada satu server PostgreSQL. NATS JetStream membawa event; gRPC internal hanya untuk permintaan transaksi ke payment. Caddy mempertahankan URL API publik. Pemasangan dimulai di Docker Compose, lalu Kubernetes lokal.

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
  - Login multi-peran dengan otorisasi RBAC/ABAC. API mengirim access token dalam respons JSON; klien menggunakannya pada header `Authorization: Bearer`. Hanya refresh token yang disimpan dalam cookie `HttpOnly`.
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
    - Tingkat 2: PostgreSQL memakai exclusion constraint GiST saat booking dikonfirmasi.
  - Soft lock habis 900 detik setelah diperoleh. Masa berlaku Snap 15 menit dihitung dari waktu mulai tagihan; habisnya soft lock tidak langsung mengubah status pesanan.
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
  - Durasi maksimal 1.800 detik (30 menit) dihitung sejak sesi menjadi `ACTIVE` setelah dokter dan pasien sama-sama hadir di ruang WebSocket.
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
- **3.5.3 Konfirmasi Pesanan dan Refund:**
  - Payment mencatat pelunasan dan entri `CREDIT` sebelum pesanan menerapkan event `payment.settled`. Selama jeda ini, antarmuka perlu menampilkan "Pembayaran diterima, pesanan sedang dikonfirmasi".
  - Pesanan yang kedaluwarsa, dibatalkan, tidak cocok nominalnya, atau gagal dikonfirmasi karena slot bentrok masuk ke `REQUIRES_REFUND` jika settlement sudah diterapkan. Admin mencatat refund manual setelah status ini tersedia di `payment_orders`, termasuk untuk ambulans yang sudah dibayar dan memenuhi syarat. Endpoint mencatat refund di sistem; pengembalian dana ke pasien perlu ditangani melalui proses operasional di luar endpoint.
  - Tagihan Snap berlaku 15 menit untuk booking dan konsultasi, serta 24 jam untuk ambulans. Percobaan penagihan ambulans diulang jika tagihan awal gagal diterbitkan, tetapi tagihan yang sudah terbit tidak diterbitkan ulang otomatis setelah 24 jam.

#### 3.6 Modul Administrasi Platform & Audit Operasional (Admin Console)
- **3.6.1 Manajemen Master Data Layanan & Armada:**
  - Pengelolaan katalog tindakan medis, tarif referensi, dan relasi kompetensi paramedis.
  - Registrasi armada ambulans, tipe fasilitas medis kendaraan, dan nomor identifikasi kendaraan.
- **3.6.2 Audit Ledger Finansial & Penyelesaian Refund:**
  - Rekapitulasi mutasi kredit/debit, pemeriksaan inkonsistensi transaksi, dan antarmuka eksekusi refund manual.
- **3.6.3 Dashboard Pemantauan Metrik Operasional:**
  - Pemantauan volume transaksi aktif, durasi respons dispatch armada, dan tingkat utilisasi paramedis.

#### 3.7 Notifikasi Pesanan
- Jika SMTP dikonfigurasi, pasien menerima email untuk pembayaran diterima, refund tercatat, dan perubahan status tertentu pada booking, konsultasi, dan ambulans.
- Push belum tersedia bagi pengguna karena belum ada alur pendaftaran perangkat. Kode pengirim FCM sudah ada di backend.

### 4. Business Invariant Rules (Aturan Baku Sistem)


#### Invariant INV-01: Exclusion Constraint Overlap
Tidak boleh ada dua reservasi aktif atau terkonfirmasi (`CONFIRMED`, `IN_TRANSIT`, `IN_SERVICE`) yang menempati penyedia layanan medis yang sama (`healthcare_provider_id`) dengan rentang waktu layanan (`booking_period`) yang saling beririsan (`&&`).

#### Invariant INV-02: Strict Session Lifespan
Durasi aktif sesi telekonsultasi tidak boleh melebihi 1.800 detik (30 menit) terhitung sejak `actual_started_at` dicatat. Hub mengaktifkan sesi setelah dokter dan pasien sama-sama hadir di ruang WebSocket; koneksi pertama saja tidak memulai hitungan.

#### Invariant INV-03: Zero Floating Payment Mutex
Satu transaksi Midtrans merujuk ke tepat satu pesanan. Payment memproses webhook secara idempoten per `order_id` dan memverifikasi tanda tangan serta nominal sebelum mencatat pelunasan. Pemilik pesanan memeriksa kembali nominal event `payment.settled` terhadap total pesanan dan menerapkan statusnya di transaksi terpisah. Tanda terima pembayaran tidak menjamin pesanan sudah terkonfirmasi.

#### Invariant INV-04: Single-Dispatched Fleet
Satu unit ambulans aktif hanya boleh memiliki status operasional `ASSIGNED` atau `DISPATCHED` pada satu order aktif pada waktu yang sama. Armada tidak dapat ditugaskan jika `is_active = FALSE` atau status operasional bukan `AVAILABLE`.

#### Invariant INV-05: Late-Payment Compensation Ledger
Settlement untuk pesanan yang kedaluwarsa (`EXPIRED`) atau dibatalkan (`CANCELLED`) tidak mengaktifkan kembali pesanan. Pesanan masuk ke `REQUIRES_REFUND`, termasuk jika konfirmasi booking gagal karena slot bertabrakan. `financial_ledger_entries` hanya mencatat jenis mutasi `CREDIT` saat pelunasan dan `DEBIT` saat refund dicatat. Alasan penolakan konfirmasi, seperti `LATE_SETTLEMENT_OVERLAP_REFUND`, disimpan di `refund_reason` milik pesanan dan disalin ke `payment_orders.refund_reason`, bukan ke tabel `payments` atau sebagai kode kredit baru.

### 5. Definisi State Machine Siklus Hidup Entitas

#### 5.1 Siklus Hidup Booking Paramedis
- State awal: `CREATED`
- Transisi 1: `CREATED` -> `PENDING_PAYMENT` (Soft lock 900 detik dialokasikan di Redis)
- Transisi 2: `PENDING_PAYMENT` -> `CONFIRMED` (Booking menerapkan `payment.settled`; exclusion constraint memeriksa benturan slot)
- Transisi 3: `PENDING_PAYMENT` -> `EXPIRED` (Saat `payment.closed` dengan alasan `EXPIRED` diterapkan, atau saat worker menemukan pesanan masih tertunda lebih dari 17 menit sejak `created_at`).
- Transisi 4: `CONFIRMED` -> `IN_TRANSIT` (Mitra bergerak ke lokasi pasien)
- Transisi 5: `IN_TRANSIT` -> `IN_SERVICE` (Tindakan medis dimulai)
- Transisi 6: `IN_SERVICE` -> `COMPLETED` (Tindakan medis selesai)
- Transisi 7: `PENDING_PAYMENT`, `EXPIRED`, atau `CANCELLED` -> `REQUIRES_REFUND` (Settlement diterima tetapi pesanan tidak dapat dikonfirmasi)
- Transisi 8: `REQUIRES_REFUND` -> `REFUNDED` (Booking menerapkan `payment.refunded`)
- Transisi 9: `CONFIRMED` -> `REQUIRES_REFUND` (Pembatalan manual pesanan yang sudah dibayar)

#### 5.2 Siklus Hidup Telekonsultasi
- State awal: `PENDING_PAYMENT`
- Transisi 1: `PENDING_PAYMENT` -> `PAID_WAITING_DOCTOR` (Konsultasi menerapkan `payment.settled`)
- Transisi 2: `PAID_WAITING_DOCTOR` -> `ACTIVE` (Dokter dan pasien hadir di ruang WebSocket yang sama pada hub; pencatatan `actual_started_at` memulai hitungan 30 menit).
- Transisi 3: `ACTIVE` -> `CONSULTATION_ENDED` (Batas waktu 30 menit tercapai atau inisiasi selesai oleh dokter)
- Transisi 4: `CONSULTATION_ENDED` -> `SUMMARY_FILED` (Dokter mengisi resume medis / e-preskripsi)
- Pesanan yang tidak dapat dikonfirmasi setelah settlement masuk ke `REQUIRES_REFUND`, lalu ke `REFUNDED` setelah `payment.refunded` diterapkan.

#### 5.3 Siklus Hidup Dispatch Ambulans
- State awal: `SEARCHING_FLEET` (Validasi geospasial bounding box lolos)
- Transisi 1: `SEARCHING_FLEET` -> `FLEET_ASSIGNED` (Lock armada via atomik database lock berhasil)
- Transisi 2: `FLEET_ASSIGNED` -> `EN_ROUTE_PICKUP` (Armada meluncur ke titik jemput)
- Transisi 3: `EN_ROUTE_PICKUP` -> `ON_SCENE` (Tiba di lokasi darurat)
- Transisi 4: `ON_SCENE` -> `EN_ROUTE_HOSPITAL` (Pasien dalam ambulans menuju RS tujuan)
- Transisi 5: `EN_ROUTE_HOSPITAL` -> `ARRIVED_HOSPITAL` (Pasien diserahkan ke IGD, armada beralih ke `AVAILABLE`)
- Transisi 6: `SEARCHING_FLEET` -> `NO_FLEET_AVAILABLE` (Radius pencarian habis tanpa armada bebas)
- Transisi 7: `ARRIVED_HOSPITAL` -> `COMPLETED` (Ambulans menerapkan `payment.settled`)
- Pada `FLEET_ASSIGNED`, `EN_ROUTE_PICKUP`, `ON_SCENE`, atau `EN_ROUTE_HOSPITAL`, konsumen menolak penerapan settlement tanpa mengubah status pesanan. Event dapat dicoba ulang setelah statusnya memungkinkan.
- Setelah melewati pemeriksaan status tersebut, settlement dengan nominal yang tidak cocok atau untuk pesanan yang tidak layak dibayar (misalnya `CANCELLED`) mengubah pesanan ke `REQUIRES_REFUND`. Pesanan menjadi `REFUNDED` setelah `payment.refunded` diterapkan.
