# Panduan Perintah Baris Perintah (CLI Cheatsheet) Orchestrator Workspace

Dokumen ini memuat kumpulan perintah operasional terpadu pada tingkat root workspace meta-repository Bridge Care.

---

## 1. Inisialisasi Lingkungan & Variabel Lingkungan

### A. Duplikasi Berkas Konfigurasi Lingkungan
```bash
cp .env.example .env
```
`POSTGRES_PASSWORD` di `.env` wajib terisi sebelum layanan dinyalakan. Skrip pada bagian B mengisinya dengan nilai acak bila masih kosong, dan juga membuat `.env` bila belum ada.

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

### B. Menjalankan Layanan Basis Data, Cache, dan Email Uji Saja
```bash
docker compose up -d postgres redis mailpit
```

### Peta Alokasi Port Lokal (`127.0.0.1`)

| Layanan | Port Internal Kontainer | Port Host | Variabel Lingkungan |
| :--- | :--- | :--- | :--- |
| Backend API dan WebSocket | `8080` | `28480` | `BACKEND_HOST_PORT` |
| Frontend Vite Dev Server (Host) | `5173` | `28481` | `VITE_DEV_PORT` di `frontend/.env` |
| PostgreSQL 16 + PostGIS | `5432` | `28482` | `POSTGRES_HOST_PORT` |
| Redis 8 | `6379` | `28483` | `REDIS_HOST_PORT` |
| Mailpit SMTP | `1025` | `28485` | `MAILPIT_SMTP_PORT` |
| Mailpit Web UI | `8025` | `28486` | `MAILPIT_WEB_PORT` |
| Caddy Reverse Proxy HTTP | `80` | `28488` | `CADDY_HTTP_PORT` |

Port `28484`, `28487`, dan `28489` dicadangkan untuk kebutuhan tambahan.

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

### F. Menghentikan Layanan Aplikasi Tanpa Mematikan Basis Data
```bash
docker compose stop backend backend-worker frontend caddy
```

### G. Memulai Kembali Layanan Aplikasi yang Dihentikan
```bash
docker compose start backend backend-worker frontend caddy
```

### H. Pembersihan Total Kontainer dan Volume Basis Data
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

---

## 5. Mode Alur Kerja Hybrid (Hemat Memori Pengembangan Lokal)

### A. Menjalankan Dependensi Infrastruktur di Kontainer
```bash
docker compose up -d postgres redis mailpit
```

### B. Menjalankan Server REST API di Terminal Host Lokal
```bash
cd backend && go run cmd/api/main.go
```

### C. Menjalankan Frontend Web SPA di Terminal Host Lokal
```bash
cd frontend && npm run dev
```

### D. Menjalankan Background Worker di Terminal Host Lokal (On-Demand)
```bash
cd backend && go run cmd/worker/main.go
```

---

## 6. Pemeliharaan dan Troubleshooting Engine Docker Headless WSL2

### A. Memeriksa Status Layanan Docker Daemon di WSL2
```bash
wsl -u root -e systemctl status docker
```

### B. Menyalakan Ulang Layanan Docker Daemon di WSL2
```bash
wsl -u root -e systemctl restart docker
```

### C. Mengosongkan Cache Lookup Perintah pada Git Bash
```bash
hash -r
```

### D. Merestart Virtual Machine WSL2 dan Alokasi Memori
PowerShell:
```powershell
wsl --shutdown
```

