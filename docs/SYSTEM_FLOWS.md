# Diagram Alur Sistem & Rekonsiliasi Kegagalan

## Repositori: bridge-care/workspace

Dokumen ini memodelkan interaksi end-to-end sistem Bridge Care, mencakup mitigasi kegagalan, pembatalan terdistribusi, dan alur pemulihan konsistensi data.

### 1. Saga Pembayaran dan Refund

Diagram menunjukkan batas domain di backend `main`, yang masih berjalan sebagai monolith. Relay membaca `outbox` dan mengirim langsung dalam proses jika `NATS_URL` kosong. Pemasangan proses terpisah mengikuti [ADR-011](adr/adr-011-evolusi-ke-microservices.md).

```mermaid
sequenceDiagram
    participant O as Pemilik pesanan
    participant P as Payment
    participant M as Midtrans
    participant R as Relay event
    participant A as Admin
    O->>P: CreateSnapTransaction untuk order_id
    P->>M: Minta token Snap
    M-->>P: Token Snap
    P-->>O: Token Snap
    M->>P: Webhook pelunasan
    P->>P: Verifikasi tanda tangan, nominal, dan idempotensi
    P->>P: Simpan SETTLEMENT, CREDIT, dan payment.settled dalam satu transaksi
    P-->>M: Akui webhook setelah commit
    P-->>R: payment.settled dari outbox
    R-->>O: payment.settled
    alt Pesanan dapat dikonfirmasi
        O->>O: Terapkan pelunasan dan isi paid_at
    else Pesanan tidak dapat dikonfirmasi
        O->>O: Simpan REQUIRES_REFUND, refund_reason, dan paid_at
    end
    O-->>R: order_changed dari outbox
    R-->>P: order_changed
    P->>P: Terapkan snapshot ke payment_orders
    opt Refund memenuhi syarat
        A->>P: POST /api/v1/admin/refunds
        P->>P: Simpan REFUND, DEBIT, dan payment.refunded dalam satu transaksi
        P-->>R: payment.refunded dari outbox
        R-->>O: payment.refunded
        O->>O: Simpan REFUNDED dan order_changed
    end
```

- Checkout booking memakai soft lock Redis 900 detik. Permintaan yang gagal memperoleh kunci mendapat konflik; exclusion constraint PostgreSQL tetap mencegah konfirmasi slot yang bertabrakan. Pesanan bisa tetap `PENDING_PAYMENT` saat pembayaran sudah tercatat. Konfirmasi menerapkan `CONFIRMED` untuk booking, `PAID_WAITING_DOCTOR` untuk konsultasi, dan `COMPLETED` untuk ambulans yang sudah tiba.
- Jika pembuatan Snap gagal untuk booking atau konsultasi, API mengembalikan `503` dan mencoba membatalkan pesanan baru. Booking juga melepas soft lock.
- Refund manual, termasuk ambulans, menunggu `REQUIRES_REFUND` di `payment_orders` dan pembayaran `SETTLEMENT` atau `CAPTURE`. Endpoint mencatat refund dan ledger tanpa memanggil Midtrans untuk mengembalikan dana.
- Penutupan pembayaran juga memakai `payment.closed`. Untuk pelunasan tanpa bukti `paid_at` di salinan pesanan, worker menulis ulang event settlement ke `outbox` mulai setelah 2 menit, dengan jeda berlipat dua hingga 24 jam. Pengiriman ulang tidak menambah kredit.

### 2. Alur Telekonsultasi: Secure WS Handshake, Pub/Sub, & Server-Side Timeout

Klien meminta tiket lewat `POST /api/v1/consultations/{id}/ws-ticket` dengan access token pada header `Authorization: Bearer`. Server menyimpan tiket di `ticket:ws:consultation:{ticket}` selama 30 detik. Saat klien membuka `/ws/consultations?ticket={ticket}`, skrip Lua membaca dan menghapus tiket sebelum koneksi dibuka. Parameter `ticket` berisi tiket acak, bukan JWT atau hash tiket.

Sesuai [ADR-008](adr/adr-008-aktivasi-telekonsultasi-kehadiran-ganda-dan-batas-ruang-tunggu.md), hitungan 30 menit dimulai ketika kedua pihak hadir dan `actual_started_at` dicatat. Hub memeriksa kehadiran pada ruang yang sama di prosesnya sendiri. Redis Pub/Sub meneruskan event ruang, tetapi pemeriksaan kehadiran tidak dilakukan lintas hub.

```text
| Klien (dokter/pasien)     | API / Hub konsultasi        | Redis                       | PostgreSQL / Worker                |
|---------------------------|-----------------------------|-----------------------------|------------------------------------|
| 1. Minta tiket Bearer     | Terbitkan tiket             | Simpan tiket (30 detik)     |                                    |
| 2. Hubungkan WebSocket    | Baca parameter ticket       | Baca dan hapus via Lua      |                                    |
| 3. Terima 101             | Daftarkan koneksi ke ruang  | Pub/Sub ruang               |                                    |
| 4. Kedua pihak hadir      | Periksa kehadiran dalam hub |                             | Catat ACTIVE dan actual_started_at |
|    dan sesi diaktifkan    | Siarkan SESSION_ENGAGED     | Jadwalkan batas 1.800 detik |                                    |
| 5. Kirim chat / SDP       | Relay chat / SDP            | Teruskan pesan Pub/Sub      |                                    |
| 6. Batas waktu tercapai   |                             | Ambil jadwal jatuh tempo    | Worker catat CONSULTATION_ENDED    |
|                           | Terima event terminasi      | Siarkan SESSION_TERMINATED  |                                    |
| 7. Terima event dan tutup | Kirim event, tutup koneksi  |                             |                                    |
```

### 3. Dispatch dan Penagihan Ambulans

Ambulans memeriksa poligon area layanan dan mengalokasikan armada tersedia lewat `FOR UPDATE SKIP LOCKED`. Penugasan armada dan pembuatan permintaan disimpan dalam satu transaksi. Penagihan baru dimulai setelah ambulans tiba di rumah sakit.

Klien meminta tiket lewat `POST /api/v1/ambulance/ws-ticket` dengan access token pada header `Authorization: Bearer`. Server menyimpan tiket dengan cakupan aksesnya selama 30 detik di `ticket:ws:ambulance:{ticket}`. Saat klien membuka `/ws/ambulance?ticket={ticket}`, skrip Lua membaca dan menghapus tiket sebelum koneksi dibuka.

```mermaid
sequenceDiagram
    participant D as Pengemudi
    participant B as Ambulance
    participant P as Payment
    participant U as Pasien
    D->>B: Laporkan ARRIVED_HOSPITAL
    B->>B: Simpan status dan tandai penagihan PENDING bila ada tarif
    B->>P: CreateSnapTransaction
    alt Tagihan berhasil dibuat
        P-->>B: Detail Snap
    else Percobaan awal gagal
        B-->>D: Respons dengan payment_details kosong
        B-->>U: Status tiba melalui WebSocket
        loop Sampai tagihan terbit atau settlement diterapkan
            B->>P: Coba kembali menerbitkan tagihan awal
        end
    end
    opt Tagihan berhasil terbit
        B->>B: Tandai penagihan ISSUED
        B-->>U: Kirim detail tagihan melalui WebSocket
    end
```

Tagihan Snap ambulans berlaku 24 jam. Setelah kedaluwarsa, tagihan tidak diterbitkan ulang otomatis. Selama ambulans masih dalam perjalanan, event settlement belum dapat diterapkan. Setelah ambulans tiba, settlement yang cocok menyelesaikan pesanan melalui saga pada bagian 1. Jika status diubah lewat API, hanya admin atau pengemudi yang ditugaskan boleh meminta transisi `ARRIVED_HOSPITAL` ke `COMPLETED`, dan permintaan ditolak jika `paid_at` masih kosong.

### 4. Alur Akses Berkas Medis & Kredensial Terproteksi

Seluruh berkas STR, SIP, dan lampiran obrolan tidak lagi disajikan melalui rute publik `/uploads/*`:

1. Klien mengunggah berkas melalui `POST /api/v1/uploads/documents` dengan autentikasi Bearer JWT; server menyimpan berkas di disk tertutup dan mencatat kepemilikan berkas.
2. Respons API mengembalikan jalur internal `/api/v1/uploads/{id}` berbasis UUID.
3. Pengambilan berkas wajib melalui `GET /api/v1/uploads/{id}` memakai header `Authorization: Bearer`. Server memverifikasi bahwa pemanggil adalah `ADMIN`, pemilik unggahan, atau peserta konsultasi yang mereferensikan berkas tersebut, lalu mengirim respons dengan `X-Content-Type-Options: nosniff`, `Content-Security-Policy: default-src 'none'; sandbox`, `Cache-Control: private, no-store`, dan `Content-Disposition`.
4. Antarmuka web memuat berkas menjadi Blob/ObjectURL sementara di memori dan mencabutnya saat komponen ditutup.

### 5. Penyebaran Data Identity

```mermaid
flowchart LR
    I[Identity menulis perubahan sumber dan outbox dalam satu transaksi] --> R[Relay event]
    R --> U[identity.user_changed]
    R --> P[identity.provider_changed]
    R --> F[identity.file_uploaded]
    U --> B[booking_users]
    U --> C[consultation_users]
    U --> A[ambulance_users]
    U --> N[notification_users]
    P --> BP[booking_providers]
    P --> CP[consultation_providers]
    P --> RP[reporting_providers]
    F --> CF[consultation_files]
```

Konsumen memperbarui proyeksi hanya jika versi event lebih baru. Data medis tidak dikirim lewat event. Jika proyeksi identity perlu dipulihkan, `cmd/republish` menerbitkan event baru dari keadaan sumber terkini, bukan memutar ulang event lama yang telah kedaluwarsa.

### 6. Pengiriman Notifikasi

```mermaid
flowchart TD
    I[identity.user_changed] --> C[Salin kontak ke notification_users]
    O[order_changed] --> D[Salin referensi ke notification_orders]
    O --> Q[Antrekan perubahan status yang didukung]
    P[payment.settled atau payment.refunded] --> Q
    Q --> W[Pengirim membaca notification_deliveries]
    C --> W
    D --> W
    W --> S[Kirim email jika SMTP dikonfigurasi dan akun aktif]
    S --> L[Catat hasil akhir di notification_logs]
```

Antrean dideduplikasi berdasarkan jenis dan referensi pesanan, kejadian, serta kanal. Snapshot pesanan hasil `republish` tidak mengantrekan notifikasi; event yang umurnya lebih dari 24 jam dilewati. Pengirim mencoba sampai delapan kali saat gagal. Jika penyedia sudah menerima email tetapi hasilnya belum tercatat, percobaan ulang dapat mengirim email kedua. Push FCM belum tersedia bagi pengguna karena belum ada pendaftaran perangkat.
