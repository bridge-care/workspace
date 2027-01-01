# Rencana Implementasi Terpadu Platform Bridge Care

## Repositori: bridge-care/workspace

Dokumen ini mendefinisikan arsitektur implementasi, pemetaan komponen lintas layanan, serta status pelaksanaan menyeluruh dari lapisan basis data, backend Go Modular Monolith, hingga frontend React 19 SPA.

---

### 1. Matriks Dekomposisi Modul & Fitur (End-to-End)

#### 1.1 Modul Autentikasi & Kontrol Akses (Identity & Access Management)
- **Komponen Backend (`backend/internal/domain/auth/`):**
  - `handler.go`: Endpoint registrasi pasien, registrasi nakes, login multi-peran, dan profil pengguna.
  - `service.go`: Hashing kata sandi (bcrypt) dan penerbitan token. Handler mengirim access token lewat JSON untuk header `Authorization: Bearer` dan menyimpan hanya refresh token dalam cookie `HttpOnly`. Otorisasi memakai RBAC dan ABAC.
  - `repository.go`: Kueri tabel pengguna dan profil dengan driver `pgx/v5`.
  - `models.go`: DTO validasi request (`RegisterPatientRequest`, `RegisterProviderRequest`, `LoginRequest`).
- **Skema Basis Data (`backend/migrations/`):**
  - Tabel `users`, `user_profiles`, dan `healthcare_providers`.
- **Komponen Frontend (`frontend/src/features/auth/`):**
  - Halaman login multi-peran (`LoginPage.tsx`).
  - Halaman registrasi pasien dan form pendaftaran nakes disertai upload berkas STR/SIP (`RegisterPatientPage.tsx`, `RegisterProviderPage.tsx`).
  - Route guards berbasis otorisasi peran (`ProtectedRoute.tsx`, `RoleGuard.tsx`).
  - Pengelolaan state otentikasi global via Zustand (`authStore.ts`).

#### 1.2 Modul Reservasi Paramedis (Home Care: Nurse & Physiotherapy)
- **Komponen Backend (`backend/internal/domain/booking/`):**
  - `handler.go`: Endpoint katalog tindakan, pengecekan slot nakes, inisiasi reservasi, dan mutasi status kunjungan.
  - `service.go`: Akuisisi soft-lock Redis (TTL 900 detik), validasi durasi diskret (60/120 menit), dan transisi status order.
  - `repository.go`: Kueri reservasi dengan proteksi PostgreSQL GiST exclusion constraint (`exclude_provider_overlapping_confirmed_bookings`).
  - `models.go`: DTO reservasi, kalkulasi total tarif tindakan, dan payload resume medis.
- **Skema Basis Data (`backend/migrations/`):**
  - Tabel `service_catalogs`, tabel pivoting `provider_services`, dan tabel `home_care_bookings`.
- **Komponen Frontend (`frontend/src/features/booking/`):**
  - Katalog tindakan medis dan pencarian nakes (`ServiceCatalogPage.tsx`, `ProviderDirectory.tsx`).
  - Kalender pemilihan slot waktu dan timer countdown kunci Redis (`SlotBookingWizard.tsx`).
  - Konsol penugasan paramedis untuk pelaporan kunjungan (`ProviderOrderConsole.tsx`).
  - Formulir input resume tindakan medis dan vital signs (`MedicalActionSummaryForm.tsx`).

#### 1.3 Modul Telekonsultasi Medis Real-Time (Doctor Video & Chat)
- **Komponen Backend (`backend/internal/domain/consultation/`):**
  - `handler.go`: Endpoint reservasi konsultasi, resume medis, dan tiket sekali pakai (`POST /api/v1/consultations/{id}/ws-ticket`) untuk `/ws/consultations?ticket={ticket}`.
  - `service.go`: Simpan tiket 30 detik pada `ticket:ws:consultation:{ticket}`; skrip Lua Redis membaca dan menghapus tiket dalam satu operasi.
  - `websocket.go`: Hub memulai aktivasi setelah dokter dan pasien hadir di ruang yang sama, serta meneruskan chat dan sinyal WebRTC lewat Pub/Sub Redis.
  - `repository.go`: Penyimpanan riwayat percakapan (`consultation_messages`) dan pembaruan status sesi.
  - `models.go`: Struktur frame WebSocket (`chat_message`, `webrtc_signal`, `session_timeout`).
  - `schedules.go` dan `backend/internal/worker/scheduler.go`: Jadwalkan batas 1.800 detik (30 menit) dari `actual_started_at`; worker mengakhiri sesi saat jadwal jatuh tempo.
- **Skema Basis Data (`backend/migrations/`):**
  - Tabel `consultations` dan `consultation_messages`.
- **Komponen Frontend (`frontend/src/features/consultation/`):**
  - Jadwal antrean dan reservasi dokter (`DoctorConsultationSchedule.tsx`).
  - Hook koneksi WebSocket terproteksi (`useConsultationSocket.ts`).
  - Hook signaling dan pengelolaan peer connection WebRTC (`useWebRTC.ts`).
  - Antarmuka ruang telekonsultasi dengan video grid, panel pesan chat, dan indikator countdown 30 menit (`ConsultationRoom.tsx`).
  - Formulir resume medis dan resep obat elektronik (`MedicalPrescriptionForm.tsx`).

#### 1.4 Modul Logistik Ambulans Tanggap Darurat (Emergency Dispatch)
- **Komponen Backend (`backend/internal/domain/ambulance/`):**
  - `handler.go`: Endpoint pemanggilan darurat, status perjalanan, telemetri GPS, dan tiket sekali pakai (`POST /api/v1/ambulance/ws-ticket`) untuk `/ws/ambulance?ticket={ticket}`.
  - `service.go`: Validasi geospasial poligon batas area terlayani, perhitungan armada terdekat via fungsi PostGIS `ST_Distance`, dan tiket 30 detik pada `ticket:ws:ambulance:{ticket}` yang dibaca dan dihapus melalui Lua Redis.
  - `repository.go`: Alokasi baris armada via kueri atomik `SELECT ... FOR UPDATE SKIP LOCKED`.
  - `models.go`: DTO pemanggilan darurat dan payload koordinat telemetri.
- **Skema Basis Data (`backend/migrations/`):**
  - Tabel `ambulance_fleets`, `ambulance_requests`, dan `ambulance_telemetry_locations`.
- **Komponen Frontend (`frontend/src/features/ambulance/`):**
  - Tombol darurat pemanggil ambulans dengan deteksi posisi perangkat (`EmergencyRequestButton.tsx`).
  - Komponen peta interaktif Leaflet untuk pemantauan live armada (`AmbulanceMap.tsx`).
  - Radar pemantauan armada untuk dispatcher (`DispatcherRadarConsole.tsx`).
  - Antarmuka pengemudi untuk transisi alur status perjalanan (`DriverCompanionConsole.tsx`).

#### 1.5 Modul Transaksi, Payment Gateway & Rekonsiliasi Finansial
- **Komponen Backend (`backend/internal/domain/payment/`):**
  - `handler.go`: Penerimaan webhook Midtrans dan API baca pembayaran. Checkout domain pesanan memanggil `CreateSnapTransaction` di `snap.go`.
  - `service.go`: Redis mutex, verifikasi tanda tangan dan nominal, pencatatan pelunasan serta event `payment.settled`.
  - `repository.go`: Akses `payment_webhook_events`, `payments`, dan `financial_ledger_entries`.
  - `saga.go`: Proyeksi `payment_orders` dan pencatatan refund manual.
  - `models.go`: Payload Midtrans Snap dan webhook callback envelope.
- **Skema Basis Data (`backend/migrations/`):**
  - Tabel `payments` dengan constraint polimorfik `chk_payments_single_target`, tabel `payment_webhook_events`, dan `financial_ledger_entries`.
- **Komponen Frontend (`frontend/src/features/payment/`):**
  - Dialog modal checkout Midtrans Snap terintegrasi (`PaymentModal.tsx`).
  - Indikator status pembayaran dan polling verifikasi lunas (`PaymentStatusIndicator.tsx`).
  - Riwayat tagihan dan transparansi mutasi kompensasi refund (`BillingHistoryPage.tsx`).

#### 1.6 Modul Administrasi Platform & Audit Operasional (Admin Console)
- **Komponen Backend (`backend/internal/domain/auth/` & domain terkait):**
  - Endpoint validasi dokumen STR/SIP tenaga kesehatan.
  - Endpoint CRUD katalog tindakan dan tarif layanan.
  - Endpoint registrasi armada ambulans dan inspeksi ledger audit finansial.
- **Skema Basis Data (`backend/migrations/`):**
  - Domain pemilik data menangani mutasi admin. Reporting membaca proyeksi `reporting_orders`, `reporting_providers`, `reporting_fleets`, dan `reporting_ledger` untuk dasbor serta `audit_logs` untuk riwayat audit.
- **Komponen Frontend (`frontend/src/features/admin/`):**
  - Antarmuka verifikasi nakes dan peninjauan dokumen STR/SIP (`ProviderApprovalTable.tsx`).
  - Antarmuka pengelolaan master katalog tindakan (`CatalogManagementView.tsx`).
  - Antarmuka registrasi armada ambulans (`FleetManagementView.tsx`).
  - Konsol inspeksi mutasi ledger finansial dan aksi refund manual (`FinancialAuditLedger.tsx`).
  - Dashboard visualisasi metrik operasional (`OperationsMetricsDashboard.tsx`).

#### 1.7 Matriks Pemetaan Integrasi RESTful API & WebSocket per Blok Kerja

| Blok Kerja | Domain / Modul | Protokol / Method & Endpoint | Komponen Frontend Terintegrasi | Mekanisme Backend & Validasi Kritis |
| :--- | :--- | :--- | :--- | :--- |
| **Blok 4** | Autentikasi | `POST /api/v1/auth/register/patient`<br>`POST /api/v1/auth/register/provider`<br>`POST /api/v1/auth/login`<br>`GET /api/v1/auth/me`<br>`POST /api/v1/auth/logout` | `LoginPage.tsx`<br>`RegisterPatientPage.tsx`<br>`RegisterProviderPage.tsx`<br>`authStore.ts`<br>`RoleGuard.tsx` | Hashing bcrypt, access token via JSON untuk `Authorization: Bearer`, refresh token via cookie `HttpOnly`, middleware RBAC/ABAC. |
| **Blok 4** | Home Care Booking | `GET /api/v1/services`<br>`GET /api/v1/providers`<br>`GET /api/v1/providers/{id}/slots`<br>`POST /api/v1/bookings`<br>`GET /api/v1/bookings/{id}`<br>`PATCH /api/v1/bookings/{id}/status`<br>`POST /api/v1/bookings/{id}/summary` | `ServiceCatalogPage.tsx`<br>`ProviderDirectory.tsx`<br>`SlotBookingWizard.tsx`<br>`ProviderOrderConsole.tsx`<br>`MedicalActionSummaryForm.tsx` | Redis soft-lock 900 detik, PostgreSQL GiST exclusion constraint (`exclude_provider_overlapping_confirmed_bookings`), transisi status order. |
| **Blok 4** | Transaksi & Payment | `POST /api/v1/payments/webhooks/midtrans`<br>`POST /api/v1/payments/midtrans-webhook`<br>`GET /api/v1/payments`<br>`GET /api/v1/payments/{order_id}`<br>`GET /api/v1/admin/ledger-entries`<br>`POST /api/v1/admin/refunds` | `PaymentModal.tsx`<br>`PaymentStatusIndicator.tsx`<br>`BillingHistoryPage.tsx`<br>`FinancialAuditLedger.tsx` | Midtrans Snap invoice, Redis webhook mutex, hash SHA-512, tabel idempotensi `payment_webhook_events`, mutasi kompensasi `REQUIRES_REFUND`. |
| **Blok 5** | Telekonsultasi Medis | `POST /api/v1/consultations`<br>`GET /api/v1/consultations/{id}`<br>`POST /api/v1/consultations/{id}/ws-ticket`<br>`WS /ws/consultations?ticket={ticket}`<br>`POST /api/v1/consultations/{id}/summary` | `DoctorConsultationSchedule.tsx`<br>`useConsultationSocket.ts`<br>`useWebRTC.ts`<br>`ConsultationRoom.tsx`<br>`MedicalPrescriptionForm.tsx` | Tiket single-use Redis via Lua script, Pub/Sub channel `consultation:channel:{id}`, WebRTC SDP relay, background worker timer 1.800 detik. |
| **Blok 6** | Logistik Ambulans | `POST /api/v1/ambulance/requests`<br>`GET /api/v1/ambulance/requests/{id}`<br>`PATCH /api/v1/ambulance/requests/{id}/status`<br>`POST /api/v1/ambulance/driver/location`<br>`GET /api/v1/ambulance/fleets`<br>`POST /api/v1/ambulance/ws-ticket`<br>`WS /ws/ambulance?ticket={ticket}` | `EmergencyRequestButton.tsx`<br>`AmbulanceMap.tsx`<br>`DispatcherRadarConsole.tsx`<br>`DriverCompanionConsole.tsx`<br>`FleetManagementView.tsx` | Poligon geospasial area terlayani, PostGIS `ST_Distance`, atomic lock `SELECT ... FOR UPDATE SKIP LOCKED`, stream telemetri GPS armada. |

---

### 2. Status Eksekusi Berdasarkan Alur Kerja

Status pengerjaan setiap blok kerja:

| Blok | Deskripsi Blok Kerja | Status Eksekusi | Keterangan Verifikasi |
| :--- | :--- | :--- | :--- |
| **Blok 1** | Fondasi Workspace Orchestrator | **SELESAI** | Docker Compose, Caddyfile, `.env`, aturan trunk-based aktif pada branch `main`. |
| **Blok 2** | Scaffold Backend Go Modular Monolith | **SELESAI** | 5 migrasi DDL SQL, 5 modul domain, seeder, live reload Air, 22 unit test (100% lulus), merged ke `main`. |
| **Blok 3** | Inisialisasi Repositori Frontend React 19 SPA | **SELESAI** | Vite React 19, Tailwind CSS, 8 komponen UI dasar, Zustand stores, 14 unit test Vitest, Dockerfile dev siap. |
| **Blok 4** | Integrasi Konkurensi Home Care & Payment | **SELESAI** | Redis soft-lock slot epoch, webhook mutex 30s, verifikasi nominal tagihan, Snap token riil, 100 concurrent test (1 sukses 99 konflik), serta UI booking, auth, dan payment modal. |
| **Fondasi** | Setup Fondasi Rekayasa Perangkat Lunak Senior | **SELESAI** | IDE multi-root, `log/slog` JSON + `X-Request-ID`, narasi audit trail, RBAC/ABAC granular, FCM & Gmail SMTP, multipart storage volume, Swagger UI, serta batas presisi DB (migrasi 000008). |
| **Blok 5** | Mesin Telekonsultasi & Real-Time Gateway | **SELESAI** | Broker real-time Redis Pub/Sub, tiket single-use Lua, aktivasi kehadiran ganda, SLA ruang tunggu 10m, batas 30m, WebRTC React 19 UI, dan e-prescription. |
| **Blok 6** | Logistik Ambulans & Geospasial | **SELESAI** | Backend `main` menangani area layanan, alokasi atomik armada, telemetri, WebSocket, dan penagihan setelah tiba di rumah sakit. |
| **Blok 7** | Infrastruktur Cloud, CI/CD & Kesiapan Produksi | **DI LUAR CAKUPAN** | Jadwal awal dipertahankan sebagai riwayat di ADR-007. [ADR-011](adr/adr-011-evolusi-ke-microservices.md) menetapkan pemasangan lokal di workspace. |
| **Microservices** | Pemisahan proses backend dan pemasangan lokal | **DALAM PENGERJAAN** | Backend `main` masih modular monolith. Fondasi event, proyeksi identity, saga pembayaran, reporting, notifikasi, dan pemisahan FK lintas domain sudah masuk. |

---

### 3. Pemasangan Microservices

1. Backend menyiapkan tujuh proses, migrasi per layanan, dan gRPC internal dari domain pesanan ke payment. Workspace belum menjalankan tujuh layanan terpisah.
2. Pemasangan dimulai di Docker Compose. Siapkan pembagian rute Caddy, database, dan role per layanan, lalu periksa hasil penyalinan data dan alur transaksi.
3. Jalankan susunan layanan yang sama di Kubernetes lokal dan periksa kembali alur lintas layanan.
4. Monolith dipertahankan selama peralihan dan baru dihapus setelah Compose serta Kubernetes lokal bisa menjalankan susunan baru.


