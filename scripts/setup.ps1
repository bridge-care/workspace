$ErrorActionPreference = "Stop"

Write-Host "Inisialisasi lingkungan Bridge Care Workspace..." -ForegroundColor Cyan

if (-not (Test-Path ".env")) {
    Copy-Item ".env.example" ".env"
    Write-Host "Berkas .env berhasil disalin dari .env.example." -ForegroundColor Green
} else {
    Write-Host "Berkas .env sudah tersedia." -ForegroundColor Yellow
}

try {
    docker info > $null 2>&1
    Write-Host "Docker daemon terverifikasi aktif." -ForegroundColor Green
} catch {
    Write-Host "Peringatan: Docker daemon belum berjalan. Nyalakan Docker Desktop terlebih dahulu." -ForegroundColor Red
    exit 1
}

Write-Host "Mengunduh image pihak ketiga resmi (PostgreSQL PostGIS, Redis, Mailpit, Caddy)..." -ForegroundColor Cyan
docker compose pull postgres redis mailpit caddy

$repos = @("backend", "frontend")
foreach ($repo in $repos) {
    if (Test-Path "$repo/.git") {
        Write-Host "Subdirektori $repo terdeteksi sebagai repositori Git mandiri." -ForegroundColor Green
    } else {
        Write-Host "Catatan: Subdirektori $repo belum terinisialisasi sebagai repositori Git mandiri." -ForegroundColor Yellow
    }
}

Write-Host ""
Write-Host "Setup workspace lokal berhasil diselesaikan." -ForegroundColor Cyan
Write-Host "Instruksi selanjutnya:" -ForegroundColor White
Write-Host "  1. Jalankan basis data, redis, dan mailpit: docker compose up -d postgres redis mailpit" -ForegroundColor Gray
Write-Host "  2. Periksa status kontainer:       docker compose ps" -ForegroundColor Gray
