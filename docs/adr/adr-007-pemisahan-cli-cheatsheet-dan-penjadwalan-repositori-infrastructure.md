# ADR-007: Pemisahan Lingkup CLI Cheatsheet dan Penjadwalan Repositori Infrastructure pada Blok 7

**Tanggal:** 2026-10-14  
**Status:** Diterima untuk pemisahan panduan CLI. Penjadwalan infrastruktur digantikan oleh [ADR-011](adr-011-evolusi-ke-microservices.md).

## Konteks

Pengembang membutuhkan panduan perintah CLI yang jelas tanpa mencampuradukkan instruksi orkestrasi kontainer lintas layanan dengan perintah teknis spesifik backend atau frontend. Di sisi lain, penyediaan repositori `infrastructure` terlalu dini berisiko mengalihkan fokus sebelum modul bisnis inti selesai dibangun.

## Alternatif

1. Menyatukan seluruh perintah CLI di root dan langsung membuat repositori `infrastructure` sejak awal: mengaburkan batas tanggung jawab antarrepositori dan memicu rekayasa infrastruktur sebelum kontrak layanan stabil.
2. Memisahkan panduan CLI per repositori dan menunda inisiasi repositori `infrastructure` hingga Blok 7 (terpilih).

## Keputusan

Membagi dokumentasi CLI menjadi tiga cakupan independen: `docs/CLI_CHEATSHEET.md` di root untuk orkestrasi Docker Compose dan kontainer lintas layanan, `backend/docs/CLI_CHEATSHEET.md` untuk operasional layanan Go, serta `frontend/docs/CLI_CHEATSHEET.md` untuk operasional antarmuka React.

Riwayat: keputusan awal menjadwalkan repositori `bridge-care/infrastructure` di Blok 7 setelah modul fungsional selesai diverifikasi. ADR-011 mengganti jadwal tersebut dengan Docker Compose lalu Kubernetes lokal di repo workspace. Cloud dan repo `infrastructure` di luar cakupan evolusi ini.

## Konsekuensi

Dokumentasi operasional tetap ringkas sesuai batas repositori dan pengembangan berfokus menuntaskan fitur inti aplikasi terlebih dahulu. Pada keputusan awal, pemisahan ini juga menunda penyediaan konfigurasi cloud produksi.

## Status Implementasi

Ketiga berkas panduan CLI (`docs/CLI_CHEATSHEET.md`, `backend/docs/CLI_CHEATSHEET.md`, dan `frontend/docs/CLI_CHEATSHEET.md`) sudah tersedia di masing-masing repositori. Jadwal Blok 7 dipertahankan di atas sebagai riwayat.
