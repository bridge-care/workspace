$ErrorActionPreference = 'Stop'
Push-Location (Join-Path $PSScriptRoot '..')
try {
    docker compose exec -T postgres psql -X -q -U bridgecare_admin -d postgres -f /docker-entrypoint-initdb.d/20-bridgecare.sql
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} finally {
    Pop-Location
}
