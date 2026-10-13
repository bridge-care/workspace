# Panduan Perintah Baris Perintah (CLI Cheatsheet) Orchestrator Workspace

Dokumen ini memuat kumpulan perintah operasional terpadu pada tingkat root workspace meta-repository Bridge Care.

---

## 1. Inisialisasi Lingkungan & Variabel Lingkungan

### A. Duplikasi Berkas Konfigurasi Lingkungan
```bash
cp .env.example .env
```

### B. Otomasi Inisialisasi Workspace Lokal
Windows PowerShell:
```powershell
powershell -ExecutionPolicy Bypass -File scripts/setup.ps1
```
Git Bash / Linux:
```bash
bash scripts/setup.sh
```

---

## 2. Manajemen Siklus Hidup Kontainer Docker Compose

### A. Menjalankan Seluruh Layanan Kontainer
```bash
docker compose up -d
```

### B. Menjalankan Layanan Basis Data dan Cache Saja
```bash
docker compose up -d postgres redis
```

### C. Memeriksa Status Kontainer Aktif
```bash
docker compose ps
```

### D. Memantau Log Runtime Kontainer Secara Real-Time
```bash
docker compose logs -f
```
Log spesifik layanan:
```bash
docker compose logs -f backend caddy postgres redis
```

### E. Menghentikan Seluruh Kontainer
```bash
docker compose down
```

### F. Pembersihan Total Kontainer dan Volume Basis Data
```bash
docker compose down -v --remove-orphans
```

---

## 3. Eksekusi Perintah Lintas Kontainer Backend

### A. Kompilasi Ulang Image Kontainer
```bash
docker compose build
```

### B. Menjalankan Analisis Statis Kode Go
```bash
docker compose exec backend go vet ./...
```

### C. Menjalankan Perapian Kode Go
```bash
docker compose exec backend gofmt -s -w .
```

### D. Menjalankan Rangkaian Pengujian Unit Backend
```bash
docker compose exec backend go test -v ./...
```

### E. Menjalankan Inisiasi Data Awal (Seeder)
```bash
docker compose exec backend go run cmd/seed/main.go
```

---

## 4. Operasional Repositori Frontend dari Root Workspace

### A. Menjalankan Dev Server Lokal
```bash
npm --prefix frontend run dev
```

### B. Menjalankan Analisis Linter ESLint
```bash
npm --prefix frontend run lint
```

### C. Memeriksa Pemformatan Kode Prettier
```bash
npm --prefix frontend run format:check
```

### D. Menjalankan Pemformatan Kode Prettier
```bash
npm --prefix frontend run format
```

### E. Menjalankan Pengujian Unit Vitest
```bash
npm --prefix frontend run test
```

### F. Menjalankan Pengujian Disertai Cakupan Kode
```bash
npm --prefix frontend run test:coverage
```

### G. Melakukan Kompilasi Produksi Frontend
```bash
npm --prefix frontend run build
```
