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

### B. Menjalankan Layanan Basis Data, Cache, dan Email Uji Saja
```bash
docker compose up -d postgres redis mailpit
```
Catatan pengembangan di workstation dengan layanan shared Docker (`local-postgres`, `local-redis`, `local-mailpit` pada port `5432`, `6379`, dan `1025`): lewati perintah compose di atas lalu arahkan `backend/.env` ke basis data terisolasi `bridgecare_dev` dan Redis DB index `7`.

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
docker compose up -d postgres redis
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

