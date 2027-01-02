# Glosarium Istilah Teknis

Dokumen ini mendefinisikan istilah teknis dan domain bisnis yang digunakan pada arsitektur platform Bridge Care.

| Istilah | Definisi Teknis |
| :--- | :--- |
| **Soft Lock** | Penguncian entri terdistribusi berbasis Redis key-value dengan batasan waktu tertentu (Time To Live / TTL) sebelum transaksi diselesaikan. |
| **Hard Lock** | Penegakan integritas data pada tingkat mesin PostgreSQL menggunakan constraint relasional (GiST Exclusion Constraint) untuk mencegah duplikasi slot. |
| **Double-Booking** | Kondisi anomali di mana satu mitra medis dialokasikan ke lebih dari satu reservasi pada rentang waktu yang saling beririsan. |
| **Single-Use Ticket** | Token kriptografis berumur 30 detik yang digunakan untuk inisiasi koneksi WebSocket guna mencegah transmisi JWT pada URL query string. |
| **Bounding Box** | Poligon koordinat batas minimum dan maksimum wilayah operasional yang diizinkan untuk layanan ambulans darurat. |
| **FOR UPDATE SKIP LOCKED** | Klausa penguncian tingkat baris non-blocking di PostgreSQL yang melewati baris yang sedang dikunci transaksi lain. |
| **Idempotency** | Karakteristik operasi di mana pemrosesan payload yang identik secara berulang menghasilkan status akhir yang sama tanpa mutasi ganda. |
| **Late Webhook** | Webhook pelunasan yang tiba setelah masa pembayaran atau penahanan slot berakhir. Jika pesanan tak dapat dikonfirmasi, dana tetap dicatat dan pesanan membutuhkan refund. |
| **Ledger Finansial** | Catatan mutasi dana append-only: `CREDIT` untuk pelunasan dan `DEBIT` untuk refund. Alasan kegagalan konfirmasi disimpan pada pesanan dan salinannya di `payment_orders`. |
| **Outbox** | Tabel `outbox` yang menyimpan event dalam transaksi yang sama dengan perubahan data. Relay menerbitkannya setelah commit. |
| **Inbox** | Tabel `inbox` yang menyimpan ID event per konsumen dalam transaksi pemrosesan untuk mencegah mutasi ganda. |
| **Proyeksi** | Salinan data milik layanan lain untuk kebutuhan lokal. Versi event mencegah snapshot lama menimpa data yang lebih baru. |
| **Saga** | Rangkaian transaksi lintas domain yang terhubung melalui event. Jika pesanan tidak dapat dikonfirmasi setelah pelunasan, refund ditangani lewat transaksi berikutnya. |
| **Republish** | Subperintah `republish` pada biner layanan pemilik data untuk menerbitkan snapshot terkini dan membangun kembali proyeksi tanpa memutar ulang riwayat broker. |
| **Dead Event** | Event yang gagal diproses 10 kali dan dicatat di `dead_events` bersama penanda deduplikasi di `inbox`. |
