# Masalah Diketahui & Catatan Mitigasi (Known Issues)

Dokumen ini mendokumentasikan anomali sistem, batasan operasional, dan mitigasi teknis terverifikasi.

## ISSUE-001: Kontensi Kunci Baris pada Dispatch Ambulans dan Mutasi GPS
- **Deskripsi:** Query dispatch ambulans menggunakan klausa `FOR UPDATE SKIP LOCKED`. Jika pengemudi melakukan mutasi koordinat GPS tepat pada saat query alokasi berjalan, baris armada tersebut terkunci sementara dan terlewati oleh seleksi dispatch.
- **Status Resolusi:** Teratasi. Tabel terisolasi `ambulance_telemetry_locations` telah diimplementasikan pada skema basis data untuk menerima koordinat berkala driver, menjaga baris `ambulance_fleets` bebas dari lock contention selama alokasi dispatch.

## ISSUE-002: Penanganan Webhook Kedaluwarsa (Late Settlement)
- **Deskripsi:** Callback pembayaran dari payment gateway dapat diterima setelah masa soft-lock Redis habis (900 detik) dan slot layanan telah dipesan oleh pengguna lain.
- **Status Resolusi:** Teratasi. Transaksi basis data mendeteksi benturan via exclusion constraint, memutasi status pesanan ke `REQUIRES_REFUND`, dan mencatat kredit ke `financial_ledger_entries` dengan foreign key `payment_id` yang fleksibel (`NULLABLE`).

## ISSUE-003: Diskoneksi Keras Sesi Telekonsultasi
- **Deskripsi:** Batas 30 menit ditegakkan secara sepihak oleh worker latar belakang dengan mengirim WebSocket CloseFrame (1000). Ada potensi payload teks terakhir atau resume dokter terputus di tengah transmisi.
- **Status Resolusi:** Teratasi. Ditetapkan batas waktu toleransi 15 detik bagi dokter untuk menyimpan ringkasan medis melalui REST API `POST /api/v1/consultations/{id}/summary` setelah koneksi WebSocket tertutup.
