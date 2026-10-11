# Rencana Implementasi Terpadu Platform Bridge Care

## Repositori: bridge-care/workspace

Dokumen ini mendefinisikan arsitektur implementasi, pemetaan komponen lintas layanan, serta status pelaksanaan menyeluruh dari lapisan basis data, backend Go Modular Monolith, hingga frontend React 19 SPA.

---

### 1. Matriks Dekomposisi Modul & Fitur (End-to-End)

#### 1.1 Modul Autentikasi & Kontrol Akses (Identity & Access Management)
- **Komponen Backend (`backend/internal/domain/auth/`):**
  - `handler.go`: Endpoint registrasi pasien, registrasi nakes, login multi-peran, dan profil pengguna.
  - `service.go`: Hashing kata sandi (bcrypt), penerbitan token JWT (disimpan dalam cookie HTTP-only), evaluasi otorisasi granular RBAC dan ABAC.
  - `repository.go`: Kueri tabel pengguna dan profil dengan driver `pgx/v5`.
  - `models.go`: DTO validasi request (`RegisterPatientRequest`, `RegisterProviderRequest`, `LoginRequest`).
- **Skema Basis Data (`backend/migrations/`):**
  - Tabel `users`, `user_profiles`, dan `healthcare_providers`.
- **Komponen Frontend (`frontend/src/features/auth/`):**
  - Halaman login multi-peran (`LoginPage.tsx`).
  - Halaman registrasi pasien dan form pendaftaran nakes disertai upload berkas STR/SIP (`RegisterPage.tsx`).
  - Route guards berbasis otorisasi peran (`ProtectedRoute.tsx`, `RoleGuard.tsx`).
  - Pengelolaan state otentikasi global via Zustand (`useAuthStore.ts`).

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
  - `handler.go`: Endpoint reservasi konsultasi, penerbitan tiket WebSocket sekali pakai (`POST /ws-ticket`), dan resume medis.
  - `service.go`: Orkestrasi verifikasi tiket acak berumur 30 detik via script Lua Redis, manajemen Pub/Sub relai chat dan WebRTC signaling.
  - `repository.go`: Penyimpanan riwayat percakapan (`consultation_messages`) dan pembaruan status sesi.
  - `models.go`: Struktur frame WebSocket (`chat_message`, `webrtc_signal`, `session_timeout`).
  - Background Worker (`backend/cmd/worker/main.go`): Ticker pemantau durasi 1.800 detik (30 menit) dengan terminasi sepihak koneksi frame WebSocket.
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
  - `handler.go`: Endpoint pemanggilan darurat, pelaporan status perjalanan pengemudi, dan pengiriman telemetri GPS.
  - `service.go`: Validasi geospasial poligon batas area terlayani, perhitungan armada terdekat via fungsi PostGIS `ST_Distance`.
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
  - `handler.go`: Endpoint pembuatan invoice Midtrans Snap dan penerimaan webhook callback.
  - `service.go`: Verifikasi cryptographic hash SHA-512, pencocokan nilai nominal tagihan, dan rekonsiliasi kompensasi late-webhook.
  - `repository.go`: Penguncian transaksi via Redis mutex, penulisan tabel idempotensi `payment_webhook_events`, dan pencatatan `financial_ledger_entries`.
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
  - Integrasi menyeluruh lintas tabel master dan transaksional.
- **Komponen Frontend (`frontend/src/features/admin/`):**
  - Antarmuka verifikasi nakes dan peninjauan dokumen STR/SIP (`ProviderApprovalTable.tsx`).
  - Antarmuka pengelolaan master katalog tindakan (`CatalogManagementView.tsx`).
  - Antarmuka registrasi armada ambulans (`FleetManagementView.tsx`).
  - Konsol inspeksi mutasi ledger finansial dan aksi refund manual (`FinancialAuditLedger.tsx`).
  - Dashboard visualisasi metrik operasional (`OperationsMetricsDashboard.tsx`).

---

### 2. Status Eksekusi Berdasarkan Alur Kerja

Berdasarkan urutan kerja pada `.agents/workflows/INSTRUCTION.md`:

| Blok | Deskripsi Blok Kerja | Status Eksekusi | Keterangan Verifikasi |
| :--- | :--- | :--- | :--- |
| **Blok 1** | Fondasi Workspace Orchestrator | **SELESAI** | Docker Compose, Caddyfile, `.env`, aturan trunk-based `.agents/AGENTS.md` aktif pada branch `main`. |
| **Blok 2** | Scaffold Backend Go Modular Monolith | **SELESAI** | 5 migrasi DDL SQL, 5 modul domain, seeder, live reload Air, 22 unit test (100% lulus), merged ke `main`. |
| **Blok 3** | Inisialisasi Repositori Frontend React 19 SPA | **ANTREAN AKTIF** | Dokumen panduan siap (`UI_GUIDELINES.md`, `STATE_MANAGEMENT_MAP.md`). Kode aplikasi belum diinisialisasi. |
| **Blok 4** | Integrasi Konkurensi Home Care & Payment | **TERJADWAL** | Menunggu penyelesaian antarmuka frontend Blok 3 untuk pengujian alur reservasi live. |
| **Blok 5** | Mesin Telekonsultasi & Real-Time Gateway | **TERJADWAL** | Menunggu penyelesaian antarmuka frontend Blok 3 untuk pengujian integrasi WebRTC dan WebSocket. |
| **Blok 6** | Logistik Ambulans & Geospasial | **TERJADWAL** | Menunggu penyelesaian antarmuka frontend Blok 3 untuk pengujian visual tracking Leaflet. |

---

### 3. Panduan Eksekusi Blok Kerja Selanjutnya (Blok 3)

1. **Pembuatan Branch Fitur:**
   - Direktori `frontend/`: Buat branch baru `feat/frontend-scaffold`.
2. **Inisialisasi Aplikasi:**
   - Eksekusi instalasi Vite + React 19 + TypeScript Strict Mode.
   - Pemasangan pustaka pendukung: Tailwind CSS, TanStack Query v5, Zustand, React Router v7, Lucide React, Leaflet, dan React Leaflet.
3. **Penyelarasan Desain & Struktur Direktori:**
   - Penerapan token warna dan tipografi sesuai `frontend/docs/registry/COMPONENT_TOKENS.md`.
   - Pembentukan struktur fitur modular pada `src/features/` (`auth`, `booking`, `consultation`, `ambulance`, `payment`, `admin`).
4. **Kontainerisasi & Integrasi Lingkungan:**
   - Penyusunan `frontend/Dockerfile` untuk dev server dengan HMR.
   - Verifikasi perutean reverse proxy Caddy (`http://localhost`) menuju layanan frontend.
