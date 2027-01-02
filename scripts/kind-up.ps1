$ErrorActionPreference = 'Stop'
Get-Command go -ErrorAction Stop | Out-Null
Push-Location (Join-Path $PSScriptRoot '..')
try {
    & go run scripts/kind.go up
    exit $LASTEXITCODE
} finally {
    Pop-Location
}
