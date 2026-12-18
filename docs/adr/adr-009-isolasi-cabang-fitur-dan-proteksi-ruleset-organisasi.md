# ADR-009: Isolasi Cabang Fitur, Proteksi Ruleset Organisasi, dan Standardisasi ADR

**Tanggal:** 2026-12-19  
**Status:** Diterima

## Konteks

Pengaktifan ruleset cabang pada repositori GitHub di bawah organisasi `bridge-care` membuat ADR-005 (dorongan langsung ke `main` pada `workspace`) bertentangan dengan proteksi cabang aktual di server. Selain itu, organisasi belum memiliki repositori `.github`, pembatasan metode merge linear, pelindungan tag rilis pada repositori source code, serta masih menyimpan catatan keputusan dalam satu berkas monolitik `docs/DECISION_LOG.md` termasuk entri perkakas internal yang bukan keputusan arsitektur sistem.

## Alternatif

1. Mempertahankan dorongan langsung ke `main` pada `workspace` tanpa pembatasan merge maupun proteksi tag: menimbulkan risiko perubahan cabang utama tanpa peninjauan dan memungkinkan penimpaan riwayat maupun tag rilis.
2. Menerapkan ruleset identik (wajib Pull Request, minimal 1 reviewer, dan proteksi tag) pada seluruh repositori termasuk `.github` dan `workspace`: menghambat pemeliharaan berkas komunitas di `.github` serta memicu deadlock self-merge pada organisasi beranggota tunggal saat ini.
3. Menerapkan ruleset berjenjang sesuai peran repositori dan bermigrasi ke format ADR per berkas (terpilih).

## Keputusan

Menggantikan `adr-005-model-percabangan-tunggal-root-workspace.md` dan menetapkan kebijakan tata kelola repositori organisasi `bridge-care` berikut:

1. Seluruh repositori tetap bervisibilitas `public` pada paket GitHub Free agar penegakan Repository Rulesets tetap aktif di tingkat repositori.
2. Repositori `workspace`, `backend`, dan `frontend` diisolasi pengembangannya pada cabang fitur dan diintegrasikan melalui Pull Request dengan ruleset `trunk-based-main-protection` pada `~DEFAULT_BRANCH` (`main`), tanpa aktor bypass, mencakup larangan penghapusan cabang (`deletion`), larangan force push (`non_fast_forward`), kewajiban riwayat linear (`required_linear_history`), serta aturan Pull Request (`required_approving_review_count: 0`, `dismiss_stale_reviews_on_push: true`, `required_review_thread_resolution: true`, `require_extra_approval_for_unattributed_changes: false`, `allowed_merge_methods: ["squash"]`). Pengaturan tingkat repositori dikunci hanya mengizinkan `squash` dan menghapus cabang sumber otomatis setelah merge. Aturan `required_status_checks` belum ditambahkan sebelum workflow CI tersedia pada masing-masing repositori.
3. Repositori publik `bridge-care/.github` dibuat untuk konfigurasi profil serta berkas komunitas organisasi dan dilindungi ruleset `main-basic-protection` pada `~DEFAULT_BRANCH` (`main`) yang hanya menegakkan larangan penghapusan cabang (`deletion`) dan larangan force push (`non_fast_forward`), tanpa kewajiban Pull Request dan tanpa status check.
4. Khusus repositori source code (`backend` dan `frontend`), dipasang tag ruleset `release-tag-protection` pada pola `refs/tags/v*` untuk mencegah penghapusan (`deletion`), force push (`non_fast_forward`), maupun pemindahan atau penimpaan tag rilis yang sudah terbit. Ruleset tag tidak diterapkan pada `workspace` maupun `.github`.
5. Format pencatatan arsitektur pada `workspace` dimigrasi dari berkas tunggal `docs/DECISION_LOG.md` menjadi satu berkas per keputusan pada `docs/adr/adr-xxx-<slug>.md` tanpa berkas indeks terpisah, serta mengeluarkan catatan konfigurasi alat internal lama (ADR-009 sebelumnya) dari direktori ADR arsitektur sistem.

## Konsekuensi

Riwayat cabang `main` pada `workspace`, `backend`, dan `frontend` terjaga linear lewat `squash` merge, tag rilis pada repositori source code terlindungi dari penimpaan, dan pengembang tunggal tetap dapat menggabungkan Pull Request secara mandiri tanpa deadlock persetujuan. Trade-off yang timbul adalah ketergantungan penegakan ruleset pada visibilitas `public` selama organisasi berada pada paket GitHub Free, belum adanya gerbang status check server hingga workflow CI dibuat, serta tidak adanya aktor bypass ketika dibutuhkan perubahan darurat.

## Status Implementasi

Terimplementasi pada organisasi GitHub `bridge-care`: repositori `.github` (`main-basic-protection` ID `29936040`), `workspace` (`trunk-based-main-protection` ID `29931625`), `backend` (`trunk-based-main-protection` ID `29931649` dan `release-tag-protection` ID `29936053`), serta `frontend` (`trunk-based-main-protection` ID `29931645` dan `release-tag-protection` ID `29936057`). Berkas `docs/adr/adr-001` sampai `adr-009` disusun pada cabang fitur `docs/migrasi-format-dan-pembaruan-adr` di repositori `workspace` untuk menggantikan `docs/DECISION_LOG.md`.
