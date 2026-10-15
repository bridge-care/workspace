# Alur Pemrosesan Webhook Pembayaran Midtrans

Dokumen ini mendefinisikan skema tabel pencatatan webhook dan logika penanganan notifikasi pembayaran.

## Skema Tabel Webhook Events

```sql
CREATE TABLE payment_webhook_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id VARCHAR(50) NOT NULL,
    transaction_status VARCHAR(30) NOT NULL,
    status_code VARCHAR(10) NOT NULL,
    gross_amount NUMERIC(12, 2) NOT NULL,
    signature_key CHAR(128) NOT NULL,
    payload JSONB NOT NULL,
    processed_at TIMESTAMP(6) WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_payment_webhook_order_status UNIQUE (order_id, transaction_status)
);
```

Constraint unik ganda pada tabel di atas mencegah eksekusi mutasi berulang untuk order_id dan transaction_status yang sama.

## Logika Verifikasi Hash Go

```go
package payment

import (
	"crypto/sha512"
	"encoding/hex"
)

func VerifySignature(orderID, statusCode, grossAmount, serverKey, expectedSignature string) bool {
	raw := orderID + statusCode + grossAmount + serverKey
	hasher := sha512.New()
	hasher.Write([]byte(raw))
	computed := hex.EncodeToString(hasher.Sum(nil))
	return computed == expectedSignature
}
```

Fungsi di atas menghasilkan hash heksadesimal 128 karakter untuk mencocokkan signature_key dari webhook Midtrans.
