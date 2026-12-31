$ErrorActionPreference = "Stop"

Write-Host "Inisialisasi lingkungan Bridge Care Workspace..." -ForegroundColor Cyan

if (-not (Test-Path ".env")) {
    Copy-Item ".env.example" ".env"
    Write-Host "Berkas .env dibuat dari .env.example." -ForegroundColor Green
} else {
    Write-Host "Berkas .env sudah tersedia." -ForegroundColor Yellow
}

$envLines = @(Get-Content ".env")
if ($envLines -match '^POSTGRES_PASSWORD=\s*$') {
    $bytes = New-Object byte[] 24
    [System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
    $postgresPassword = -join ($bytes | ForEach-Object { $_.ToString("x2") })
    $envLines -replace '^POSTGRES_PASSWORD=\s*$', "POSTGRES_PASSWORD=$postgresPassword" | Set-Content ".env" -Encoding ascii
    Write-Host "POSTGRES_PASSWORD diisi dengan nilai acak." -ForegroundColor Green
}

$ErrorActionPreference = "Continue"
docker info *> $null
if ($LASTEXITCODE -ne 0) {
    Write-Host "Peringatan: Docker daemon belum berjalan. Nyalakan Docker Desktop terlebih dahulu." -ForegroundColor Red
    exit 1
}
Write-Host "Docker daemon terverifikasi aktif." -ForegroundColor Green

Write-Host "Mengunduh image pihak ketiga resmi (PostgreSQL PostGIS, Redis, Mailpit, Caddy)..." -ForegroundColor Cyan
docker compose pull postgres redis mailpit caddy
if ($LASTEXITCODE -ne 0) {
    Write-Host "Unduhan image gagal. Periksa pesan di atas." -ForegroundColor Red
    exit 1
}
$ErrorActionPreference = "Stop"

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
