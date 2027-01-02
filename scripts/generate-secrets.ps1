$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$root = (Get-Location).ProviderPath
$envFile = Join-Path $root '.env'
$lock = Join-Path $root '.env.secrets.lock'
$keys = @('JWT_SIGNING_KEY', 'PAYMENT_BOOKING_TOKEN', 'PAYMENT_CONSULTATION_TOKEN', 'PAYMENT_AMBULANCE_TOKEN', 'IDENTITY_DB_PASSWORD', 'BOOKING_DB_PASSWORD', 'CONSULTATION_DB_PASSWORD', 'AMBULANCE_DB_PASSWORD', 'PAYMENT_DB_PASSWORD', 'REPORTING_DB_PASSWORD', 'NOTIFICATION_DB_PASSWORD')

function Protect-Path([string]$Path, [bool]$Directory = $false) {
    if (!$IsWindows) {
        $mode = if ($Directory) { '700' } else { '600' }
        chmod $mode $Path
        if ($LASTEXITCODE -ne 0) { throw 'Tidak dapat membatasi izin .env.' }
        return
    }
    $user = [Security.Principal.WindowsIdentity]::GetCurrent().User
    $acl = if ($Directory) { [Security.AccessControl.DirectorySecurity]::new() } else { [Security.AccessControl.FileSecurity]::new() }
    $acl.SetAccessRuleProtection($true, $false)
    if ($Directory) {
        $inherit = [Security.AccessControl.InheritanceFlags]::ContainerInherit -bor [Security.AccessControl.InheritanceFlags]::ObjectInherit
        $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new($user, 'FullControl', $inherit, 'None', 'Allow'))
    } else {
        $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new($user, 'FullControl', 'Allow'))
    }
    Set-Acl -LiteralPath $Path -AclObject $acl
}

New-Item -ItemType Directory -Path $lock | Out-Null
$tmp = Join-Path $lock 'next'
try {
    Protect-Path $lock $true
    $entry = $null
    try {
        $entry = Get-Item -LiteralPath $envFile -Force -ErrorAction Stop
    } catch [System.Management.Automation.ItemNotFoundException] {
        $entry = $null
    }
    if ($entry -and ($entry.PSIsContainer -or $entry.Attributes -band [IO.FileAttributes]::ReparsePoint)) { throw '.env harus berupa berkas biasa.' }
    $template = Join-Path $root '.env.example'
    $lines = [Collections.Generic.List[string]]::new()
    if ($entry) {
        $lines.AddRange([IO.File]::ReadAllLines($envFile))
    } elseif ([IO.File]::Exists($template)) {
        $lines.AddRange([IO.File]::ReadAllLines($template))
    }
    $changed = $false
    foreach ($key in $keys) {
        if ($lines -cmatch "^\s*(export\s+)?$key\s*:") { throw "Gunakan format $key=... di .env; pemisah titik dua tidak didukung." }
        $rows = @(for ($i = 0; $i -lt $lines.Count; $i++) { if ($lines[$i] -cmatch "^\s*(export\s+)?$key\s*=") { $i } })
        if ($rows.Count -gt 1) { throw "Definisi ganda untuk $key di .env." }
        if ($rows.Count) {
            $current = ($lines[$rows[0]] -replace '^[^=]*=', '' -replace '\s+#.*$', '').Trim()
            if ($current -cnotin @('', '""', "''")) { continue }
        }
        $bytes = [byte[]]::new(32)
        [Security.Cryptography.RandomNumberGenerator]::Fill($bytes)
        $value = if ($key -eq 'JWT_SIGNING_KEY') { [Convert]::ToBase64String($bytes) } else { [BitConverter]::ToString($bytes).Replace('-', '').ToLowerInvariant() }
        if ($rows.Count) { $lines[$rows[0]] = "$key=$value" } else { $lines.Add("$key=$value") }
        $changed = $true
    }
    if ($changed) {
        [IO.File]::WriteAllText($tmp, '', [Text.UTF8Encoding]::new($false))
        Protect-Path $tmp
        [IO.File]::WriteAllLines($tmp, $lines, [Text.UTF8Encoding]::new($false))
        [IO.File]::Move($tmp, $envFile, $true)
    } elseif ($entry) {
        Protect-Path $envFile
    }
    Write-Output 'Nilai kosong di .env sudah diisi. Isi POSTGRES_ADMIN_PASSWORD dan MIDTRANS_SERVER_KEY secara manual.'
} finally {
    if ([IO.File]::Exists($tmp)) { [IO.File]::Delete($tmp) }
    [IO.Directory]::Delete($lock)
}
