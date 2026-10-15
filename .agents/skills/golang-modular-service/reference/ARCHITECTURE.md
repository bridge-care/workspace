# Arsitektur Modular Monolith Golang

Dokumen ini mendefinisikan struktur paket, isolasi domain, dan penanganan HTTP request pada layanan backend Bridge Care.

## Struktur Direktori Paket

```text
internal/
├── auth/
│   ├── handler.go
│   ├── service.go
│   └── repository.go
├── booking/
│   ├── handler.go
│   ├── service.go
│   └── repository.go
├── consultation/
├── ambulance/
├── payment/
└── platform/
    ├── database/
    └── redis/
```

Struktur di atas memisahkan logika domain secara mandiri dengan platform driver berada pada paket terisolasi.

## Standar Router HTTP Chi

Konstruksi router menggunakan library chi v5 dengan delegasi handler standar:

```go
package booking

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service Service
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.CreateBooking)
	r.Get("/{id}", h.GetBooking)
	return r
}

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) GetBooking(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}
```

Blok kode di atas mendeklarasikan sub-router untuk domain booking dan mengekspos endpoint melalui fungsi handler standar http.HandlerFunc.

## Penanganan Nilai Finansial

Representasi moneter diimplementasikan menggunakan tipe presisi tetap dua digit:

```go
package domain

import (
	"github.com/shopspring/decimal"
)

type PaymentDetail struct {
	TotalAmount decimal.Decimal
	GrossAmount decimal.Decimal
}

func (p PaymentDetail) IsMatch() bool {
	return p.TotalAmount.Equal(p.GrossAmount)
}
```

Blok kode di atas membandingkan dua nilai moneter menggunakan fungsi presisi tinggi tanpa konversi ke representasi bilangan pecahan biner.
