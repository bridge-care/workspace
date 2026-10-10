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
| **Late Webhook** | Notifikasi callback dari payment gateway yang tiba setelah masa berlaku transaksi habis dan slot telah dialokasikan ke pihak lain. |
| **Ledger Kompensasi** | Catatan akuntansi finansial berformat append-only untuk mendokumentasikan mutasi dana pengembalian (refund). |
