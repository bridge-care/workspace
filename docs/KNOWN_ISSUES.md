# Masalah Diketahui & Catatan Mitigasi (Known Issues)

Dokumen ini mendokumentasikan anomali sistem, batasan operasional, dan mitigasi teknis terverifikasi.

## ISSUE-001: Kontensi Kunci Baris pada Dispatch Ambulans dan Mutasi GPS
- **Deskripsi:** Query dispatch ambulans menggunakan klausa `FOR UPDATE SKIP LOCKED`. Jika pengemudi melakukan mutasi koordinat GPS tepat pada saat query alokasi berjalan, baris armada tersebut terkunci sementara dan terlewati oleh seleksi dispatch.
- **Status Resolusi:** Teratasi. Tabel terisolasi `ambulance_telemetry_locations` telah diimplementasikan pada skema basis data untuk menerima koordinat berkala driver, menjaga baris `ambulance_fleets` bebas dari lock contention selama alokasi dispatch.

## ISSUE-002: Penanganan Webhook Kedaluwarsa (Late Settlement)
- **Deskripsi:** Callback pembayaran dari payment gateway dapat diterima setelah masa soft-lock Redis habis (900 detik) dan slot layanan telah dipesan oleh pengguna lain.
- **Status Resolusi:** Payment mencatat satu entri `CREDIT` saat pelunasan. Jika exclusion constraint menolak konfirmasi, booking mencatat `REQUIRES_REFUND` dan mengirim `order_changed`. Admin dapat mencatat refund setelah perubahan tersebut masuk ke `payment_orders`.

## ISSUE-003: Diskoneksi Keras Sesi Telekonsultasi
- Penjadwal pada layanan consultation mengakhiri sesi setelah 30 menit. Layanan mengirim `SESSION_TERMINATED` sebelum menutup WebSocket dengan kode `1000`.
- Dokter dapat menyimpan ringkasan melalui `POST /api/v1/consultations/{id}/summary` dalam 15 detik terakhir sesi aktif atau saat statusnya sudah `CONSULTATION_ENDED`.

## ISSUE-004: Push Belum Tersedia bagi Pengguna
- Pengirim FCM sudah ada, tetapi belum ada alur pendaftaran perangkat untuk mengisi `device_tokens` dari aplikasi. Gunakan notifikasi email jika SMTP sudah dikonfigurasi.

## ISSUE-005: Tagihan Ambulans Kedaluwarsa
- Tagihan Snap berlaku 24 jam. Percobaan ulang tagihan awal yang gagal berbeda dari penerbitan ulang tagihan kedaluwarsa. Sistem tidak menerbitkan tagihan baru setelah tagihan yang sudah terbit habis masa berlakunya. Operator perlu memeriksa status pembayaran dan menangani kasusnya secara manual.

## ISSUE-006: Email Dapat Terkirim Dua Kali
- Antrean menolak duplikasi untuk pesanan, kejadian, dan kanal yang sama. Email masih dapat terkirim dua kali jika SMTP menerima pesan tetapi proses berhenti sebelum hasil pengiriman tercatat, lalu antrean mencoba kembali.

## ISSUE-007: Angka Dasbor Dapat Tertinggal
- Reporting menghitung metrik dari proyeksi lokal. Perubahan pesanan, nakes, armada, atau saldo baru terlihat setelah event diterapkan. Untuk keputusan operasional yang tidak bisa menunggu, periksa data pada domain pemiliknya.

## ISSUE-008: Refund Tidak Mengirim Dana ke Pasien
- Aplikasi hanya mencatat refund. Kembalikan dana secara manual di luar aplikasi sebelum admin mencatat refund, karena pasien langsung melihat status bahwa dana sudah dikembalikan setelah pencatatan.

## ISSUE-009: Batas Permintaan lewat Caddy
- Di kind, semua permintaan dari host terlihat berasal dari IP gateway Docker sehingga berbagi satu jatah pembatasan laju. Gunakan Compose untuk menguji pembatasan laju per IP karena IP klien asli terbaca di sana.
- Compose menetapkan `TRUSTED_PROXIES` ke alamat tetap Caddy. Layanan HTTP di belakang Caddy mengabaikan `X-Forwarded-For` dari alamat lain.

## ISSUE-010: Pemindahan Database Bisa Berhenti di Tengah
- Jika penyalinan data gagal pada satu database, database yang sudah berhasil tetap berisi data. Jangan nyalakan trafik sebelum semua pemeriksaan lolos. Gunakan tujuan kosong dari cadangan untuk mengulang salinan; untuk kegagalan republish, lanjutkan perintah yang gagal tanpa mengulang salinan.

## ISSUE-011: Layanan Backend Mulai Ulang Saat Klaster Baru Menyala
- Saat klaster kind pertama kali dinyalakan, pod backend dapat mulai ulang beberapa kali sampai PostgreSQL siap. Tunggu sampai pod backend siap sebelum menguji aplikasi.
