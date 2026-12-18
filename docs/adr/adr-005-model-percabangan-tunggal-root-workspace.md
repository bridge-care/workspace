# ADR-005: Model Percabangan Tunggal Khusus Root Orchestrator Workspace

**Tanggal:** 2026-10-11  
**Status:** Digantikan oleh adr-009-isolasi-cabang-fitur-dan-proteksi-ruleset-organisasi.md

## Konteks

Pada tahap awal inisiasi proyek, repositori root `workspace` hanya memuat konfigurasi kontainer, reverse proxy, skrip lingkungan, dan dokumen arsitektur tanpa kode aplikasi layanan. Dibutuhkan aturan alur kerja Git untuk membedakan pengelolaan konfigurasi orkestrasi di root dari repositori layanan `backend` dan `frontend`.

## Alternatif

1. Mewajibkan isolasi cabang fitur dan Pull Request pada seluruh repositori termasuk `workspace`.
2. Membebaskan kewajiban cabang fitur khusus pada `workspace` dengan mengizinkan dorongan langsung ke cabang `main` (terpilih pada saat itu).

## Keputusan

Meniadakan kewajiban pembuatan cabang fitur pada repositori root `workspace` dan mengeksekusi perubahan konfigurasi orkestrasi langsung pada cabang `main`, sementara repositori layanan `backend` dan `frontend` tetap memakai cabang fitur serta alur Pull Request.

## Konsekuensi

Perubahan konfigurasi kontainer dan dokumentasi awal tidak melalui peninjauan Pull Request sehingga berisiko meloloskan kesalahan konfigurasi langsung ke `main` serta bertabrakan ketika proteksi cabang diterapkan di tingkat repositori GitHub.

## Status Implementasi

Tidak lagi berlaku dan digantikan oleh `adr-009-isolasi-cabang-fitur-dan-proteksi-ruleset-organisasi.md`. Cabang `main` pada `bridge-care/workspace` kini dilindungi ruleset `trunk-based-main-protection` yang menolak push langsung dan mewajibkan integrasi melalui Pull Request.
