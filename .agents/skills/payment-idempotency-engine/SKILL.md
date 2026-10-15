---
name: payment-idempotency-engine
description: Panduan pemrosesan webhook pembayaran Midtrans yang idempoten, verifikasi hash SHA-512, penguncian mutex Redis, dan mutasi status REQUIRES_REFUND.
---

# Payment Idempotency Engine Skill

Skill ini mengatur penanganan transaksi pembayaran Midtrans, verifikasi integritas payload, dan pencegahan pemrosesan ganda.

## Penguncian Mutex Webhook

Handler webhook wajib mengunci order_id pada Redis sebelum mengevaluasi isi pesan:

```text
SET lock:webhook:{order_id} 1 NX EX 30
```

Kunci di atas kedaluwarsa dalam 30 detik untuk memastikan satu event diproses secara serial oleh worker.

## Verifikasi Hash SHA-512

Integritas notifikasi diverifikasi dengan membandingkan nilai signature_key dari header atau payload:

```text
SHA512(order_id + status_code + gross_amount + server_key)
```

Jika hasil kalkulasi hash tidak identik dengan signature_key yang dikirimkan penyedia layanan pembayaran, request wajib ditolak dengan kode status HTTP 401 Unauthorized.

## Validasi Nominal dan Dedup Event

1. Nilai gross_amount dari payload wajib sama persis dengan total_amount pada catatan pesanan.
2. Setiap transaksi yang berhasil dievaluasi wajib dicatat pada tabel payment_webhook_events dengan constraint unik ganda (order_id, transaction_status).

## Penanganan Tabrakan Reservasi

Apabila notifikasi pembayaran berhasil diverifikasi namun slot layanan telah terkunci oleh transaksi lain pada PostgreSQL, sistem wajib memutasi status order ke REQUIRES_REFUND dan mencatat instruksi kompensasi.

Dokumentasi detail skema webhook dan alur kompensasi tersedia pada berkas [MIDTRANS_WORKFLOW.md](./reference/MIDTRANS_WORKFLOW.md).
